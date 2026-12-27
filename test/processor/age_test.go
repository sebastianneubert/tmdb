package processor_test

import (
	"strings"
	"testing"

	"github.com/sebastianneubert/tmdb/internal/models"
	"github.com/sebastianneubert/tmdb/internal/processor"
)

// ratedMovies returns a client for movies with the given certifications ("" = no age rating).
func ratedMovies(certifications map[int]string) *bundleClient {
	c := &bundleClient{bundles: map[int]*models.MovieBundle{}}
	for id, certification := range certifications {
		c.bundles[id] = bundle(id, certification)
	}
	return c
}

var netflixOnly = map[string]bool{"netflix": true}

func runWithAgeFilter(t *testing.T, filter *processor.AgeFilter) []int {
	t.Helper()

	// movie 5 is missing: its request fails
	client := ratedMovies(map[int]string{1: "6", 2: "12", 3: "16", 4: ""})
	mp := processor.NewMovieProcessor(client, processor.FilterConfig{
		MinRating:        7.0,
		MinVotes:         100,
		Region:           "DE",
		DesiredProviders: netflixOnly,
		AgeFilter:        filter,
	})

	var shown []int
	err := mp.Process(
		func(page int) (*models.DiscoverResponse, error) {
			return &models.DiscoverResponse{
				Page:       page,
				TotalPages: 1,
				Results: []models.Movie{
					{ID: 1, Title: "FSK 6", VoteAverage: 8, VoteCount: 1000},
					{ID: 2, Title: "FSK 12", VoteAverage: 8, VoteCount: 1000},
					{ID: 3, Title: "FSK 16", VoteAverage: 8, VoteCount: 1000},
					{ID: 4, Title: "Unrated", VoteAverage: 8, VoteCount: 1000},
					{ID: 5, Title: "Request fails", VoteAverage: 8, VoteCount: 1000},
					{ID: 6, Title: "Low rating, never requested", VoteAverage: 5, VoteCount: 1000},
				},
			}, nil
		},
		func(movie *models.Movie, _ *models.MovieBundle, providers []string, genres []string) error {
			shown = append(shown, movie.ID)
			return nil
		},
	)
	if err != nil {
		t.Fatalf("Process returned error: %v", err)
	}
	return shown
}

func equalInts(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestProcessorWithoutAgeFilterShowsAllMovies(t *testing.T) {
	shown := runWithAgeFilter(t, nil)
	want := []int{1, 2, 3, 4}
	if !equalInts(shown, want) {
		t.Errorf("shown = %v, want %v", shown, want)
	}
}

func TestProcessorAgeFilterHidesOlderAndUnrated(t *testing.T) {
	filter := processor.NewAgeFilter("DE", 12, false)

	shown := runWithAgeFilter(t, filter)
	want := []int{1, 2}
	if !equalInts(shown, want) {
		t.Errorf("shown = %v, want %v", shown, want)
	}

	summary := filter.Summary()
	if !strings.Contains(summary, "1 hidden as too old") {
		t.Errorf("summary %q should report 1 movie as too old", summary)
	}
	if !strings.Contains(summary, "1 hidden without age rating") {
		t.Errorf("summary %q should report 1 movie without age rating", summary)
	}
}

func TestProcessorAgeFilterIncludeUnrated(t *testing.T) {
	filter := processor.NewAgeFilter("DE", 12, true)

	shown := runWithAgeFilter(t, filter)
	want := []int{1, 2, 4}
	if !equalInts(shown, want) {
		t.Errorf("shown = %v, want %v", shown, want)
	}

	if summary := filter.Summary(); strings.Contains(summary, "without age rating") {
		t.Errorf("summary %q should not mention unrated movies when they are included", summary)
	}
}

func TestAgeFilterAgeLabel(t *testing.T) {
	filter := processor.NewAgeFilter("DE", 12, true)

	if label := filter.AgeLabel(2); label != "" {
		t.Errorf("label before the check = %q, want empty", label)
	}

	for id, certification := range map[int]string{1: "0", 2: "12", 3: "16", 4: ""} {
		filter.Allows(bundle(id, certification))
	}

	tests := []struct {
		movieID int
		want    string
	}{
		{1, "0+"},
		{2, "12+"},
		{3, "16+"}, // too old to be shown, but the age is known
		{4, ""},    // no age rating
		{99, ""},   // never checked
	}
	for _, tt := range tests {
		if got := filter.AgeLabel(tt.movieID); got != tt.want {
			t.Errorf("AgeLabel(%d) = %q, want %q", tt.movieID, got, tt.want)
		}
	}
}

func TestProcessorPassesAgeToCallback(t *testing.T) {
	filter := processor.NewAgeFilter("DE", 12, true)

	client := ratedMovies(map[int]string{1: "6", 2: "12", 3: "16", 4: ""})
	mp := processor.NewMovieProcessor(client, processor.FilterConfig{
		MinRating:        7.0,
		MinVotes:         100,
		Region:           "DE",
		DesiredProviders: netflixOnly,
		AgeFilter:        filter,
	})

	labels := map[int]string{}
	err := mp.Process(
		func(page int) (*models.DiscoverResponse, error) {
			return &models.DiscoverResponse{
				Page:       page,
				TotalPages: 1,
				Results: []models.Movie{
					{ID: 1, VoteAverage: 8, VoteCount: 1000},
					{ID: 2, VoteAverage: 8, VoteCount: 1000},
					{ID: 3, VoteAverage: 8, VoteCount: 1000},
					{ID: 4, VoteAverage: 8, VoteCount: 1000},
				},
			}, nil
		},
		func(movie *models.Movie, _ *models.MovieBundle, providers []string, genres []string) error {
			labels[movie.ID] = filter.AgeLabel(movie.ID)
			return nil
		},
	)
	if err != nil {
		t.Fatalf("Process returned error: %v", err)
	}

	want := map[int]string{1: "6+", 2: "12+", 4: ""}
	if len(labels) != len(want) {
		t.Fatalf("labels = %v, want %v", labels, want)
	}
	for id, label := range want {
		if labels[id] != label {
			t.Errorf("label of movie %d = %q, want %q", id, labels[id], label)
		}
	}
}

func TestAgeFilterNilIsSafe(t *testing.T) {
	var filter *processor.AgeFilter

	if filter.AgeLabel(1) != "" {
		t.Error("nil filter must have an empty age label")
	}

	if filter.Enabled() {
		t.Error("nil filter must not be enabled")
	}
	if !filter.Allows(bundle(1, "18")) {
		t.Error("nil filter must allow every movie")
	}
	if filter.Summary() != "" {
		t.Error("nil filter must have an empty summary")
	}
}

func TestNewAgeFilterIsNilWhenOff(t *testing.T) {
	if f := processor.NewAgeFilter("DE", 0, false); f != nil {
		t.Errorf("expected nil filter for maxAge 0, got %+v", f)
	}
}
