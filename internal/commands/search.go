package commands

import (
	"fmt"
	"strings"

	"github.com/sebastianneubert/tmdb/internal/config"
	"github.com/sebastianneubert/tmdb/internal/display"
	"github.com/sebastianneubert/tmdb/internal/filters"
	"github.com/sebastianneubert/tmdb/internal/processor"
	"github.com/spf13/cobra"
)

var searchFlags = MovieCommandFlags{}

var (
	searchMaxResults int
)

var searchCmd = &cobra.Command{
	Use:   "search [query]",
	Short: "Search for movies by title.",
	Long: `Search for movies by title and show ratings and streaming availability.

Examples:
  tmdb search "star"
  tmdb search "star wars" --min-rating 7.0
  tmdb search "matrix" --region US --providers Netflix,Amazon --genre Action`,
	Args: cobra.MinimumNArgs(1),
	RunE: runSearch,
}

func init() {
	searchFlags.Register(searchCmd, true)
	searchFlags.RegisterAge(searchCmd)
	searchCmd.Flags().IntVar(&searchMaxResults, "max", 20, "Maximum results to display")
}

func runSearch(cmd *cobra.Command, args []string) error {
	cfg := config.Get()
	query := strings.Join(args, " ")

	finalRegion, finalProviders, finalMinRating, finalMinVotes, finalTimeout, searchGenre := searchFlags.Resolve(cmd, cfg)
	maxAge, includeUnrated := searchFlags.ResolveAge(cmd, cfg)

	client, err := newClient(cfg.APIKey, finalTimeout)
	if err != nil {
		return err
	}

	desiredProviders := filters.ParseProviders(finalProviders)
	genreList, genreMap, err := loadGenres(client, config.LanguageForRegion(finalRegion), searchGenre)
	if err != nil {
		return err
	}
	ageFilter := processor.NewAgeFilter(client, finalRegion, maxAge, includeUnrated)

	fmt.Printf("🔍 Searching for: \"%s\"\n", query)
	fmt.Printf("Criteria: Min Rating: %.1f | Min Votes: %d\n", finalMinRating, finalMinVotes)
	fmt.Printf("Filtering for [%s] in region [%s]\n\n", finalProviders, strings.ToUpper(finalRegion))
	printAgeFilterNotice(maxAge, includeUnrated, finalRegion)

	searchResp, err := client.SearchMovie(query, config.LanguageForRegion(finalRegion), finalRegion)
	if err != nil {
		return fmt.Errorf("searching: %w", err)
	}

	if len(searchResp.Results) == 0 {
		fmt.Printf("No movies found for \"%s\"\n", query)
		return nil
	}

	fmt.Printf("Found %d movies, filtering...\n\n", len(searchResp.Results))

	fetcher := display.NewDetailsFetcher(client, finalRegion, genreList)
	resultsFound := 0

	for _, movie := range searchResp.Results {
		if resultsFound >= searchMaxResults {
			break
		}

		// Use processor pattern for filtering
		m := movie

		// Apply rating and vote filters
		if !filters.MeetsRatingCriteria(m.VoteAverage, m.VoteCount, finalMinRating, finalMinVotes) {
			continue
		}

		// Check streaming availability
		providerData, err := client.GetWatchProviders(m.ID, finalRegion)
		if err != nil {
			continue
		}

		availableProviders, isAvailable := filters.CheckAvailability(providerData, desiredProviders)
		if !isAvailable {
			continue
		}

		if searchGenre != "" && !filters.FilterByGenre(&m, searchGenre, genreMap) {
			continue
		}

		// Age filter last: it costs one extra API call per movie
		if !ageFilter.Allows(m.ID) {
			continue
		}

		// Movie matches all criteria
		resultsFound++

		genreNames := filters.GetGenreNames(m.GenreIDs, genreList)
		movieDisplay := fetcher.BuildMovieDisplaySimple(resultsFound, &m, availableProviders, genreNames)
		movieDisplay.AgeRating = ageFilter.AgeLabel(m.ID)
		display.DisplayMovie(movieDisplay)
	}

	if summary := ageFilter.Summary(); summary != "" {
		fmt.Println(summary)
	}

	if resultsFound == 0 {
		display.PrintSearchNoResults(query, len(searchResp.Results), finalMinRating, finalMinVotes)
	} else {
		display.PrintSearchCompleteMessage(resultsFound, len(searchResp.Results))
	}

	return nil
}
