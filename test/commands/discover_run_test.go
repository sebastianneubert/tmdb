package commands

import (
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/sebastianneubert/tmdb/internal/models"
)

func discoverFake() *fakeClient {
	fake := genreFixture()
	fake.shows = []models.Show{{ID: 1, Name: "Serie", VoteAverage: 9, VoteCount: 5000}}
	fake.provList = []models.ProviderInfo{
		{ID: 8, Name: "Netflix"}, {ID: 337, Name: "Disney Plus"}, {ID: 9, Name: "Amazon Prime Video"},
		{ID: 2100, Name: "Amazon Prime Video with Ads"}, {ID: 10, Name: "Amazon Video"}, {ID: 30, Name: "WOW"},
	}
	return fake
}

func TestFiltersArePassedToTMDb(t *testing.T) {
	base := models.DiscoverQuery{
		Language: "de", Region: "DE", ProviderIDs: []int{8}, SortBy: models.SortByRating, MinRating: 7.5 - 0.05, MinVotes: 1000,
	}
	with := func(change func(q *models.DiscoverQuery)) models.DiscoverQuery {
		q := base
		change(&q)
		return q
	}
	tests := map[string]struct {
		args []string
		want models.DiscoverQuery
	}{
		"top":        {[]string{"top"}, base},
		"shows":      {[]string{"shows"}, base},
		"popular":    {[]string{"popular"}, with(func(q *models.DiscoverQuery) { q.SortBy = models.SortByPopularity })},
		"year":       {[]string{"top", "--year", "2019"}, with(func(q *models.DiscoverQuery) { q.Year = 2019 })},
		"genre name": {[]string{"top", "--genre", "Crime"}, with(func(q *models.DiscoverQuery) { q.GenreID = 80 })},
		"genre ID":   {[]string{"popular", "--genre", "99"}, with(func(q *models.DiscoverQuery) { q.GenreID, q.SortBy = 99, models.SortByPopularity })},
		"region":     {[]string{"top", "--region", "us"}, with(func(q *models.DiscoverQuery) { q.Region, q.Language = "US", "en" })},
		"votes":      {[]string{"shows", "--min-votes", "5"}, with(func(q *models.DiscoverQuery) { q.MinVotes = 5 })},
		"providers": {[]string{"top", "--providers", "DisneyPlus,AmazonPrime"},
			with(func(q *models.DiscoverQuery) { q.ProviderIDs = []int{337, 9, 2100} })},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			fake := discoverFake()
			run(t, fake, tt.args...)
			if len(fake.queries) != 1 || !reflect.DeepEqual(fake.queries[0], tt.want) {
				t.Errorf("queries = %+v\nwant %+v", fake.queries, tt.want)
			}
		})
	}
}

func TestUnknownProvidersAreReported(t *testing.T) {
	for _, cmd := range []string{"top", "popular", "shows"} {
		out := run(t, discoverFake(), cmd, "--providers", "Netflix,Netflx,")
		if !strings.Contains(out, "Not known in DE, ignored: netflx\n") || !strings.Contains(out, "✓") {
			t.Errorf("%s: expected a warning and results:\n%s", cmd, out)
		}
		if out := run(t, discoverFake(), cmd); strings.Contains(out, "Not known") {
			t.Errorf("%s: all providers are known:\n%s", cmd, out)
		}

		fake := discoverFake()
		msg := runFails(t, fake, cmd, "--providers", "Foo,Bar")
		if !strings.Contains(msg, "none of your providers is known in DE: bar, foo") || !strings.Contains(msg, "tmdb config providers --region DE") {
			t.Errorf("%s: unexpected error %q", cmd, msg)
		}
		if len(fake.queries) != 0 {
			t.Errorf("%s: nothing can match, no search expected", cmd)
		}
		if msg := runFails(t, discoverFake(), cmd, "--providers", ""); !strings.Contains(msg, "no streaming providers set") {
			t.Errorf("%s: unexpected error %q", cmd, msg)
		}
	}
}

