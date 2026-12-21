package commands

import (
	"strings"
	"testing"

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

func TestGenreFlagUnknownNameFindsNothing(t *testing.T) {
	out := run(t, genreFixture(), "top", "--genre", "Western")
	if strings.Contains(out, "Krimi Film") || strings.Contains(out, "Drama Film") {
		t.Errorf("no movie has this genre:\n%s", out)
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
	if fake.langs["search"] != "pt-BR" || fake.langs["shows"] != "pt-BR" {
		t.Errorf("languages = %v, want pt-BR for search and shows", fake.langs)
	}

	run(t, fake, "search", "film") // default region DE
	run(t, fake, "shows")
	if fake.langs["search"] != "de-DE" || fake.langs["shows"] != "de-DE" {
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
