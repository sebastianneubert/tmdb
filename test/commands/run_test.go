package commands

import (
	"bytes"
	"errors"
	"io"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/sebastianneubert/tmdb/internal/commands"
	"github.com/sebastianneubert/tmdb/internal/config"
	"github.com/sebastianneubert/tmdb/internal/models"
)

// fakeClient implements commands.Client. Embedding the interface means a method the test
// did not set up panics, which shows that a command made an unexpected API call.
type fakeClient struct {
	commands.Client

	genres       []models.Genre
	genresEN     []models.Genre // returned for en; falls back to genres if nil
	movies       []models.Movie
	providers    map[int]models.RegionProviders // movie ID -> providers (missing = no data)
	onlyIn       string                         // region the providers are limited to (empty = all regions)
	releases     map[int]string                 // movie ID -> certification in DE
	shows        []models.Show
	provList     []models.ProviderInfo // nil = only Netflix
	queries      []models.DiscoverQuery
	listErr      error  // returned by DiscoverMovies and DiscoverShows only
	failPage     int    // the page listErr is returned for (0 = all)
	english      string // English description of every movie and show
	englishTitle string // English title of every movie and show
	noCerts      bool   // DiscoverMovies finds nothing if the query has certifications
	pageSize     int    // of DiscoverMovies and DiscoverShows (0 = everything on one page)

	genreErr   error    // returned by GetGenres only
	genreCalls []string // languages of all GetGenres calls

	actors     []models.Actor // result of SearchActor and GetPopularActors
	cast       []models.Movie // result of GetActorCredits
	creditsFor []int          // actor IDs GetActorCredits was called with

	austrian string                     // description of every movie and show in de-AT
	details  map[int]models.MovieBundle // titles of the movie details, by movie ID

	translationIDs []string // result of GetTranslations
	languages      []models.Language
	languagesErr   error           // returned by GetLanguages only
	regionList     []models.Region // result of GetRegions

	langs map[string]string // language or region the last call of a method used, by method name

	mu          sync.Mutex                 // several goroutines make requests
	running     int                        // detail requests at the moment
	maxRunning  int                        // most detail requests at the same time
	slow        func(id int) time.Duration // how long the request for details takes
	bundleCalls []int                      // movie and show IDs the details were requested for, see calls
	bundleErrs  map[int]error              // like bundleErr, but only for these IDs
	bundleErr   error                      // returned by GetMovieBundle and GetShowBundle to simulate an API failure

	err error // returned by the list/search/credits calls to simulate an API failure
}

func (f *fakeClient) GetGenres(lang string) (*models.GenreListResponse, error) {
	f.seen("genres", lang)
	f.genreCalls = append(f.genreCalls, lang)
	if f.genreErr != nil {
		return nil, f.genreErr
	}
	if f.err != nil {
		return nil, f.err
	}
	if lang == "en" && f.genresEN != nil {
		return &models.GenreListResponse{Genres: f.genresEN}, nil
	}
	return &models.GenreListResponse{Genres: append([]models.Genre(nil), f.genres...)}, nil
}

func (f *fakeClient) seen(method, language string) {
	if f.langs == nil {
		f.langs = map[string]string{}
	}
	f.langs[method] = language
}

// startDetails records a request for details and returns a function for its end.
func (f *fakeClient) startDetails(id int, method, language string) (end func()) {
	f.mu.Lock()
	f.seen(method, language)
	f.bundleCalls = append(f.bundleCalls, id)
	f.running++
	f.maxRunning = max(f.maxRunning, f.running)
	f.mu.Unlock()
	if f.slow != nil {
		time.Sleep(f.slow(id))
	}
	return func() {
		f.mu.Lock()
		f.running--
		f.mu.Unlock()
	}
}

// calls returns the IDs of bundleCalls sorted, because the requests run at the same time.
func (f *fakeClient) calls() []int {
	return slices.Sorted(slices.Values(f.bundleCalls))
}

func (f *fakeClient) page(p int) *models.DiscoverResponse {
	return &models.DiscoverResponse{Page: p, Results: f.movies, TotalPages: 1, TotalResults: len(f.movies)}
}

