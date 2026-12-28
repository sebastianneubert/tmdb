package processor_test

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/sebastianneubert/tmdb/internal/models"
	"github.com/sebastianneubert/tmdb/internal/processor"
)

// MockAPIClient is a mock implementation of the API client for testing
type MockAPIClient struct {
	Pages            int
	MoviesPerPage    int
	RatingsToReturn  []float64
	VotesToReturn    []int
	GenreIDsToReturn [][]int
}

func TestMovieProcessorWithSuccessfulFetch(t *testing.T) {
	mockClient := &MockAPIClient{
		Pages:           2,
		MoviesPerPage:   2,
		RatingsToReturn: []float64{8.5, 7.5, 8.0, 7.0},
		VotesToReturn:   []int{1000, 500, 2000, 100},
		GenreIDsToReturn: [][]int{
			{1, 2},
			{1},
			{2, 3},
			{3},
		},
	}

	mp := processor.NewMovieProcessor(onNetflix(1, 2, 3, 4), processor.FilterConfig{
		MinRating:        7.0,
		MinVotes:         200,
		Region:           "DE",
		DesiredProviders: netflixOnly,
	})

	fetchCallCount := 0
	processCallCount := 0

	fetchFunc := func(page int) (*models.DiscoverResponse, error) {
		fetchCallCount++
		if page > mockClient.Pages {
			return &models.DiscoverResponse{
				Results:    []models.Movie{},
				TotalPages: mockClient.Pages,
			}, nil
		}

		startIdx := (page - 1) * mockClient.MoviesPerPage
		endIdx := startIdx + mockClient.MoviesPerPage
		if endIdx > len(mockClient.RatingsToReturn) {
			endIdx = len(mockClient.RatingsToReturn)
		}

		var movies []models.Movie
		for i := startIdx; i < endIdx; i++ {
			movies = append(movies, models.Movie{
				ID:          i + 1,
				Title:       "Movie " + string(rune(i+1)),
				VoteAverage: mockClient.RatingsToReturn[i],
				VoteCount:   mockClient.VotesToReturn[i],
				GenreIDs:    mockClient.GenreIDsToReturn[i],
				ReleaseDate: "2023-01-01",
				Overview:    "Overview for movie " + string(rune(i+1)),
			})
		}

		return &models.DiscoverResponse{
			Results:    movies,
			TotalPages: mockClient.Pages,
		}, nil
	}

	processFunc := func(movie *models.Movie, _ *models.MovieBundle, providers []string, genres []string) error {
		processCallCount++
		// Verify movie meets criteria
		if movie.VoteAverage < 7.0 || movie.VoteCount < 200 {
			t.Errorf("Movie passed to processFunc doesn't meet criteria: rating=%.1f, votes=%d", movie.VoteAverage, movie.VoteCount)
		}
		return nil
	}

	err := mp.Process(fetchFunc, processFunc)
	if err != nil {
		t.Fatalf("Process failed: %v", err)
	}

	if fetchCallCount == 0 {
		t.Error("fetchFunc was never called")
	}

	if processCallCount == 0 {
		t.Error("processFunc was never called for any movies")
	}

	// We expect 3 movies to pass filtering (8.5/1000, 8.0/2000, 7.5/500)
	expectedProcessCalls := 3
	if processCallCount != expectedProcessCalls {
		t.Errorf("Expected %d processFunc calls, got %d", expectedProcessCalls, processCallCount)
	}
}

func TestMovieProcessorFirstPageErrorIsReturned(t *testing.T) {
	mp := processor.NewMovieProcessor(onNetflix(), processor.FilterConfig{Region: "DE", DesiredProviders: netflixOnly})

	boom := errors.New("API error")
	fetchCalls := 0
	err := mp.Process(
		func(int) (*models.DiscoverResponse, error) { fetchCalls++; return nil, boom },
		func(*models.Movie, *models.MovieBundle, []string, []string) error {
			t.Error("no movie was fetched")
			return nil
		},
	)

	if !errors.Is(err, boom) {
		t.Errorf("expected the API error, got %v", err)
	}
	if fetchCalls != 1 {
		t.Errorf("expected to stop after the first page, got %d requests", fetchCalls)
	}
}

func TestMovieProcessorWithoutClientIsAnError(t *testing.T) {
	mp := processor.NewMovieProcessor(nil, processor.FilterConfig{Region: "DE", DesiredProviders: netflixOnly})

	err := mp.Process(
		func(int) (*models.DiscoverResponse, error) {
			t.Error("nothing should be requested")
			return &models.DiscoverResponse{TotalPages: 1, Results: []models.Movie{{ID: 1}}}, nil
		},
		func(*models.Movie, *models.MovieBundle, []string, []string) error {
			t.Error("no movie may be shown, its availability is not known")
			return nil
		},
	)
	if err == nil || !strings.Contains(err.Error(), "no API client") {
		t.Errorf("expected an error about the missing client, got %v", err)
	}
}

