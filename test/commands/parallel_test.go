package commands

import (
	"fmt"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/sebastianneubert/tmdb/internal/models"
)

// manyMovies returns a client with n movies and shows, all on Netflix except every fifth one. The
// requests for details take different times.
func manyMovies(n int) *fakeClient {
	f := fullFixture()
	f.movies, f.shows, f.cast, f.providers = nil, nil, nil, map[int]models.RegionProviders{}
	for id := 1; id <= n; id++ {
		rating := 9.9 - float64(id)/100 // the order of top and shows
		m := models.Movie{ID: id, Title: fmt.Sprintf("Movie %d.", id), VoteAverage: rating, VoteCount: 100000 - id}
		f.movies = append(f.movies, m)
		f.cast = append(f.cast, m)
		f.shows = append(f.shows, models.Show{ID: id, Name: fmt.Sprintf("Movie %d.", id), VoteAverage: rating, VoteCount: 100000 - id})
		if id%5 != 0 {
			f.providers[id] = netflix()
		}
	}
	f.actors = []models.Actor{{ID: 1, Name: "A"}}
	f.slow = func(id int) time.Duration { return time.Duration(id*7%5) * time.Millisecond }
	return f
}

func TestDetailsAreRequestedInParallelInTheSameOrder(t *testing.T) {
	for _, tt := range []struct {
		args    []string
		matches int
		calls   int // the last match is the movie with this ID: nothing after it is requested
	}{
		{[]string{"top"}, 40, 49},
		{[]string{"popular"}, 40, 49},
		{[]string{"shows"}, 40, 49},
		{[]string{"actor", "A"}, 40, 49},
		{[]string{"search", "x"}, 20, 24},
		{[]string{"search", "x", "--max", "1"}, 1, 1},
		{[]string{"search", "x", "--max", "4"}, 4, 4},
		{[]string{"search", "x", "--max", "5"}, 5, 6},
	} {
		t.Run(strings.Join(tt.args, " "), func(t *testing.T) {
			fake := manyMovies(90)
			fake.pageSize = 20
			out := run(t, fake, append(tt.args, "--min-rating", "5", "--min-votes", "10")...)

			var want []string
			for id := 1; len(want) < tt.matches; id++ {
				if id%5 != 0 {
					want = append(want, fmt.Sprintf("Movie %d.", id))
				}
			}
			got := regexp.MustCompile(`Movie \d+\.`).FindAllString(out, -1)
			if strings.Join(got, " ") != strings.Join(want, " ") {
				t.Errorf("got  %v\nwant %v", got, want)
			}
			if calls := fake.calls(); len(calls) != tt.calls || calls[len(calls)-1] != tt.calls {
				t.Errorf("%d requests, want the first %d movies: %v", len(calls), tt.calls, calls)
			}
			if tt.matches > 5 && (fake.maxRunning < 2 || fake.maxRunning > 8) {
				t.Errorf("%d requests at the same time, want 2 to 8", fake.maxRunning)
			}
		})
	}
}

// Without a match nothing changes either: every movie is requested once.
func TestVerboseRequestsInParallel(t *testing.T) {
	fake := manyMovies(30)
	fake.providers = nil
	out := run(t, fake, "search", "x", "-v", "--min-votes", "99985") // the first 15 have enough votes
	if calls := fake.calls(); len(calls) != 20 || calls[19] != 20 {
		t.Errorf("requests for %v, want the 20 listed movies", calls)
	}
	if fake.maxRunning < 2 || !strings.Contains(out, "30 filtered out: 15 too few votes · 15 not on your providers") {
		t.Errorf("%d at the same time\n%s", fake.maxRunning, out)
	}
	if got := regexp.MustCompile(`Movie \d+\.`).FindAllString(out, -1); len(got) != 20 || got[0] != "Movie 1." || got[19] != "Movie 20." {
		t.Errorf("list = %v", got)
	}
}

// No movie has enough votes, so only the list of -v needs requests.
func TestOnlyVerboseRequestsInParallel(t *testing.T) {
	fake := manyMovies(30)
	run(t, fake, "search", "x", "-v", "--min-votes", "999999")
	if calls := fake.calls(); len(calls) != 20 || calls[19] != 20 {
		t.Errorf("requests for %v, want the 20 listed movies", calls)
	}
	if fake.maxRunning < 2 || fake.maxRunning > 8 {
		t.Errorf("%d requests at the same time, want 2 to 8", fake.maxRunning)
	}
}
