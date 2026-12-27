package commands

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/sebastianneubert/tmdb/internal/commands"
	"github.com/sebastianneubert/tmdb/internal/models"
)

func genreFixture() *fakeClient {
	crime := movie(1, "Krimi Film", 8.0, 5000)
	crime.GenreIDs = []int{80}
	drama := movie(2, "Drama Film", 8.0, 5000)
	drama.GenreIDs = []int{18}
	return &fakeClient{
		movies:    []models.Movie{crime, drama},
		providers: map[int]models.RegionProviders{1: netflix(), 2: netflix()},
		genres:    []models.Genre{{ID: 80, Name: "Krimi"}, {ID: 18, Name: "Drama"}},
		genresEN:  []models.Genre{{ID: 80, Name: "Crime"}, {ID: 18, Name: "Drama"}},
	}
}

// --genre works with the names of the user's language and with the English names, and by ID.
func TestGenreFlagAcceptsLocalAndEnglishNames(t *testing.T) {
	for _, genre := range []string{"Krimi", "krimi", "Crime", "crime", "80"} {
		for _, cmd := range []string{"top", "popular"} {
			out := run(t, genreFixture(), cmd, "--genre", genre)
			if !strings.Contains(out, "Krimi Film") || strings.Contains(out, "Drama Film") {
				t.Errorf("%s --genre %s: unexpected output:\n%s", cmd, genre, out)
			}
		}
	}
}

func TestGenreFlagUnknownNameIsAnError(t *testing.T) {
	for _, args := range [][]string{{"top"}, {"popular"}, {"search", "x"}, {"actor", "x"}} {
		msg := runFails(t, genreFixture(), append(args, "--genre", "Westren")...)
		if !strings.Contains(msg, `unknown genre "Westren"`) || !strings.Contains(msg, "tmdb genres") {
			t.Errorf("%v: unexpected error %q", args, msg)
		}
	}
}

func TestGenreFlagWhenTheGenreRequestFails(t *testing.T) {
	fake := genreFixture()
	fake.genreErr = errors.New("timeout")
	if msg := runFails(t, fake, "top", "--genre", "Krimi"); !strings.Contains(msg, "timeout") {
		t.Errorf("expected the reason, got %q", msg)
	}
	// IDs work without the genre list, and without a filter the genres are only missing in the output
	if out := run(t, fake, "top", "--genre", "80"); !strings.Contains(out, "Krimi Film") || strings.Contains(out, "Drama Film") {
		t.Errorf("unexpected output:\n%s", out)
	}
	if out := run(t, fake, "top"); !strings.Contains(out, "Krimi Film") {
		t.Errorf("unexpected output:\n%s", out)
	}
}

func TestRegionIsCaseInsensitive(t *testing.T) {
	for method, args := range map[string][]string{
		"provider list": {"providers"},
	} {
		fake := genreFixture()
		run(t, fake, append(args, "--region", "us")...)
		if got := fake.langs[method]; got != "US" {
			t.Errorf("%v: region %q, want US", args, got)
		}
	}

	fake := genreFixture()
	fake.actors = []models.Actor{{ID: 7, Name: "Solo Star"}}
	fake.cast = fake.movies
	fake.shows = []models.Show{{ID: 1, Name: "Krimi Film", VoteAverage: 9, VoteCount: 5000}}
	for _, args := range [][]string{{"top"}, {"popular"}, {"search", "x"}, {"actor", "Solo"}, {"shows"}} {
		// the fake knows the providers of "US", not of "us"
		if out := run(t, fake, append(args, "--region", "us")...); !strings.Contains(out, "Krimi Film") {
			t.Errorf("%v: no providers found for the region:\n%s", args, out)
		}
	}
}

func TestRegionalTitleIsRequestedInTheRegionLanguage(t *testing.T) {
	for region, want := range map[string]string{"US": "en-US", "AT": "de-DE", "DE": "de-DE"} {
		for _, cmd := range []string{"top", "popular"} {
			fake := genreFixture()
			run(t, fake, cmd, "--region", region)
			if got := fake.langs["bundle"]; got != want {
				t.Errorf("%s --region %s: title requested in %q, want %q", cmd, region, got, want)
			}
		}
	}
}

func TestGenreFlagForActorAcceptsEnglishNames(t *testing.T) {
	fake := genreFixture()
	fake.actors = []models.Actor{{ID: 7, Name: "Solo Star"}}
	fake.cast = fake.movies
	out := run(t, fake, "actor", "Solo Star", "--genre", "Crime")
	if !strings.Contains(out, "Krimi Film") || strings.Contains(out, "Drama Film") {
		t.Errorf("unexpected output:\n%s", out)
	}
}

func TestGenreListIsRequestedInTheRegionLanguage(t *testing.T) {
	// without a genre filter one request is enough: the English names are not needed
	for _, cmd := range []string{"top", "popular", "search", "actor"} {
		fake := genreFixture()
		fake.actors = []models.Actor{{ID: 7, Name: "Solo Star"}}
		args := []string{cmd, "--region", "BR"}
		if cmd == "search" || cmd == "actor" {
			args = []string{cmd, "Solo", "--region", "BR"}
		}
		run(t, fake, args...)
		if got := strings.Join(fake.genreCalls, ","); got != "pt-BR" {
			t.Errorf("%s: genre requests = %q, want only pt-BR", cmd, got)
		}
	}
}