func TestMovieProcessorLaterPageErrorIsOnlyAWarning(t *testing.T) {
	mp := processor.NewMovieProcessor(onNetflix(1, 2, 3), processor.FilterConfig{Region: "DE", DesiredProviders: netflixOnly})

	shown := 0
	err := mp.Process(
		func(page int) (*models.DiscoverResponse, error) {
			if page == 2 {
				return nil, errors.New("API error")
			}
			return &models.DiscoverResponse{Page: page, TotalPages: 3, Results: []models.Movie{{ID: page}}}, nil
		},
		func(*models.Movie, *models.MovieBundle, []string, []string) error { shown++; return nil },
	)

	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if shown != 2 {
		t.Errorf("expected the movies of pages 1 and 3, got %d", shown)
	}
}

func TestMovieProcessorProcessFuncError(t *testing.T) {
	mp := processor.NewMovieProcessor(onNetflix(1), processor.FilterConfig{
		MinRating:        7.0,
		MinVotes:         200,
		Region:           "DE",
		DesiredProviders: netflixOnly,
	})

	processCallCount := 0
	processFunc := func(movie *models.Movie, _ *models.MovieBundle, providers []string, genres []string) error {
		processCallCount++
		return errors.New("processing error")
	}

	fetchFunc := func(page int) (*models.DiscoverResponse, error) {
		return &models.DiscoverResponse{
			Results: []models.Movie{
				{
					ID:          1,
					Title:       "Test Movie",
					VoteAverage: 8.0,
					VoteCount:   1000,
				},
			},
			TotalPages: 1,
		}, nil
	}

	// Process continues even if processFunc returns error (continues to next movie)
	err := mp.Process(fetchFunc, processFunc)
	if err != nil {
		t.Fatalf("Process should not return error: %v", err)
	}

	if processCallCount != 1 {
		t.Errorf("processFunc should be called once, but was called %d times", processCallCount)
	}
}

func TestMovieProcessorRatingFilter(t *testing.T) {
	tests := []struct {
		minRating     float64
		movieRating   float64
		shouldProcess bool
	}{
		{7.0, 8.0, true},
		{7.0, 7.0, true},
		{7.0, 6.9, false},
		{8.5, 8.5, true},
		{8.5, 8.4, false},
	}

	for _, tt := range tests {
		client := onNetflix(1)
		mp := processor.NewMovieProcessor(client, processor.FilterConfig{
			MinRating:        tt.minRating,
			MinVotes:         0,
			Region:           "DE",
			DesiredProviders: netflixOnly,
		})

		processCallCount := 0
		processFunc := func(movie *models.Movie, _ *models.MovieBundle, providers []string, genres []string) error {
			processCallCount++
			return nil
		}

		fetchFunc := func(page int) (*models.DiscoverResponse, error) {
			return &models.DiscoverResponse{
				Results: []models.Movie{
					{
						ID:          1,
						Title:       "Test Movie",
						VoteAverage: tt.movieRating,
						VoteCount:   1000,
					},
				},
				TotalPages: 1,
			}, nil
		}

		mp.Process(fetchFunc, processFunc)

		if requested := len(client.calls) > 0; requested != tt.shouldProcess {
			t.Errorf("%+v: details requested = %v, only movies that pass need them", tt, requested)
		}
		if tt.shouldProcess && processCallCount != 1 {
			t.Errorf("MinRating=%.1f, MovieRating=%.1f: expected processFunc to be called, but wasn't", tt.minRating, tt.movieRating)
		}
		if !tt.shouldProcess && processCallCount != 0 {
			t.Errorf("MinRating=%.1f, MovieRating=%.1f: expected processFunc not to be called, but was", tt.minRating, tt.movieRating)
		}
	}
}

func TestMovieProcessorVotesFilter(t *testing.T) {
	tests := []struct {
		minVotes      int
		movieVotes    int
		shouldProcess bool
	}{
		{100, 200, true},
		{100, 100, true},
		{100, 99, false},
		{1000, 1000, true},
		{1000, 999, false},
	}

	for _, tt := range tests {
		client := onNetflix(1)
		mp := processor.NewMovieProcessor(client, processor.FilterConfig{
			MinRating:        0,
			MinVotes:         tt.minVotes,
			Region:           "DE",
			DesiredProviders: netflixOnly,
		})

		processCallCount := 0
		processFunc := func(movie *models.Movie, _ *models.MovieBundle, providers []string, genres []string) error {
			processCallCount++
			return nil
		}

		fetchFunc := func(page int) (*models.DiscoverResponse, error) {
			return &models.DiscoverResponse{
				Results: []models.Movie{
					{
						ID:          1,
						Title:       "Test Movie",
						VoteAverage: 8.0,
						VoteCount:   tt.movieVotes,
					},
				},
				TotalPages: 1,
			}, nil
		}

		mp.Process(fetchFunc, processFunc)

		if requested := len(client.calls) > 0; requested != tt.shouldProcess {
			t.Errorf("%+v: details requested = %v, only movies that pass need them", tt, requested)
		}
		if tt.shouldProcess && processCallCount != 1 {
			t.Errorf("MinVotes=%d, MovieVotes=%d: expected processFunc to be called, but wasn't", tt.minVotes, tt.movieVotes)
		}
		if !tt.shouldProcess && processCallCount != 0 {
			t.Errorf("MinVotes=%d, MovieVotes=%d: expected processFunc not to be called, but was", tt.minVotes, tt.movieVotes)
		}
	}
}