func (f *fakeClient) DiscoverMovies(p int, query models.DiscoverQuery) (*models.DiscoverResponse, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.seen("discover", query.Language)
	f.queries = append(f.queries, query)
	if f.listErr != nil && (f.failPage == 0 || f.failPage == p) {
		return nil, f.listErr
	}
	if f.noCerts && len(query.Certifications) > 0 {
		return &models.DiscoverResponse{Page: p, TotalPages: 1}, nil
	}
	movies, pages := pageOf(f.movies, p, f.pageSize)
	return &models.DiscoverResponse{Page: p, Results: movies, TotalPages: pages, TotalResults: len(f.movies)}, nil
}

// pageOf returns a copy of one page of all, because the commands sort the results, and the
// number of pages.
func pageOf[T any](all []T, page, size int) ([]T, int) {
	if size == 0 {
		size = max(len(all), 1)
	}
	start, end := min((page-1)*size, len(all)), min(page*size, len(all))
	return append([]T(nil), all[start:end]...), (len(all) + size - 1) / size
}

func (f *fakeClient) SearchMovie(_ string, lang string, _ string) (*models.DiscoverResponse, error) {
	f.seen("search", lang)
	if f.err != nil {
		return nil, f.err
	}
	return f.page(1), nil
}

func (f *fakeClient) GetMovieBundle(id int, lang string) (*models.MovieBundle, error) {
	defer f.startDetails(id, "bundle", lang)()
	if err := f.detailError(id); err != nil {
		return nil, err
	}

	b := &models.MovieBundle{ID: id, ExternalIDs: models.ExternalIDs{ImdbID: "tt000"}}
	if d, ok := f.details[id]; ok {
		b.Title, b.OriginalTitle, b.OriginalLanguage = d.Title, d.OriginalTitle, d.OriginalLanguage
	}
	b.WatchProviders.Results = f.regions(id)
	b.Translations = f.translations()
	if cert, ok := f.releases[id]; ok {
		b.ReleaseDates.Results = []models.CountryReleaseDates{{
			ISO31661:     "DE",
			ReleaseDates: []models.ReleaseDateEntry{{Certification: cert, Type: 3}},
		}}
	}
	return b, nil
}

func (f *fakeClient) GetWatchProviderList(region string) (*models.ProviderListResponse, error) {
	f.seen("provider list", region)
	if f.err != nil {
		return nil, f.err
	}
	if f.provList == nil {
		return &models.ProviderListResponse{Results: []models.ProviderInfo{{ID: 8, Name: "Netflix"}}}, nil
	}
	return &models.ProviderListResponse{Results: f.provList}, nil
}

func (f *fakeClient) GetShowWatchProviderList(region string) (*models.ProviderListResponse, error) {
	return f.GetWatchProviderList(region)
}

func (f *fakeClient) DiscoverShows(p int, query models.DiscoverQuery) (*models.ShowDiscoverResponse, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.seen("discover shows", query.Language)
	f.queries = append(f.queries, query)
	if f.listErr != nil && (f.failPage == 0 || f.failPage == p) {
		return nil, f.listErr
	}
	shows, pages := pageOf(f.shows, p, f.pageSize)
	return &models.ShowDiscoverResponse{Page: p, Results: shows, TotalPages: pages}, nil
}

func (f *fakeClient) GetShowBundle(id int, lang string) (*models.ShowBundle, error) {
	defer f.startDetails(id, "show bundle", lang)()
	if err := f.detailError(id); err != nil {
		return nil, err
	}
	b := &models.ShowBundle{ID: id, ExternalIDs: models.ShowExternalIDs{ImdbID: "tt000", TvdbID: 1}}
	if d, ok := f.details[id]; ok {
		b.Name, b.OriginalName, b.OriginalLanguage = d.Title, d.OriginalTitle, d.OriginalLanguage
	}
	b.WatchProviders.Results = f.regions(id)
	b.Translations = f.translations()
	return b, nil
}

func (f *fakeClient) translations() models.TranslationsResponse {
	return models.TranslationsResponse{Translations: []models.Translation{
		{ISO6391: "en", ISO31661: "US", Data: models.TranslationData{Title: f.englishTitle, Overview: f.english}},
		{ISO6391: "de", ISO31661: "AT", Data: models.TranslationData{Overview: f.austrian}},
	}}
}

