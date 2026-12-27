package processor

import (
	"fmt"

	"github.com/sebastianneubert/tmdb/internal/config"
	"github.com/sebastianneubert/tmdb/internal/display"
	"github.com/sebastianneubert/tmdb/internal/filters"
	"github.com/sebastianneubert/tmdb/internal/models"
)

// FilterConfig holds all configuration needed for processing and filtering movies
type FilterConfig struct {
	MinRating        float64
	MinVotes         int
	Region           string
	GenreFilter      string
	DesiredProviders map[string]bool
	GenreList        []models.Genre
	GenreMap         map[string]int
	// AgeFilter hides movies with a too high age recommendation. nil = no age filter.
	AgeFilter *AgeFilter
}

// BundleClient is the part of the TMDb API the processor needs.
type BundleClient interface {
	GetMovieBundle(movieID int, language string) (*models.MovieBundle, error)
}

// MovieProcessor handles fetching, filtering, and processing movies
type MovieProcessor struct {
	client BundleClient
	config FilterConfig

	skipped   int   // movies whose details could not be fetched
	skipError error // why the first of them failed
}

// NewMovieProcessor creates a new MovieProcessor instance
// A nil client skips the streaming availability check.
func NewMovieProcessor(client BundleClient, config FilterConfig) *MovieProcessor {
	return &MovieProcessor{
		client: client,
		config: config,
	}
}

// Skipped returns how many movies Process left out because the request for their details
// failed, and the error of the first one.
func (mp *MovieProcessor) Skipped() (int, error) {
	return mp.skipped, mp.skipError
}

// ProcessMovieFunc is the callback function type for processing each movie that passes filters
// It receives the filtered movie, its details, available providers, and genre names
type ProcessMovieFunc func(*models.Movie, *models.MovieBundle, []string, []string) error

// FetchFunc is the callback function type for fetching a page of movies from the API
type FetchFunc func(page int) (*models.DiscoverResponse, error)

// Process fetches movies page by page, applies all filters, and calls processFunc for each matching movie
// It returns an error if the first page cannot be fetched; failures of later pages are only warnings.
// The apiCall parameter allows different API endpoints (top-rated, popular, search, etc.)
// The processFunc parameter allows different display/processing logic per command
func (mp *MovieProcessor) Process(apiCall FetchFunc, processFunc ProcessMovieFunc) error {
	resultsFound := 0

	for page := 1; page <= config.MaxPagesToSearch && resultsFound < config.MaxResultsToDisplay; page++ {
		display.Status("Fetching page %d…", page)

		resp, err := apiCall(page)
		if err != nil {
			if page == 1 {
				// Nothing was loaded: most likely a wrong API key or no connection.
				return fmt.Errorf("fetching page 1: %w", err)
			}
			display.Printf("Warning: Failed to fetch page %d: %v\n", page, err)
			continue
		}

		for _, movie := range resp.Results {
			if resultsFound >= config.MaxResultsToDisplay {
				break
			}

			// Apply rating and vote filters
			if !filters.MeetsRatingCriteria(movie.VoteAverage, movie.VoteCount, mp.config.MinRating, mp.config.MinVotes) {
				continue
			}

			// Apply genre filter
			if mp.config.GenreFilter != "" && !filters.FilterByGenre(&movie, mp.config.GenreFilter, mp.config.GenreMap) {
				continue
			}

			// Check streaming availability. This needs a request, so it only runs for movies
			// that passed the filters above. If no client is provided (e.g. in tests),
			// assume availability so tests can focus on filtering logic.
			var availableProviders []string
			bundle := &models.MovieBundle{ID: movie.ID}
			if mp.client != nil {
				bundle, err = mp.client.GetMovieBundle(movie.ID, config.LanguageForRegion(mp.config.Region))
				if err != nil {
					if mp.skipped == 0 {
						mp.skipError = err
					}
					mp.skipped++
					continue
				}
				var isAvailable bool
				availableProviders, isAvailable = filters.CheckAvailability(bundle.WatchProviders.Results[mp.config.Region], mp.config.DesiredProviders)
				if !isAvailable {
					continue
				}
			}

			// Apply the age filter last, so that its summary only counts movies that
			// would have been shown without it.
			if !mp.config.AgeFilter.Allows(bundle) {
				continue
			}

			// Movie passed all filters
			resultsFound++
			genreNames := filters.GetGenreNames(movie.GenreIDs, mp.config.GenreList)

			// Call the processing function with filtered results
			if err := processFunc(&movie, bundle, availableProviders, genreNames); err != nil {
				continue
			}
		}

		if page >= resp.TotalPages {
			break
		}
	}

	return nil
}