func TestEnglishGenreNamesAreOnlyRequestedForTheGenreFilter(t *testing.T) {
	fake := genreFixture()
	run(t, fake, "top", "--region", "BR", "--genre", "Crime")
	if got := strings.Join(fake.genreCalls, ","); got != "pt-BR,en-US" {
		t.Errorf("genre requests = %q, want the region language first, then English", got)
	}

	// English needs no second request
	fake = genreFixture()
	run(t, fake, "top", "--region", "US", "--genre", "Crime")
	if got := strings.Join(fake.genreCalls, ","); got != "en-US" {
		t.Errorf("genre requests = %q, want a single en-US request", got)
	}
}

func TestSearchAndShowsUseTheLanguageOfTheRegion(t *testing.T) {
	fake := &fakeClient{
		movies:    []models.Movie{movie(1, "Film", 8.0, 5000)},
		providers: map[int]models.RegionProviders{1: netflix()},
		shows:     []models.Show{{ID: 10, Name: "Serie", VoteAverage: 8.8, VoteCount: 4000}},
	}
	run(t, fake, "search", "film", "--region", "BR")
	run(t, fake, "shows", "--region", "BR")
	if fake.langs["search"] != "pt-BR" || fake.langs["discover shows"] != "pt-BR" {
		t.Errorf("languages = %v, want pt-BR for search and shows", fake.langs)
	}

	run(t, fake, "search", "film") // default region DE
	run(t, fake, "shows")
	if fake.langs["search"] != "de-DE" || fake.langs["discover shows"] != "de-DE" {
		t.Errorf("languages = %v, want de-DE by default", fake.langs)
	}
}

func TestGenresCommandDefaultsToTheRegionLanguage(t *testing.T) {
	fake := &fakeClient{genres: []models.Genre{{ID: 1, Name: "Action"}}}

	run(t, fake, "genres")
	if fake.langs["genres"] != "de-DE" {
		t.Errorf("default language = %q, want de-DE", fake.langs["genres"])
	}

	run(t, fake, "genres", "--language", "en-US")
	if fake.langs["genres"] != "en-US" {
		t.Errorf("--language was ignored: %q", fake.langs["genres"])
	}
}

// Everything about a movie comes with one request, also with the age filter and with -v.
func TestOneRequestPerCheckedMovie(t *testing.T) {
	for _, args := range [][]string{{"top"}, {"popular"}, {"search", "x", "-v"}, {"actor", "Solo Star", "-v"}} {
		fake := genreFixture()
		fake.movies = append(fake.movies, movie(3, "Elsewhere", 8.0, 5000))
		fake.actors = []models.Actor{{ID: 7, Name: "Solo Star"}}
		fake.cast = fake.movies
		fake.releases = map[int]string{1: "6", 2: "18"}

		run(t, fake, append(args, "--max-age", "12")...)
		if want := []int{1, 2, 3}; !reflect.DeepEqual(fake.bundleCalls, want) {
			t.Errorf("%v: requests for %v, want %v", args, fake.bundleCalls, want)
		}
	}
}

// The details contain the providers of all regions, only those of --region count.
func TestOnlyProvidersOfTheRegionCount(t *testing.T) {
	for _, args := range [][]string{{"top"}, {"popular"}, {"search", "x"}, {"actor", "Solo Star"}, {"shows"}} {
		fake := genreFixture()
		fake.onlyIn = "US"
		fake.actors = []models.Actor{{ID: 7, Name: "Solo Star"}}
		fake.cast = fake.movies
		fake.shows = []models.Show{{ID: 1, Name: "Krimi Film", VoteAverage: 9, VoteCount: 5000}}

		if out := run(t, fake, append(args, "--region", "US")...); !strings.Contains(out, "Krimi Film") {
			t.Errorf("%v: available in US, but not shown:\n%s", args, out)
		}
		if out := run(t, fake, append(args, "--region", "DE")...); strings.Contains(out, "Krimi Film") {
			t.Errorf("%v: only available in US, but shown for DE:\n%s", args, out)
		}
	}
}

func TestGenresCommandUsesTheRegionOfTheFlag(t *testing.T) {
	for want, args := range map[string][]string{
		"en-US": {"--region", "us"},
		"fr-FR": {"-r", "FR"},
		"ja-JP": {"--region", "FR", "--language", "ja-JP"}, // --language wins
	} {
		fake := genreFixture()
		run(t, fake, append([]string{"genres"}, args...)...)
		if got := strings.Join(fake.genreCalls, ","); got != want {
			t.Errorf("genres %v: requested %q, want %q", args, got, want)
		}
	}
}

// namelessGenres is genreFixture for a language without genre names, like no-NO. Genre 99 has
// no English name either.
func namelessGenres() *fakeClient {
	fake := genreFixture()
	fake.genres = []models.Genre{{ID: 80}, {ID: 18}, {ID: 99}}
	return fake
}