func (f *fakeClient) GetTranslations() ([]string, error) { return f.translationIDs, f.err }

func (f *fakeClient) GetRegions() (*models.RegionListResponse, error) {
	return &models.RegionListResponse{Results: f.regionList}, f.err
}

func (f *fakeClient) GetLanguages() ([]models.Language, error) { return f.languages, f.languagesErr }

func (f *fakeClient) detailError(id int) error {
	if err := f.bundleErrs[id]; err != nil {
		return err
	}
	return f.bundleErr
}

// regions returns the providers of a movie or show for the regions the tests use.
func (f *fakeClient) regions(id int) map[string]models.RegionProviders {
	p, ok := f.providers[id]
	if !ok {
		return nil
	}
	if f.onlyIn != "" {
		return map[string]models.RegionProviders{f.onlyIn: p}
	}
	return map[string]models.RegionProviders{"DE": p, "AT": p, "US": p, "BR": p}
}

func netflix() models.RegionProviders {
	return models.RegionProviders{Flatrate: []models.Provider{{ProviderName: "Netflix"}}}
}

// withState swaps config, client factory and stdout for one test and restores all three with
// t.Cleanup, so a failing test or a panic cannot leak state into the next test.
// It returns a function that stops capturing and returns what was printed.
func withState(t *testing.T, cfg config.Config, factory func(string, int) (commands.Client, error)) (finish func() string) {
	t.Helper()

	oldCfg := config.AppConfig
	config.AppConfig = cfg
	t.Cleanup(func() { config.AppConfig = oldCfg })

	if factory != nil {
		t.Cleanup(commands.SetClientFactory(factory))
	}

	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	oldStdout := os.Stdout
	os.Stdout = w
	restored := false
	restore := func() {
		if !restored {
			restored = true
			os.Stdout = oldStdout
			w.Close()
		}
	}
	t.Cleanup(restore)

	done := make(chan string)
	go func() {
		var buf bytes.Buffer
		io.Copy(&buf, r)
		r.Close()
		done <- buf.String()
	}()

	return func() string {
		restore()
		return <-done
	}
}

var testConfig = config.Config{
	APIKey: "test-key", Region: "DE", Providers: "Netflix",
	MinRating: 7.5, MinVotes: 1000, Timeout: 5,
}

// runCmd executes a command with the fake client. It returns everything the command printed
// to stdout and the error that the CLI would report (and exit with code 1 for).
func runCmd(t *testing.T, fake *fakeClient, args ...string) (string, error) {
	t.Helper()
	return runCmdWith(t, testConfig, fake, args...)
}

// runCmdWith is runCmd with another config than testConfig.
func runCmdWith(t *testing.T, cfg config.Config, fake *fakeClient, args ...string) (string, error) {
	t.Helper()
	finish := withState(t, cfg, func(string, int) (commands.Client, error) { return fake, nil })
	err := commands.RunCommand(args)
	return finish(), err
}

// run is runCmd for commands that are expected to succeed.
func run(t *testing.T, fake *fakeClient, args ...string) string {
	t.Helper()
	out, err := runCmd(t, fake, args...)
	if err != nil {
		t.Fatalf("RunCommand(%v): %v", args, err)
	}
	return out
}

// runFails is runCmd for commands that are expected to fail. It returns the error text.
func runFails(t *testing.T, fake *fakeClient, args ...string) string {
	t.Helper()
	_, err := runCmd(t, fake, args...)
	if err == nil {
		t.Fatalf("RunCommand(%v): expected an error, got none", args)
	}
	return err.Error()
}

func movie(id int, title string, rating float64, votes int) models.Movie {
	return models.Movie{ID: id, Title: title, VoteAverage: rating, VoteCount: votes, ReleaseDate: "2020-05-01"}
}