func TestFailedListRequestIsAnError(t *testing.T) {
	for _, cmd := range []string{"top", "popular", "shows"} {
		fake := discoverFake()
		fake.listErr = errors.New("API returned status 500")
		if msg := runFails(t, fake, cmd); !strings.Contains(msg, "fetching page 1: API returned status 500") {
			t.Errorf("%s: unexpected error %q", cmd, msg)
		}
	}
}

func TestSortOrder(t *testing.T) {
	fake := discoverFake()
	// the order TMDb returns, slightly wrong for the rating
	fake.movies = []models.Movie{movie(1, "First", 8.1, 5000), movie(2, "Second", 8.4, 5000)}
	fake.shows = []models.Show{{ID: 1, Name: "First", VoteAverage: 8.1, VoteCount: 5000}, {ID: 2, Name: "Second", VoteAverage: 8.4, VoteCount: 5000}}

	for cmd, want := range map[string]struct {
		header      string
		secondIsTop bool
	}{
		"top":     {"sorted by TMDb rating", true},
		"shows":   {"sorted by TMDb rating", true},
		"popular": {"sorted by TMDb popularity", false},
	} {
		out := run(t, fake, cmd)
		if !strings.Contains(out, want.header) {
			t.Errorf("%s: expected %q in the header:\n%s", cmd, want.header, out)
		}
		if got := strings.Index(out, "Second") < strings.Index(out, "First"); got != want.secondIsTop {
			t.Errorf("%s: wrong order:\n%s", cmd, out)
		}
	}
	fake.actors, fake.cast = []models.Actor{{ID: 7, Name: "Solo Star"}}, fake.movies
	if out := run(t, fake, "actor", "Solo Star"); strings.Contains(out, "sorted by") {
		t.Errorf("a filmography is not sorted by a criterion:\n%s", out)
	}
}

// pagedFake has titles with the given ratings, named "Title 1" and so on, two per page.
func pagedFake(ratings ...float64) *fakeClient {
	fake := discoverFake()
	fake.movies, fake.shows, fake.pageSize = nil, nil, 2
	for i, rating := range ratings {
		id, title := i+1, fmt.Sprintf("Title %d", i+1)
		fake.movies = append(fake.movies, movie(id, title, rating, 5000))
		fake.shows = append(fake.shows, models.Show{ID: id, Name: title, VoteAverage: rating, VoteCount: 5000, FirstAirDate: "2020-01-01"})
		fake.providers[id] = netflix()
	}
	return fake
}

// order returns the numbers of the pagedFake titles in the order they were printed.
func order(out string) string {
	var numbers []string
	for _, l := range strings.Split(out, "\n") {
		if _, rest, found := strings.Cut(l, "Title "); found {
			number, _, _ := strings.Cut(rest, " ")
			numbers = append(numbers, number)
		}
	}
	return strings.Join(numbers, " ")
}

func TestSortOrderAcrossPages(t *testing.T) {
	for cmd, want := range map[string]string{
		"top":     "5 1 3 2 4", // the best title is on the last page
		"shows":   "5 1 3 2 4",
		"popular": "1 2 3 4 5", // as returned by TMDb
	} {
		if got := order(run(t, pagedFake(8.5, 8.1, 8.3, 8.0, 8.9), cmd)); got != want {
			t.Errorf("%s: order %q, want %q", cmd, got, want)
		}
	}
}

func TestNumberOfLoadedPagesIsLimited(t *testing.T) {
	for _, cmd := range []string{"top", "popular", "shows"} {
		fake := pagedFake(8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8) // six pages
		run(t, fake, cmd)
		if len(fake.queries) != 5 {
			t.Errorf("%s: loaded %d pages, want 5", cmd, len(fake.queries))
		}
	}
}