func TestGenresWithoutNamesAreShownInEnglish(t *testing.T) {
	out := run(t, namelessGenres(), "genres", "--region", "NO")
	for _, want := range []string{"2 genres", "Crime", "Drama", `--genre "Crime"`} {
		if !strings.Contains(out, want) {
			t.Errorf("%q is missing:\n%s", want, out)
		}
	}

	out = run(t, namelessGenres(), "top")
	if !strings.Contains(out, "votes · Crime\n") || !strings.Contains(out, "votes · Drama\n") {
		t.Errorf("expected the English genres of the movies:\n%s", out)
	}
}

// An empty name must not be mistaken for the empty --genre.
func TestGenresWithoutNamesDoNotFilter(t *testing.T) {
	for _, cmd := range []string{"top", "popular"} {
		fake := namelessGenres()
		run(t, fake, cmd)
		if got := fake.queries[0].GenreID; got != 0 {
			t.Errorf("%s: filtered by genre %d without --genre", cmd, got)
		}
	}
	fake := namelessGenres()
	run(t, fake, "top", "--genre", "crime")
	if got := fake.queries[0].GenreID; got != 80 {
		t.Errorf("--genre crime: filtered by %d, want 80", got)
	}
}

// The English list is needed for the missing names and for --genre, but only requested once.
func TestEnglishGenresAreRequestedOnlyOnce(t *testing.T) {
	fake := namelessGenres()
	run(t, fake, "top", "--region", "NO", "--genre", "Crime")
	if got := strings.Join(fake.genreCalls, ","); got != "no-NO,en-US" {
		t.Errorf("genre requests = %q, want no-NO,en-US", got)
	}

	fake = namelessGenres()
	runFails(t, fake, "top", "--region", "NO", "--genre", "Westren")
	if got := strings.Join(fake.genreCalls, ","); got != "no-NO,en-US" {
		t.Errorf("unknown genre: requests = %q, want no-NO,en-US", got)
	}
}

func TestMissingDescriptionIsShownInEnglish(t *testing.T) {
	for _, args := range [][]string{{"top"}, {"popular"}, {"search", "x"}, {"actor", "Solo Star"}, {"shows"}} {
		fake := genreFixture()
		fake.english = "English text."
		fake.movies = fake.movies[:1]
		fake.actors = []models.Actor{{ID: 7, Name: "Solo Star"}}
		fake.cast = fake.movies
		fake.shows = []models.Show{{ID: 1, Name: "Serie", VoteAverage: 9, VoteCount: 5000}}

		if out := run(t, fake, args...); !strings.Contains(out, "English text.") {
			t.Errorf("%v: expected the English description:\n%s", args, out)
		}

		fake.movies[0].Overview, fake.shows[0].Overview = "Lokaler Text.", "Lokaler Text."
		if out := run(t, fake, args...); strings.Contains(out, "English text.") || !strings.Contains(out, "Lokaler Text.") {
			t.Errorf("%v: the description of the region comes first:\n%s", args, out)
		}
	}
}

// The error comes before the first request: the empty fake would panic or answer.
func TestInvalidRegionIsAnError(t *testing.T) {
	commandsWithRegion := [][]string{{"top"}, {"popular"}, {"shows"}, {"search", "x"}, {"actor", "x"}, {"genres"}, {"providers"}}
	for _, args := range commandsWithRegion {
		fake := genreFixture()
		msg := runFails(t, fake, append(args, "--region", "Germany")...)
		if !strings.Contains(msg, `invalid region "Germany"`) || !strings.Contains(msg, "like DE") {
			t.Errorf("%v: unexpected error %q", args, msg)
		}
		for _, region := range []string{"UK", "XX"} { // two letters, but no country codes
			if msg := runFails(t, fake, append(args, "--region", region)...); !strings.Contains(msg, "invalid region") {
				t.Errorf("%v --region %s: unexpected error %q", args, region, msg)
			}
		}
		if len(fake.langs) > 0 {
			t.Errorf("%v: requests were sent: %v", args, fake.langs)
		}

		// the same for REGION of the config, unless the flag overrides it
		cfg := testConfig
		cfg.Region = "Germany"
		factory := func(string, int) (commands.Client, error) { return genreFixture(), nil }
		finish := withState(t, cfg, factory)
		err := commands.RunCommand(args)
		flagErr := commands.RunCommand([]string{"genres", "--region", "DE"})
		finish()
		if err == nil || !strings.Contains(err.Error(), `invalid region "Germany"`) {
			t.Errorf("%v with REGION=Germany: got %v", args, err)
		}
		if flagErr != nil {
			t.Errorf("--region DE should override REGION=Germany, got %v", flagErr)
		}
	}
}

func TestBelgiumIsNotShownInBelarusian(t *testing.T) {
	fake := genreFixture()
	run(t, fake, "top", "--region", "BE", "--providers", "Netflix")
	for method, language := range fake.langs {
		if method != "provider list" && language != "nl-NL" {
			t.Errorf("%s requested in %q, want nl-NL", method, language)
		}
	}
}