func TestTopShowsOnlyMatchingMovies(t *testing.T) {
	fake := &fakeClient{
		movies: []models.Movie{
			movie(1, "Good Movie", 8.4, 5000),
			movie(2, "Low Rated", 5.0, 5000),
			movie(3, "Few Votes", 9.0, 10),
			movie(4, "Not On Netflix", 8.9, 5000),
			movie(5, "No Provider Data", 8.9, 5000),
		},
		providers: map[int]models.RegionProviders{
			1: netflix(), 2: netflix(), 3: netflix(),
			4: {Flatrate: []models.Provider{{ProviderName: "Apple TV"}}},
		},
	}
	out := run(t, fake, "top")

	if !strings.Contains(out, "Good Movie") {
		t.Errorf("expected Good Movie in output:\n%s", out)
	}
	for _, hidden := range []string{"Low Rated", "Few Votes", "Not On Netflix", "No Provider Data"} {
		if strings.Contains(out, hidden) {
			t.Errorf("%q should be filtered out:\n%s", hidden, out)
		}
	}
	if len(fake.queries) != 1 {
		t.Errorf("TotalPages=1 should stop after one fetch, got %d calls", len(fake.queries))
	}
}

func TestTopFlagOverridesConfig(t *testing.T) {
	fake := &fakeClient{
		movies:    []models.Movie{movie(1, "Mid Movie", 6.5, 5000)},
		providers: map[int]models.RegionProviders{1: netflix()},
	}
	if out := run(t, fake, "top"); strings.Contains(out, "Mid Movie") {
		t.Error("6.5 is below the configured 7.5")
	}
	if out := run(t, fake, "top", "--min-rating", "6"); !strings.Contains(out, "Mid Movie") {
		t.Error("--min-rating 6 should let the movie through")
	}
}

func TestTopAgeFilter(t *testing.T) {
	fake := &fakeClient{
		movies: []models.Movie{
			movie(1, "Kids Movie", 8.0, 5000),
			movie(2, "Adult Movie", 8.0, 5000),
			movie(3, "Unrated Movie", 8.0, 5000),
		},
		providers: map[int]models.RegionProviders{1: netflix(), 2: netflix(), 3: netflix()},
		releases:  map[int]string{1: "6", 2: "18"},
	}

	out := run(t, fake, "top", "--max-age", "12")
	if !strings.Contains(out, "Kids Movie") {
		t.Errorf("age 6 is allowed:\n%s", out)
	}
	if strings.Contains(out, "Adult Movie") || strings.Contains(out, "Unrated Movie") {
		t.Errorf("age 18 and unrated must be hidden:\n%s", out)
	}

	out = run(t, fake, "top", "--max-age", "12", "--include-unrated")
	if !strings.Contains(out, "Unrated Movie") {
		t.Errorf("--include-unrated should show unrated movies:\n%s", out)
	}
}

func TestTopRejectsInvalidYear(t *testing.T) {
	if msg := runFails(t, &fakeClient{}, "top", "--year", "1500"); !strings.Contains(msg, "invalid year 1500") {
		t.Errorf("expected invalid year error, got %q", msg)
	}
}

// Commands report failures as errors, so the CLI exits with a non-zero code.
func TestAPIFailuresAreReturnedAsErrors(t *testing.T) {
	boom := errors.New("API returned status 401")
	cases := map[string][]string{
		"genres":         {"config", "genres"},
		"providers":      {"config", "providers"},
		"search":         {"search", "star"},
		"actor search":   {"actor", "Someone"},
		"popular actors": {"actor"},
		"top":            {"top"},
		"popular":        {"popular"},
		"shows":          {"shows"},
	}
	for name, args := range cases {
		t.Run(name, func(t *testing.T) {
			msg := runFails(t, &fakeClient{err: boom}, args...)
			if !strings.Contains(msg, "401") {
				t.Errorf("error should carry the API error, got %q", msg)
			}
		})
	}
}

func TestSuccessfulCommandsReturnNoError(t *testing.T) {
	// "nothing found" is a result, not a failure
	for _, args := range [][]string{{"search", "nothing"}, {"actor", "Nobody"}, {"top"}} {
		if _, err := runCmd(t, &fakeClient{}, args...); err != nil {
			t.Errorf("%v: unexpected error %v", args, err)
		}
	}
}