func TestMovieProcessorEmptyResults(t *testing.T) {
	mp := processor.NewMovieProcessor(onNetflix(), processor.FilterConfig{
		MinRating:        7.0,
		MinVotes:         200,
		Region:           "DE",
		DesiredProviders: netflixOnly,
	})

	processCallCount := 0
	processFunc := func(movie *models.Movie, _ *models.MovieBundle, providers []string, genres []string) error {
		processCallCount++
		return nil
	}

	fetchFunc := func(page int) (*models.DiscoverResponse, error) {
		return &models.DiscoverResponse{
			Results:    []models.Movie{},
			TotalPages: 0,
		}, nil
	}

	err := mp.Process(fetchFunc, processFunc)
	if err != nil {
		t.Fatalf("Process should succeed with empty results: %v", err)
	}

	if processCallCount != 0 {
		t.Errorf("processFunc should not be called for empty results, but was called %d times", processCallCount)
	}
}

// bundleClient returns details per movie ID; movies that are not in the map make the request fail.
type bundleClient struct {
	bundles map[int]*models.MovieBundle
	mu      sync.Mutex
	calls   []string // "ID language" of every request, in any order
}

func (c *bundleClient) GetMovieBundle(id int, language string) (*models.MovieBundle, error) {
	c.mu.Lock()
	c.calls = append(c.calls, fmt.Sprintf("%d %s", id, language))
	c.mu.Unlock()
	b, ok := c.bundles[id]
	if !ok {
		return nil, errors.New("request failed")
	}
	return b, nil
}

// onNetflix returns a client for movies that are on Netflix in DE.
func onNetflix(ids ...int) *bundleClient {
	c := &bundleClient{bundles: map[int]*models.MovieBundle{}}
	for _, id := range ids {
		c.bundles[id] = bundle(id, "")
	}
	return c
}

// bundle returns the details of a movie that is on Netflix in DE. An empty certification
// means that the movie has no age rating.
func bundle(id int, certification string) *models.MovieBundle {
	b := &models.MovieBundle{ID: id}
	b.WatchProviders.Results = map[string]models.RegionProviders{
		"DE": {Flatrate: []models.Provider{{ProviderName: "Netflix"}}},
	}
	if certification != "" {
		b.ReleaseDates.Results = []models.CountryReleaseDates{{
			ISO31661:     "DE",
			ReleaseDates: []models.ReleaseDateEntry{{Certification: certification}},
		}}
	}
	return b
}

func TestProcessorRequestsDetailsOncePerMovieAndPassesThemOn(t *testing.T) {
	elsewhere := bundle(2, "6")
	elsewhere.WatchProviders.Results = map[string]models.RegionProviders{
		"US": {Flatrate: []models.Provider{{ProviderName: "Netflix"}}},
	}
	client := &bundleClient{bundles: map[int]*models.MovieBundle{1: bundle(1, "6"), 2: elsewhere, 4: bundle(4, "6")}}
	mp := processor.NewMovieProcessor(client, processor.FilterConfig{
		MinRating: 7, MinVotes: 100, Region: "DE", Language: "de",
		DesiredProviders: map[string]bool{"netflix": true},
		AgeFilter:        processor.NewAgeFilter("DE", 12, false),
	})

	var shown []int
	err := mp.Process(
		func(page int) (*models.DiscoverResponse, error) {
			return &models.DiscoverResponse{Page: 1, TotalPages: 1, Results: []models.Movie{
				{ID: 1, VoteAverage: 8, VoteCount: 1000},
				{ID: 2, VoteAverage: 8, VoteCount: 1000}, // only available in another region
				{ID: 3, VoteAverage: 8, VoteCount: 1000}, // request fails
				{ID: 4, VoteAverage: 5, VoteCount: 1000}, // low rating, needs no request
			}}, nil
		},
		func(movie *models.Movie, details *models.MovieBundle, providers []string, genres []string) error {
			shown = append(shown, movie.ID)
			if details != client.bundles[movie.ID] {
				t.Errorf("movie %d: the fetched details were not passed on", movie.ID)
			}
			return nil
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	if !equalInts(shown, []int{1}) {
		t.Errorf("shown = %v, want [1]", shown)
	}
	if skipped, reason := mp.Skipped(); skipped != 1 || reason == nil {
		t.Errorf("Skipped() = %d, %v, want the failed request of movie 3", skipped, reason)
	}
	if got := strings.Join(slices.Sorted(slices.Values(client.calls)), ", "); got != "1 de, 2 de, 3 de" {
		t.Errorf("requests = %q", got)
	}
}