func TestFailedLaterPageIsOnlyAWarning(t *testing.T) {
	for _, cmd := range []string{"top", "popular", "shows"} {
		fake := pagedFake(8.6, 8.5, 8.4, 8.3, 8.2)
		fake.listErr, fake.failPage = errors.New("timeout"), 2
		out := run(t, fake, cmd)
		if !strings.Contains(out, "Warning: Failed to fetch page 2: timeout") {
			t.Errorf("%s: expected a warning:\n%s", cmd, out)
		}
		if got := order(out); got != "1 2 5" {
			t.Errorf("%s: titles %q, want those of the other pages", cmd, got)
		}
	}
}

const unratedHint = "Movies without age rating are hidden, add --include-unrated to show them."

func TestTMDbFiltersRoughlyByAge(t *testing.T) {
	for _, cmd := range []string{"top", "popular"} {
		fake := pagedFake(8, 8, 8)
		fake.releases = map[int]string{1: "6", 2: "16"} // TMDb can return movies that are too old
		out := run(t, fake, cmd, "--max-age", "12")

		certifications := fake.queries[0].Certifications
		if !slices.Contains(certifications, "12") || slices.Contains(certifications, "16") {
			t.Errorf("%s: certifications = %v", cmd, certifications)
		}
		if got := order(out); got != "1" {
			t.Errorf("%s: titles %q, want only the one that is really allowed", cmd, got)
		}
		if !strings.Contains(out, unratedHint) || strings.Contains(out, "too old") {
			t.Errorf("%s: the number of hidden movies is not known:\n%s", cmd, out)
		}
	}
}

func TestUnratedMoviesAreNotLeftOutByTMDb(t *testing.T) {
	fake := pagedFake(8, 8, 8)
	fake.releases = map[int]string{1: "6", 2: "16"}
	out := run(t, fake, "top", "--max-age", "12", "--include-unrated")
	if fake.queries[0].Certifications != nil {
		t.Errorf("TMDb would leave out unrated movies: %v", fake.queries[0].Certifications)
	}
	if got := order(out); got != "1 3" {
		t.Errorf("titles %q, want 1 and the unrated 3", got)
	}
	if !strings.Contains(out, "1 hidden as too old") || strings.Contains(out, unratedHint) {
		t.Errorf("unexpected hints:\n%s", out)
	}
}

// For some regions TMDb has no age ratings that could be searched.
func TestSearchWithoutCertificationsIfTMDbFindsNothing(t *testing.T) {
	for _, cmd := range []string{"top", "popular"} {
		fake := pagedFake(8, 8, 8)
		fake.releases, fake.noCerts = map[int]string{1: "6"}, true
		out := run(t, fake, cmd, "--max-age", "12")
		if got := order(out); got != "1" {
			t.Errorf("%s: titles %q, want 1", cmd, got)
		}
		if !strings.Contains(out, "2 hidden without age rating (add --include-unrated") || strings.Contains(out, unratedHint) {
			t.Errorf("%s: unexpected hints:\n%s", cmd, out)
		}
		if len(fake.queries) != 3 { // page 1 with and without certifications, page 2
			t.Errorf("%s: %d list requests, want 3", cmd, len(fake.queries))
		}
	}
}

func TestStoppingBeforeAllMoviesAreCheckedIsReported(t *testing.T) {
	ratings := slices.Repeat([]float64{8}, 60)
	for _, cmd := range []string{"top", "popular"} {
		out := run(t, pagedFake(ratings[:13]...), cmd) // seven pages, five are loaded
		if !strings.Contains(out, "Stopped after 10 movies, 3 more not checked.") {
			t.Errorf("%s: expected a hint:\n%s", cmd, out)
		}
		if out := run(t, pagedFake(ratings[:10]...), cmd); strings.Contains(out, "Stopped") {
			t.Errorf("%s: all movies were checked:\n%s", cmd, out)
		}

		many := pagedFake(ratings...)
		many.pageSize = 10
		if out := run(t, many, cmd); !strings.Contains(out, "✓ 40 matches") || strings.Contains(out, "Stopped") {
			t.Errorf("%s: the list is full, no hint expected:\n%s", cmd, out)
		}
	}
}
