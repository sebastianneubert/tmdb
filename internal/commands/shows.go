package commands

import (
	"fmt"

	"github.com/sebastianneubert/tmdb/internal/config"
	"github.com/sebastianneubert/tmdb/internal/display"
	"github.com/sebastianneubert/tmdb/internal/filters"
	"github.com/spf13/cobra"
)

var showsFlags = MovieCommandFlags{}

var showsCmd = &cobra.Command{
	Use:   "shows",
	Short: "Find top-rated TV shows available on your streaming providers.",
	Long:  "Queries TMDb's Top Rated TV Shows list and checks streaming availability.",
	RunE:  runShows,
}

func init() {
	showsFlags.Register(showsCmd, false) // Shows command doesn't have genre filter yet
}

func runShows(cmd *cobra.Command, args []string) error {
	cfg := config.Get()

	finalRegion, finalProviders, finalMinRating, finalMinVotes, finalTimeout, _ := showsFlags.Resolve(cmd, cfg)

	client, err := newClient(cfg.APIKey, finalTimeout)
	if err != nil {
		return err
	}

	desiredProviders := filters.ParseProviders(finalProviders)

	display.PrintHeader(display.SearchInfo{
		Icon:      "📺",
		Title:     "Top Rated TV Shows",
		MinRating: finalMinRating,
		MinVotes:  finalMinVotes,
		Region:    finalRegion,
		Providers: finalProviders,
	})

	resultsFound := 0
	skipped := 0         // shows whose details could not be fetched
	var skipReason error // why the first of them failed
	for page := 1; page <= config.MaxPagesToSearch && resultsFound < config.MaxResultsToDisplay; page++ {
		display.Status("Fetching page %d…", page)

		resp, err := client.GetTopRatedShows(page, config.LanguageForRegion(finalRegion))
		if err != nil {
			if page == 1 {
				return fmt.Errorf("fetching page 1: %w", err)
			}
			display.Printf("Warning: Failed to fetch page %d: %v\n", page, err)
			continue
		}

		for _, show := range resp.Results {
			if resultsFound >= config.MaxResultsToDisplay {
				break
			}

			if !filters.MeetsRatingCriteria(show.VoteAverage, show.VoteCount, finalMinRating, finalMinVotes) {
				continue
			}

			details, err := client.GetShowBundle(show.ID, config.LanguageForRegion(finalRegion))
			if err != nil {
				if skipped == 0 {
					skipReason = err
				}
				skipped++
				continue
			}

			availableProviders, isAvailable := filters.CheckAvailability(details.WatchProviders.Results[finalRegion], desiredProviders)
			if !isAvailable {
				continue
			}

			resultsFound++
			englishTitle := details.EnglishTitle()
			if englishTitle == "" {
				englishTitle = show.OriginalName
			}

			display.DisplayShow(display.ShowDisplay{
				Number:       resultsFound,
				Title:        show.GetTitle(),
				EnglishTitle: englishTitle,
				Year:         show.GetYear(),
				Rating:       show.VoteAverage,
				Votes:        show.VoteCount,
				Providers:    availableProviders,
				TmdbID:       show.ID,
				ImdbID:       details.ExternalIDs.ImdbID,
				TvdbID:       details.ExternalIDs.TvdbID,
				Overview:     show.Overview,
			})
		}

		if page >= resp.TotalPages {
			break
		}
	}

	display.PrintResult(resultsFound, 0, "shows")
	if skipped > 0 {
		display.PrintSkipped(skipped, "shows", skipReason)
	}

	return nil
}
