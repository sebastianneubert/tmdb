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
	searchVerbose    bool
)

var searchCmd = &cobra.Command{
	Use:   "search [query]",
	Short: "Search for movies by title.",
	Long: `Search for movies by title and show ratings and streaming availability.

Examples:
  tmdb search "star"
  tmdb search "star wars" --min-rating 7.0
  tmdb search "matrix" --region US --providers Netflix,Amazon --genre Action
  tmdb search "star" -v`,
	Args: cobra.MinimumNArgs(1),
	RunE: runSearch,
}

func init() {
	searchFlags.Register(searchCmd, true)
	searchFlags.RegisterAge(searchCmd)
	searchCmd.Flags().IntVar(&searchMaxResults, "max", 20, "Maximum results to display")
	registerVerboseFlag(searchCmd, &searchVerbose)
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

	display.PrintHeader(display.SearchInfo{
		Icon:           "🔍",
		Title:          query,
		MinRating:      finalMinRating,
		MinVotes:       finalMinVotes,
		Region:         finalRegion,
		Providers:      finalProviders,
		Genre:          searchGenre,
		MaxAge:         maxAge,
		IncludeUnrated: includeUnrated,
	})
	display.Status("Searching…")

	searchResp, err := client.SearchMovie(query, config.LanguageForRegion(finalRegion), finalRegion)
	if err != nil {
		return fmt.Errorf("searching: %w", err)
	}

	if len(searchResp.Results) == 0 {
		display.PrintNothingFound(fmt.Sprintf("No movies found for %q", query))
		return nil
	}

	fetcher := display.NewDetailsFetcher(client, finalRegion, genreList)
	resultsFound := 0
	filter := &movieFilter{
		client:           client,
		region:           finalRegion,
		minRating:        finalMinRating,
		minVotes:         finalMinVotes,
		desiredProviders: desiredProviders,
		genre:            searchGenre,
		genreMap:         genreMap,
		age:              ageFilter,
	}

	for i, movie := range searchResp.Results {
		if resultsFound >= searchMaxResults {
			break
		}

		display.Status("Filtering %d/%d…", i+1, len(searchResp.Results))
		m := movie
		availableProviders, ok := filter.allows(&m)
		if !ok {
			continue
		}

		// Movie matches all criteria
		resultsFound++

		genreNames := filters.GetGenreNames(m.GenreIDs, genreList)
		movieDisplay := fetcher.BuildMovieDisplaySimple(resultsFound, &m, availableProviders, genreNames)
		movieDisplay.AgeRating = ageFilter.AgeLabel(m.ID)
		display.DisplayMovie(movieDisplay)
	}

	display.PrintResult(resultsFound, filter.checked(resultsFound), "movies")
	filter.printNotChecked(resultsFound, len(searchResp.Results))
	filter.printHidden(searchVerbose)

	return nil
}
