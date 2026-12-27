package commands

import (
	"fmt"
	"time"

	"github.com/sebastianneubert/tmdb/internal/config"
	"github.com/sebastianneubert/tmdb/internal/display"
	"github.com/sebastianneubert/tmdb/internal/filters"
	"github.com/sebastianneubert/tmdb/internal/models"
	"github.com/sebastianneubert/tmdb/internal/processor"
	"github.com/spf13/cobra"
)

var (
	topFlags = MovieCommandFlags{}
	topYear  int
)

var topCmd = &cobra.Command{
	Use:   "top",
	Short: "Find top-rated movies available on your streaming providers.",
	Long:  "Queries TMDb's Top Rated Movies list and checks streaming availability.",
	RunE:  runTop,
}

func init() {
	topFlags.Register(topCmd, true)
	topFlags.RegisterAge(topCmd)
	topCmd.Flags().IntVarP(&topYear, "year", "y", 0, "Only movies released in this year (e.g. 2024)")
}

func runTop(cmd *cobra.Command, args []string) error {
	cfg := config.Get()

	if topYear != 0 && (topYear < 1888 || topYear > time.Now().Year()+1) {
		return fmt.Errorf("invalid year %d", topYear)
	}

	finalRegion, finalProviders, finalMinRating, finalMinVotes, finalTimeout, topGenre := topFlags.Resolve(cmd, cfg)
	maxAge, includeUnrated := topFlags.ResolveAge(cmd, cfg)

	client, err := newClient(cfg.APIKey, finalTimeout)
	if err != nil {
		return err
	}

	desiredProviders := filters.ParseProviders(finalProviders)
	genreList, genreMap, err := loadGenres(client, config.LanguageForRegion(finalRegion), topGenre)
	if err != nil {
		return err
	}

	title := "Top Rated Movies"
	if topYear > 0 {
		title = fmt.Sprintf("Top Rated Movies of %d", topYear)
	}
	display.PrintHeader(display.SearchInfo{
		Icon:           "🏆",
		Title:          title,
		MinRating:      finalMinRating,
		MinVotes:       finalMinVotes,
		Region:         finalRegion,
		Providers:      finalProviders,
		Genre:          topGenre,
		MaxAge:         maxAge,
		IncludeUnrated: includeUnrated,
	})

	ageFilter := processor.NewAgeFilter(finalRegion, maxAge, includeUnrated)

	processor := processor.NewMovieProcessor(client, processor.FilterConfig{
		MinRating:        finalMinRating,
		MinVotes:         finalMinVotes,
		Region:           finalRegion,
		GenreFilter:      topGenre,
		DesiredProviders: desiredProviders,
		GenreList:        genreList,
		GenreMap:         genreMap,
		AgeFilter:        ageFilter,
	})

	resultsFound := 0

	err = processor.Process(
		func(page int) (*models.DiscoverResponse, error) {
			if topYear > 0 {
				return client.GetTopRatedMoviesByYear(page, config.LanguageForRegion(finalRegion), topYear, finalMinVotes)
			}
			return client.GetTopRatedMovies(page, config.LanguageForRegion(finalRegion))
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
