package commands

import (
	"fmt"

	"github.com/sebastianneubert/tmdb/internal/config"
	"github.com/sebastianneubert/tmdb/internal/display"
	"github.com/sebastianneubert/tmdb/internal/filters"
	"github.com/sebastianneubert/tmdb/internal/models"
	"github.com/sebastianneubert/tmdb/internal/processor"
	"github.com/spf13/cobra"
)

var popularFlags = MovieCommandFlags{}

var popularCmd = &cobra.Command{
	Use:   "popular",
	Short: "Find popular movies available on your streaming providers.",
	Long:  "Queries TMDb's Popular Movies list and checks streaming availability.",
	RunE:  runPopular,
}

func init() {
	popularFlags.Register(popularCmd, true)
	popularFlags.RegisterAge(popularCmd)
}

func runPopular(cmd *cobra.Command, args []string) error {
	cfg := config.Get()

	finalRegion, finalProviders, finalMinRating, finalMinVotes, finalTimeout, popularGenre := popularFlags.Resolve(cmd, cfg)
	maxAge, includeUnrated := popularFlags.ResolveAge(cmd, cfg)

	client, err := newClient(cfg.APIKey, finalTimeout)
	if err != nil {
		return err
	}

	desiredProviders := filters.ParseProviders(finalProviders)
	genreList, genreMap, err := loadGenres(client, config.LanguageForRegion(finalRegion), popularGenre)
	if err != nil {
		return err
	}

	display.PrintHeader(display.SearchInfo{
		Icon:           "🔥",
		Title:          "Popular Movies",
		MinRating:      finalMinRating,
		MinVotes:       finalMinVotes,
		Region:         finalRegion,
		Providers:      finalProviders,
		Genre:          popularGenre,
		MaxAge:         maxAge,
		IncludeUnrated: includeUnrated,
	})

	ageFilter := processor.NewAgeFilter(finalRegion, maxAge, includeUnrated)

	processor := processor.NewMovieProcessor(client, processor.FilterConfig{
		MinRating:        finalMinRating,
		MinVotes:         finalMinVotes,
		Region:           finalRegion,
		GenreFilter:      popularGenre,
		DesiredProviders: desiredProviders,
		GenreList:        genreList,
		GenreMap:         genreMap,
		AgeFilter:        ageFilter,
	})

	resultsFound := 0

	err = processor.Process(
		func(page int) (*models.DiscoverResponse, error) {
			return client.GetPopularMovies(page, config.LanguageForRegion(finalRegion))
		},
		func(movie *models.Movie, details *models.MovieBundle, providers []string, genres []string) error {
			resultsFound++
			movieDisplay := display.NewMovieDisplay(resultsFound, movie, details, providers, genres)
			movieDisplay.AgeRating = ageFilter.AgeLabel(movie.ID)
			display.DisplayMovie(movieDisplay)
			return nil
		},
	)

	if err != nil {
		return fmt.Errorf("processing movies: %w", err)
	}

	display.PrintResult(resultsFound, 0, "movies")
	if skipped, reason := processor.Skipped(); skipped > 0 {
		display.PrintSkipped(skipped, "movies", reason)
	}
	if summary := ageFilter.Summary(); summary != "" {
		display.PrintHint(summary)
	}

	return nil
}
