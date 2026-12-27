package commands

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/sebastianneubert/tmdb/internal/models"
)

func providers(names ...string) []models.Provider {
	list := make([]models.Provider, len(names))
	for i, name := range names {
		list[i].ProviderName = name
	}
	return list
}

// hiddenFake returns one visible movie and three that are filtered out for different reasons.
func hiddenFake() *fakeClient {
	movies := []models.Movie{
		movie(1, "Shown", 8.0, 5000),
		movie(2, "Unknown Gem", 9.0, 10),
		movie(3, "Elsewhere", 8.0, 9000),
		movie(4, "Flop", 3.0, 20),
	}
	return &fakeClient{
		movies: movies,
		cast:   movies,
		actors: []models.Actor{{ID: 7, Name: "Solo Star"}},
		providers: map[int]models.RegionProviders{
			1: netflix(), 2: netflix(),
			3: {Flatrate: providers("WOW"), Rent: providers("Apple TV", "Amazon Video", "maxdome", "Rakuten TV")},
		},
	}
}

// line returns the output line that contains text.
func line(t *testing.T, out, text string) string {
	t.Helper()
	for _, l := range strings.Split(out, "\n") {
		if strings.Contains(l, text) {
			return l
		}
	}
	t.Fatalf("no line with %q in:\n%s", text, out)
	return ""
}

func TestHiddenMoviesAreSummarizedWithoutVerbose(t *testing.T) {
	for _, args := range [][]string{{"search", "x"}, {"actor", "Solo Star"}} {
		fake := hiddenFake()
		out := run(t, fake, args...)

		for _, want := range []string{"✓ 1 match in 4 movies", "3 filtered out: 2 too few votes · 1 not on your providers", "Add -v"} {
			if !strings.Contains(out, want) {
				t.Errorf("%v: expected %q:\n%s", args, want, out)
			}
		}
		if strings.Contains(out, "Unknown Gem") {
			t.Errorf("%v: hidden movies must only be listed with -v:\n%s", args, out)
		}
		if want := []int{1, 3}; !reflect.DeepEqual(fake.providerCalls, want) {
			t.Errorf("%v: provider requests for %v, want only %v", args, fake.providerCalls, want)
		}
	}
}

func TestVerboseListsHiddenMovies(t *testing.T) {
	for _, args := range [][]string{{"search", "x", "-v"}, {"actor", "Solo Star", "--verbose"}} {
		fake := hiddenFake()
		out := run(t, fake, args...)

		for title, want := range map[string]string{
			"Unknown Gem (2020)": "✗ too few votes ",
			"Elsewhere (2020)":   "→ WOW · rent: Apple TV, Amazon Video +2",
			"Flop (2020)":        "✗ too few votes, rating too low  → not available in DE",
		} {
			if l := line(t, out, title); !strings.Contains(l, want) {
				t.Errorf("%v: expected %q in %q", args, want, l)
			}
		}
		if strings.Index(out, "Elsewhere (2020)") > strings.Index(out, "Unknown Gem (2020)") {
			t.Errorf("%v: expected the movie with the most votes first:\n%s", args, out)
		}
		if strings.Contains(out, "Add -v") {
			t.Errorf("%v: the hint makes no sense with -v:\n%s", args, out)
		}
		if len(fake.providerCalls) != 4 {
			t.Errorf("%v: every movie should be looked up once, got %v", args, fake.providerCalls)
		}
	}
}

func TestVerboseWithoutHiddenMovies(t *testing.T) {
	fake := &fakeClient{
		movies:    []models.Movie{movie(1, "Shown", 8.0, 5000)},
		providers: map[int]models.RegionProviders{1: netflix()},
	}
	if out := run(t, fake, "search", "x", "-v"); strings.Contains(out, "filtered out") {
		t.Errorf("nothing was filtered out:\n%s", out)
	}
}

func TestVerboseListIsLimited(t *testing.T) {
	fake := &fakeClient{}
	for i := 1; i <= 25; i++ {
		fake.movies = append(fake.movies, movie(i, fmt.Sprintf("Film %02d", i), 8.0, i))
	}
	out := run(t, fake, "search", "x", "-v")

	if !strings.Contains(out, "Film 06 ") || strings.Contains(out, "Film 05 ") {
		t.Errorf("expected the 20 movies with the most votes:\n%s", out)
	}
	if !strings.Contains(out, "… and 5 more") {
		t.Errorf("expected the number of the other movies:\n%s", out)
	}
	if len(fake.providerCalls) != 20 {
		t.Errorf("only listed movies may be looked up, got %d requests", len(fake.providerCalls))
	}
}

func TestVerboseAgeReasons(t *testing.T) {
	fake := &fakeClient{
		movies:    []models.Movie{movie(1, "Horror", 8.0, 5000), movie(2, "Unrated", 8.0, 4000), movie(3, "Small Horror", 8.0, 5)},
		providers: map[int]models.RegionProviders{1: netflix(), 2: netflix(), 3: netflix()},
		releases:  map[int]string{1: "16", 3: "18"},
	}
	out := run(t, fake, "search", "x", "--max-age", "12", "-v")

	if !strings.Contains(out, "1 age rating too high") || !strings.Contains(out, "--include-unrated") {
		t.Errorf("expected the age reasons in the summary:\n%s", out)
	}
	for title, want := range map[string]string{
		"  Horror (2020)": "✗ age rating 16+", "Unrated (2020)": "✗ no age rating", "Small Horror (2020)": "✗ too few votes, age rating 18+",
	} {
		if l := line(t, out, title); !strings.Contains(l, want) {
			t.Errorf("expected %q in %q", want, l)
		}
	}
}