func TestPopularShowsMatchingMovies(t *testing.T) {
	fake := &fakeClient{
		movies:    []models.Movie{movie(1, "Popular Hit", 8.2, 9000), movie(2, "Flop", 4.0, 9000)},
		providers: map[int]models.RegionProviders{1: netflix(), 2: netflix()},
	}
	out := run(t, fake, "popular")
	if !strings.Contains(out, "Popular Hit") || strings.Contains(out, "Flop") {
		t.Errorf("unexpected output:\n%s", out)
	}
}

func TestSearch(t *testing.T) {
	fake := &fakeClient{
		movies:    []models.Movie{movie(1, "Star Quest", 8.0, 5000), movie(2, "Star Flop", 3.0, 5000)},
		providers: map[int]models.RegionProviders{1: netflix(), 2: netflix()},
	}
	out := run(t, fake, "search", "star")
	if !strings.Contains(out, "Star Quest") || strings.Contains(out, "Star Flop") {
		t.Errorf("unexpected output:\n%s", out)
	}

	out = run(t, &fakeClient{}, "search", "nothing")
	if !strings.Contains(out, `No movies found for "nothing"`) {
		t.Errorf("expected no-results message:\n%s", out)
	}
}

func TestSearchRequiresQuery(t *testing.T) {
	finish := withState(t, testConfig, nil)
	err := commands.RunCommand([]string{"search"})
	finish()
	if err == nil {
		t.Error("search without a query should fail argument validation")
	}
}

func TestShows(t *testing.T) {
	fake := &fakeClient{
		shows: []models.Show{
			{ID: 10, Name: "Great Series", VoteAverage: 8.8, VoteCount: 4000, FirstAirDate: "2019-01-01"},
			{ID: 11, Name: "Bad Series", VoteAverage: 4.0, VoteCount: 4000},
		},
		providers: map[int]models.RegionProviders{10: netflix(), 11: netflix()},
	}
	out := run(t, fake, "shows")
	if !strings.Contains(out, "Great Series") || strings.Contains(out, "Bad Series") {
		t.Errorf("unexpected output:\n%s", out)
	}
	if !strings.Contains(out, "✓ 1 match") {
		t.Errorf("expected summary:\n%s", out)
	}
	if len(fake.bundleCalls) != 1 {
		t.Errorf("expected one request for the only show that passes the rating filter, got %v", fake.bundleCalls)
	}
	if got := fake.langs["show bundle"]; got != "de" {
		t.Errorf("details requested in %q, want de", got)
	}
}

func TestGenresSortedByName(t *testing.T) {
	fake := &fakeClient{genres: []models.Genre{{ID: 2, Name: "Western"}, {ID: 1, Name: "Action"}, {ID: 3, Name: "Drama"}}}
	out := run(t, fake, "config", "genres")
	if !strings.Contains(out, "3 genres") {
		t.Errorf("expected total count:\n%s", out)
	}
	if strings.Index(out, "Action") > strings.Index(out, "Drama") {
		t.Errorf("genres should be sorted by name:\n%s", out)
	}
}

func TestProvidersMarksConfiguredAndWarnsAboutUnknown(t *testing.T) {
	fake := &fakeClient{provList: []models.ProviderInfo{{ID: 8, Name: "Netflix"}, {ID: 9, Name: "Disney Plus"}}}

	out := run(t, fake, "config", "providers")
	if !strings.Contains(out, "✓ Netflix") {
		t.Errorf("configured provider should be marked:\n%s", out)
	}
	if strings.Contains(out, "will never match") {
		t.Errorf("Netflix exists, no warning expected:\n%s", out)
	}

	out = run(t, &fakeClient{provList: []models.ProviderInfo{{ID: 9, Name: "Disney Plus"}}}, "config", "providers")
	if !strings.Contains(out, "will never match: netflix") {
		t.Errorf("expected warning for unknown provider:\n%s", out)
	}
}

func TestMissingAPIKeyIsReported(t *testing.T) {
	// no key, and the real client factory
	finish := withState(t, config.Config{Region: "DE"}, nil)
	err := commands.RunCommand([]string{"config", "genres"})
	finish()

	if err == nil || !strings.Contains(err.Error(), "TMDB_API_KEY is required") {
		t.Errorf("expected missing key error, got %v", err)
	}
}

