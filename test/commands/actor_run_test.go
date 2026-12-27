package commands

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/sebastianneubert/tmdb/internal/models"
)

func twoActors() []models.Actor {
	return []models.Actor{
		{ID: 100, Name: "Less Famous", Popularity: 5},
		{ID: 200, Name: "Very Famous", Popularity: 50},
	}
}

func TestActorWithoutNameListsPopularActors(t *testing.T) {
	out := run(t, &fakeClient{actors: twoActors()}, "actor")
	if !strings.Contains(out, "the 2 most popular on TMDb") {
		t.Errorf("expected summary:\n%s", out)
	}
	if strings.Index(out, "Very Famous") > strings.Index(out, "Less Famous") {
		t.Errorf("actors should be sorted by popularity:\n%s", out)
	}
}

func TestActorListFlagWithNameListsMatchingActors(t *testing.T) {
	fake := &fakeClient{actors: twoActors()}
	out := run(t, fake, "actor", "Famous", "--list")

	if strings.Contains(out, "Popular Actors") {
		t.Errorf("a name was given, the popular actors must not be shown:\n%s", out)
	}
	if strings.Index(out, "Very Famous") < 0 || strings.Index(out, "Very Famous") > strings.Index(out, "Less Famous") {
		t.Errorf("expected the matches sorted by popularity:\n%s", out)
	}
	if len(fake.creditsFor) != 0 {
		t.Error("--list must not fetch a filmography")
	}

	// also for a single match
	fake = &fakeClient{actors: []models.Actor{{ID: 7, Name: "Solo Star"}}}
	out = run(t, fake, "actor", "Solo", "--list")
	if !strings.Contains(out, "Solo Star") || len(fake.creditsFor) != 0 {
		t.Errorf("--list with a single match should list it, not show the filmography:\n%s", out)
	}
}

func TestActorListFlagWithoutNameListsPopularActors(t *testing.T) {
	out := run(t, &fakeClient{actors: twoActors()}, "actor", "--list")
	if !strings.Contains(out, "Popular Actors") {
		t.Errorf("expected the popular actors:\n%s", out)
	}
}

func TestActorMultipleMatchesAsksToChoose(t *testing.T) {
	fake := &fakeClient{actors: twoActors()}
	out := run(t, fake, "actor", "Famous")
	if !strings.Contains(out, "2 actors found") {
		t.Errorf("expected disambiguation:\n%s", out)
	}
	if !strings.Contains(out, `tmdb actor "Famous" 1`) {
		t.Errorf("expected usage hint:\n%s", out)
	}
	if len(fake.creditsFor) != 0 {
		t.Error("no filmography should be fetched before the user chooses")
	}
}

func TestActorIndexUsesPopularityOrder(t *testing.T) {
	fake := &fakeClient{actors: twoActors(), cast: nil}
	run(t, fake, "actor", "Famous", "1")
	run(t, fake, "actor", "Famous", "2")
	// 1 = most popular (ID 200), 2 = second (ID 100), although the API returned them the other way round
	if want := []int{200, 100}; !reflect.DeepEqual(fake.creditsFor, want) {
		t.Errorf("credits fetched for %v, want %v", fake.creditsFor, want)
	}
}

func TestActorInvalidIndex(t *testing.T) {
	fake := &fakeClient{actors: twoActors()}

	for _, idx := range []string{"0", "abc"} {
		if msg := runFails(t, fake, "actor", "Famous", idx); !strings.Contains(msg, "invalid actor index: "+idx) {
			t.Errorf("index %q: unexpected error %q", idx, msg)
		}
	}

	out, err := runCmd(t, fake, "actor", "Famous", "5")
	if err == nil || !strings.Contains(err.Error(), "Found only 2 actors") || !strings.Contains(err.Error(), "use 1-2") {
		t.Errorf("expected out-of-range error, got %v", err)
	}
	if !strings.Contains(out, "Very Famous") {
		t.Errorf("the choices should still be listed:\n%s", out)
	}
	if len(fake.creditsFor) != 0 {
		t.Error("no filmography should be fetched for invalid indexes")
	}
}

func TestActorNoMatch(t *testing.T) {
	out := run(t, &fakeClient{}, "actor", "Nobody")
	if !strings.Contains(out, "No actors found matching \"Nobody\"") {
		t.Errorf("unexpected output:\n%s", out)
	}
}