func TestVerboseGenreReason(t *testing.T) {
	drama := movie(1, "Drama Film", 8.0, 5000)
	drama.GenreIDs = []int{18}
	fake := &fakeClient{
		genres:    []models.Genre{{ID: 28, Name: "Action"}, {ID: 18, Name: "Drama"}},
		movies:    []models.Movie{drama},
		providers: map[int]models.RegionProviders{1: netflix()},
	}
	out := run(t, fake, "search", "x", "--genre", "Action", "-v")
	if !strings.Contains(out, "1 other genre") || !strings.Contains(line(t, out, "Drama Film"), "✗ other genre") {
		t.Errorf("expected the genre reason:\n%s", out)
	}
}

// A failed request must not look like "not on your providers".
func TestFailedProviderLookupIsReported(t *testing.T) {
	fake := &fakeClient{movies: []models.Movie{movie(1, "Some Film", 8.0, 5000)}, providerErr: errors.New("timeout")}
	out := run(t, fake, "search", "x", "-v")
	if !strings.Contains(out, "availability unknown (request failed)") {
		t.Errorf("expected the failed request in the summary:\n%s", out)
	}
	if l := line(t, out, "Some Film"); strings.Contains(l, "not available") || strings.Contains(l, "not on your providers") {
		t.Errorf("the availability is not known: %q", l)
	}
}

// A movie shown as 7.5 must not be hidden by a minimum rating of 7.5.
func TestMinRatingIsInclusiveForTheShownRating(t *testing.T) {
	for _, args := range [][]string{{"search", "x"}, {"actor", "Solo Star"}, {"top"}, {"popular"}} {
		movies := []models.Movie{movie(1, "Rounded Up", 7.46, 5000), movie(2, "Just Below", 7.44, 5000)}
		fake := &fakeClient{
			movies: movies, cast: movies,
			actors:    []models.Actor{{ID: 7, Name: "Solo Star"}},
			providers: map[int]models.RegionProviders{1: netflix(), 2: netflix()},
		}
		out := run(t, fake, args...)
		if !strings.Contains(out, "Rounded Up") || strings.Contains(out, "Just Below") {
			t.Errorf("%v: unexpected result:\n%s", args, out)
		}
	}
}

func TestStoppingAtTheMaximumIsReported(t *testing.T) {
	fake := &fakeClient{providers: map[int]models.RegionProviders{}, actors: []models.Actor{{ID: 7, Name: "Solo Star"}}}
	for i := 1; i <= 45; i++ {
		fake.movies = append(fake.movies, movie(i, fmt.Sprintf("Film %02d", i), 8.0, 5000))
		fake.providers[i] = netflix()
	}
	fake.cast = fake.movies

	for want, args := range map[string][]string{
		"Stopped after 5 matches, 40 more not checked.": {"search", "x", "--max", "5"},
		"Stopped after 40 matches, 5 more not checked.": {"actor", "Solo Star"},
	} {
		if out := run(t, fake, args...); !strings.Contains(out, want) {
			t.Errorf("%v: expected %q:\n%s", args, want, out)
		}
	}
	if out := run(t, fake, "search", "x", "--max", "50"); strings.Contains(out, "Stopped") {
		t.Errorf("all movies were checked:\n%s", out)
	}
}

func TestVerboseShowsRentAndBuyOffers(t *testing.T) {
	tests := map[string]struct {
		providers models.RegionProviders
		want      string
	}{
		"different": {models.RegionProviders{Rent: providers("Apple TV"), Buy: providers("Apple TV", "maxdome")}, "→ rent: Apple TV · buy: Apple TV, maxdome"},
		"same":      {models.RegionProviders{Rent: providers("Apple TV", "maxdome"), Buy: providers("maxdome", "Apple TV")}, "→ rent/buy: Apple TV, maxdome"},
		"mostly the same": {models.RegionProviders{Rent: providers("Apple TV", "maxdome", "YouTube"), Buy: providers("Apple TV", "Sky", "maxdome")},
			"→ rent/buy: Apple TV, maxdome +2"},
		"only buy":  {models.RegionProviders{Buy: providers("Apple TV")}, "→ buy: Apple TV"},
		"only rent": {models.RegionProviders{Rent: providers("Apple TV")}, "→ rent: Apple TV"},
		"all": {models.RegionProviders{Flatrate: providers("WOW"), Rent: providers("Apple TV"), Buy: providers("maxdome")},
			"→ WOW · rent: Apple TV · buy: maxdome"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			fake := &fakeClient{
				movies:    []models.Movie{movie(1, "Some Film", 8.0, 5000)},
				providers: map[int]models.RegionProviders{1: tt.providers},
			}
			if l := line(t, run(t, fake, "search", "x", "-v"), "Some Film"); !strings.HasSuffix(l, tt.want) {
				t.Errorf("expected %q at the end of %q", tt.want, l)
			}
		})
	}
}
