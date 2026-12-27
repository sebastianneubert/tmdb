package commands

import (
	"errors"
	"reflect"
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
		Language: "de-DE", Region: "DE", ProviderIDs: []int{8}, SortBy: models.SortByRating, MinRating: 7.5 - 0.05, MinVotes: 1000,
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
		"region":     {[]string{"top", "--region", "us"}, with(func(q *models.DiscoverQuery) { q.Region, q.Language = "US", "en-US" })},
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
		if !strings.Contains(msg, "none of your providers is known in DE: bar, foo") || !strings.Contains(msg, "tmdb providers --region DE") {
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
