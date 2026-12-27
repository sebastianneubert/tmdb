package filters_test

import (
	"reflect"
	"testing"

	"github.com/sebastianneubert/tmdb/internal/config"
	"github.com/sebastianneubert/tmdb/internal/filters"
	"github.com/sebastianneubert/tmdb/internal/models"
)

func TestMeetsRatingCriteria(t *testing.T) {
	tests := []struct {
		name      string
		rating    float64
		votes     int
		minRating float64
		minVotes  int
		want      bool
	}{
		{"both met", 8.0, 2000, 7.5, 1000, true},
		{"exactly at the limits", 7.5, 1000, 7.5, 1000, true},
		{"rating too low", 7.4, 2000, 7.5, 1000, false},
		{"too few votes", 8.0, 999, 7.5, 1000, false},
		{"both missed", 1.0, 1, 7.5, 1000, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := filters.MeetsRatingCriteria(tt.rating, tt.votes, tt.minRating, tt.minVotes); got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestParseProviders(t *testing.T) {
	got := filters.ParseProviders(" Netflix, Disney Plus ,AmazonPrime")
	want := map[string]bool{"netflix": true, "disney plus": true, "amazonprime": true}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestCheckAvailability(t *testing.T) {
	flatrate := func(names ...string) models.RegionProviders {
		var p models.RegionProviders
		for _, n := range names {
			p.Flatrate = append(p.Flatrate, models.Provider{ProviderName: n})
		}
		return p
	}

	tests := []struct {
		name      string
		data      models.RegionProviders
		desired   string
		wantNames []string
		wantOK    bool
	}{
		{"exact match ignores case", flatrate("Netflix"), "netflix", []string{"Netflix"}, true},
		{"only desired providers are listed", flatrate("Netflix", "Apple TV"), "Netflix", []string{"Netflix"}, true},
		{"several matches", flatrate("Netflix", "Disney Plus"), "Netflix,Disney Plus", []string{"Netflix", "Disney Plus"}, true},
		{"not offered by a desired provider", flatrate("Apple TV"), "Netflix", []string{}, false},
		{"no providers at all", models.RegionProviders{}, "Netflix", []string{}, false},
		{"amazon shortcut matches Prime Video", flatrate("Amazon Prime Video"), "Amazon", []string{"Amazon Prime Video"}, true},
		{"amazonprime shortcut matches Prime Video", flatrate("Amazon Prime Video"), "AmazonPrime", []string{"Amazon Prime Video"}, true},
		{"amazon shortcut does not match other Amazon channels", flatrate("Amazon Channel X"), "Amazon", []string{}, false},
		{"names must match completely", flatrate("Netflix Basic"), "Netflix", []string{}, false},
		{"spelling without space", flatrate("Disney Plus"), "DisneyPlus", []string{"Disney Plus"}, true},
		{"plus sign instead of Plus", flatrate("Disney Plus"), "Disney+", []string{"Disney Plus"}, true},
		{"Plus instead of plus sign", flatrate("RTL+"), "RtlPlus", []string{"RTL+"}, true},
		{"channels of a provider are not the provider", flatrate("RTL+ Max Amazon Channel"), "RtlPlus", []string{}, false},
		{"default providers", flatrate("Netflix", "Disney Plus", "WOW", "RTL+", "Amazon Prime Video"), config.DefaultProviders,
			[]string{"Netflix", "Disney Plus", "WOW", "RTL+", "Amazon Prime Video"}, true},
		{"rent and buy do not count as streaming", models.RegionProviders{
			Rent: []models.Provider{{ProviderName: "Netflix"}},
			Buy:  []models.Provider{{ProviderName: "Netflix"}},
		}, "Netflix", []string{}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			names, ok := filters.CheckAvailability(tt.data, filters.ParseProviders(tt.desired))
			if ok != tt.wantOK || !reflect.DeepEqual(names, tt.wantNames) {
				t.Errorf("got (%v, %v), want (%v, %v)", names, ok, tt.wantNames, tt.wantOK)
			}
		})
	}
}

func TestFilterByGenre(t *testing.T) {
	genreMap := filters.BuildGenreMap([]models.Genre{{ID: 28, Name: "Action"}, {ID: 18, Name: "Drama"}})

	byIDs := &models.Movie{GenreIDs: []int{28}}                                 // discover/search results
	byObjects := &models.Movie{Genres: []models.Genre{{ID: 18, Name: "Drama"}}} // movie details
	none := &models.Movie{}

	tests := []struct {
		name   string
		movie  *models.Movie
		filter string
		want   bool
	}{
		{"empty filter lets everything through", none, "", true},
		{"name via genre map", byIDs, "Action", true},
		{"name is case-insensitive and trimmed", byIDs, "  aCtIoN ", true},
		{"name does not match", byIDs, "Drama", false},
		{"name via genre objects", byObjects, "drama", true},
		{"name via genre objects does not match", byObjects, "Action", false},
		{"numeric ID in genre IDs", byIDs, "28", true},
		{"numeric ID does not match genre IDs", byIDs, "18", false},
		{"numeric ID in genre objects", byObjects, "18", true},
		{"numeric ID does not match genre objects", byObjects, "28", false},
		{"unknown name", byIDs, "Western", false},
		{"movie without genres never matches", none, "Action", false},
		{"movie without genres never matches an ID", none, "28", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := filters.FilterByGenre(tt.movie, tt.filter, genreMap); got != tt.want {
				t.Errorf("FilterByGenre(%q) = %v, want %v", tt.filter, got, tt.want)
			}
		})
	}
}

func TestGenreNamesAndMap(t *testing.T) {
	genres := []models.Genre{{ID: 28, Name: "Action"}, {ID: 18, Name: "Drama"}}

	if got := filters.BuildGenreMap(genres); got["action"] != 28 || got["drama"] != 18 || len(got) != 2 {
		t.Errorf("BuildGenreMap = %v", got)
	}
	if got := filters.GetGenreNames([]int{18, 999, 28}, genres); !reflect.DeepEqual(got, []string{"Drama", "Action"}) {
		t.Errorf("unknown IDs must be skipped, got %v", got)
	}
	if got := filters.GetGenreNames(nil, genres); len(got) != 0 {
		t.Errorf("got %v", got)
	}
}

func TestMeetsMinRatingUsesTheShownValue(t *testing.T) {
	tests := []struct {
		rating, min float64
		want        bool
	}{
		{7.5, 7.5, true},
		{7.46, 7.5, true}, // shown as 7.5
		{7.44, 7.5, false},
		{7.55, 7.55, true}, // a minimum with two decimals still works
		{7.54, 7.55, false},
		{0, 0, true},
	}
	for _, tt := range tests {
		if got := filters.MeetsMinRating(tt.rating, tt.min); got != tt.want {
			t.Errorf("MeetsMinRating(%v, %v) = %v, want %v", tt.rating, tt.min, got, tt.want)
		}
	}
}