func (f *fakeClient) SearchActor(_ string, lang string) (*models.ActorSearchResponse, error) {
	f.seen("search actor", lang)
	if f.err != nil {
		return nil, f.err
	}
	return &models.ActorSearchResponse{Results: append([]models.Actor(nil), f.actors...)}, nil
}

func (f *fakeClient) GetPopularActors(lang string, _ int) (*models.ActorSearchResponse, error) {
	f.seen("popular actors", lang)
	if f.err != nil {
		return nil, f.err
	}
	return &models.ActorSearchResponse{Results: append([]models.Actor(nil), f.actors...)}, nil
}

func (f *fakeClient) GetActorCredits(id int, lang string) (*models.ActorCreditsResponse, error) {
	f.seen("credits", lang)
	f.creditsFor = append(f.creditsFor, id)
	if f.err != nil {
		return nil, f.err
	}
	return &models.ActorCreditsResponse{ID: id, Cast: f.cast}, nil
}

// The API gets a language like "de", not the bare region code.
func TestCommandsRequestTheLanguageOfTheRegion(t *testing.T) {
	fake := &fakeClient{
		movies:    []models.Movie{movie(1, "Film", 8.0, 5000)},
		providers: map[int]models.RegionProviders{1: netflix()},
		actors:    []models.Actor{{ID: 7, Name: "Solo Star"}},
		cast:      []models.Movie{movie(1, "Film", 8.0, 5000)},
	}

	run(t, fake, "top", "--region", "BR")
	run(t, fake, "actor", "Solo Star", "--region", "BR")

	for method, want := range map[string]string{"discover": "pt", "credits": "pt", "bundle": "pt"} {
		if got := fake.langs[method]; got != want {
			t.Errorf("%s asked for language %q, want %q", method, got, want)
		}
	}

	run(t, fake, "top") // the default region DE
	if got := fake.langs["discover"]; got != "de" {
		t.Errorf("default language = %q, want de", got)
	}
}

// Titles that are missing because of a failed request must not go unnoticed.
func TestFailedDetailRequestsAreReported(t *testing.T) {
	for cmd, noun := range map[string]string{"top": "movie", "popular": "movie", "shows": "show"} {
		t.Run(cmd, func(t *testing.T) {
			fake := &fakeClient{
				movies: []models.Movie{movie(1, "Title A", 8.0, 5000), movie(2, "Title B", 8.0, 5000), movie(3, "Low", 3.0, 5000)},
				shows: []models.Show{
					{ID: 1, Name: "Title A", VoteAverage: 8, VoteCount: 5000},
					{ID: 2, Name: "Title B", VoteAverage: 8, VoteCount: 5000},
					{ID: 3, Name: "Low", VoteAverage: 3, VoteCount: 5000},
				},
				providers: map[int]models.RegionProviders{1: netflix(), 2: netflix(), 3: netflix()},
			}
			if out := run(t, fake, cmd); strings.Contains(out, "skipped") {
				t.Errorf("all requests succeeded, no hint expected:\n%s", out)
			}

			limit := errors.New("API returned status 429: over the limit")
			fake.bundleErrs = map[int]error{2: limit}
			out := run(t, fake, cmd)
			if want := "1 " + noun + " skipped, availability unknown (API returned status 429: over the limit)"; !strings.Contains(out, want) {
				t.Errorf("expected %q:\n%s", want, out)
			}
			if !strings.Contains(out, "Title A") || !strings.Contains(out, "✓ 1 match") {
				t.Errorf("the other title should still be shown:\n%s", out)
			}

			// now all of them fail, the first error is shown
			fake.bundleErrs = map[int]error{1: limit, 2: errors.New("timeout")}
			out = run(t, fake, cmd)
			if !strings.Contains(out, "✗ No matches") || !strings.Contains(out, "2 "+noun+"s skipped, availability unknown (API returned status 429: over the limit)") {
				t.Errorf("expected the reason for the empty result:\n%s", out)
			}
		})
	}
}