func TestActorFilmographyFiltersMovies(t *testing.T) {
	fake := &fakeClient{
		actors: []models.Actor{{ID: 7, Name: "Solo Star", Popularity: 9}},
		cast: []models.Movie{
			movie(1, "Great Role", 8.3, 5000),
			movie(2, "Bad Film", 4.0, 5000),
			movie(3, "Obscure Film", 8.0, 20),
			movie(4, "Other Streamer", 8.5, 5000),
		},
		providers: map[int]models.RegionProviders{
			1: netflix(), 2: netflix(), 3: netflix(),
			4: {Flatrate: []models.Provider{{ProviderName: "Apple TV"}}},
		},
	}
	out := run(t, fake, "actor", "Solo Star")

	if !strings.Contains(out, "Great Role") {
		t.Errorf("expected Great Role:\n%s", out)
	}
	for _, hidden := range []string{"Bad Film", "Obscure Film", "Other Streamer"} {
		if strings.Contains(out, hidden) {
			t.Errorf("%q should be filtered out:\n%s", hidden, out)
		}
	}
	if !strings.Contains(out, "✓ 1 match in 4 movies") {
		t.Errorf("expected summary:\n%s", out)
	}
	if !reflect.DeepEqual(fake.creditsFor, []int{7}) {
		t.Errorf("credits fetched for %v", fake.creditsFor)
	}
}

func TestActorFilmographyNothingMatches(t *testing.T) {
	fake := &fakeClient{
		actors: []models.Actor{{ID: 7, Name: "Solo Star"}},
		cast:   []models.Movie{movie(1, "Bad Film", 4.0, 5000), movie(2, "Fine Film", 8.0, 5000)},
		providers: map[int]models.RegionProviders{
			2: {Flatrate: []models.Provider{{ProviderName: "Apple TV"}}},
		},
	}
	out := run(t, fake, "actor", "Solo Star")
	if !strings.Contains(out, "✗ No matches in 2 movies") {
		t.Errorf("expected no-results message:\n%s", out)
	}
	for _, want := range []string{"2 filtered out: 1 rating too low · 1 not on your providers"} {
		if !strings.Contains(out, want) {
			t.Errorf("expected %q:\n%s", want, out)
		}
	}
}

func TestActorNoCredits(t *testing.T) {
	fake := &fakeClient{actors: []models.Actor{{ID: 7, Name: "Solo Star"}}}
	out := run(t, fake, "actor", "Solo Star")
	if !strings.Contains(out, "No movie credits found") {
		t.Errorf("unexpected output:\n%s", out)
	}
}

func TestActorGenreFilter(t *testing.T) {
	action := movie(1, "Action Film", 8.0, 5000)
	action.GenreIDs = []int{28}
	drama := movie(2, "Drama Film", 8.0, 5000)
	drama.GenreIDs = []int{18}

	fake := &fakeClient{
		actors:    []models.Actor{{ID: 7, Name: "Solo Star"}},
		genres:    []models.Genre{{ID: 28, Name: "Action"}, {ID: 18, Name: "Drama"}},
		cast:      []models.Movie{action, drama},
		providers: map[int]models.RegionProviders{1: netflix(), 2: netflix()},
	}
	out := run(t, fake, "actor", "Solo Star", "--genre", "Action")
	if !strings.Contains(out, "Action Film") || strings.Contains(out, "Drama Film") {
		t.Errorf("genre filter not applied:\n%s", out)
	}
}

func TestActorAgeFilter(t *testing.T) {
	fake := &fakeClient{
		actors:    []models.Actor{{ID: 7, Name: "Solo Star"}},
		cast:      []models.Movie{movie(1, "Family Film", 8.0, 5000), movie(2, "Horror Film", 8.0, 5000)},
		providers: map[int]models.RegionProviders{1: netflix(), 2: netflix()},
		releases:  map[int]string{1: "6", 2: "16"},
	}
	out := run(t, fake, "actor", "Solo Star", "--max-age", "12")
	if !strings.Contains(out, "Family Film") || strings.Contains(out, "Horror Film") {
		t.Errorf("age filter not applied:\n%s", out)
	}
}

func TestActorListShowsWhatActorsAreKnownFor(t *testing.T) {
	fake := &fakeClient{}
	for i := 1; i <= 20; i++ {
		fake.actors = append(fake.actors, models.Actor{
			ID: i, Name: fmt.Sprintf("Tom %02d", i), Popularity: float64(100 - i),
			KnownFor: []models.Movie{{Title: "A Movie"}, {Name: "A Show"}},
		})
	}
	out := run(t, fake, "actor", "Tom")

	if !strings.Contains(out, "20 actors found, the 15 most popular") {
		t.Errorf("expected the number of actors:\n%s", out)
	}
	if l := line(t, out, "Tom 01"); !strings.Contains(l, " 1 Tom 01") || !strings.Contains(l, "A Movie, A Show") || !strings.Contains(l, "/person/1") {
		t.Errorf("unexpected row %q", l)
	}
	if strings.Contains(out, "Tom 16") {
		t.Errorf("only 15 actors should be listed:\n%s", out)
	}
}
