package commands

import (
	"fmt"
	"sort"

	"github.com/sebastianneubert/tmdb/internal/config"
	"github.com/sebastianneubert/tmdb/internal/display"
	"github.com/sebastianneubert/tmdb/internal/filters"
	"github.com/sebastianneubert/tmdb/internal/models"
	"github.com/spf13/cobra"
)

var showsFlags = MovieCommandFlags{}

var showsCmd = &cobra.Command{
	Use:   "shows",
	Short: "Find top-rated TV shows available on your streaming providers.",
	Long:  "Lists the TV shows on your streaming providers with the best TMDb rating.",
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
	providerIDs, unknown, err := lookUpProviders(client.GetShowWatchProviderList, finalRegion, desiredProviders)
	if err != nil {
		return err
	}

	display.PrintHeader(display.SearchInfo{
		Icon:      "📺",
		Title:     "Top Rated TV Shows",
		MinRating: finalMinRating,
		MinVotes:  finalMinVotes,
		Region:    finalRegion,
		Providers: finalProviders,
		SortedBy:  sortNames[models.SortByRating],
	})
	printUnknownProviders(finalRegion, unknown)

	query := models.DiscoverQuery{
		Language:    config.LanguageForRegion(finalRegion),
		Region:      finalRegion,
		ProviderIDs: providerIDs,
		SortBy:      models.SortByRating,
		MinRating:   finalMinRating - ratingMargin,
		MinVotes:    finalMinVotes,
	}

	resultsFound := 0
	skipped := 0         // shows whose details could not be fetched
	var skipReason error // why the first of them failed
	for page := 1; page <= config.MaxPagesToSearch && resultsFound < config.MaxResultsToDisplay; page++ {
		display.Status("Fetching page %d…", page)

		resp, err := client.DiscoverShows(page, query)
		if err != nil {
			if page == 1 {
				return fmt.Errorf("fetching page 1: %w", err)
			}
			display.Printf("Warning: Failed to fetch page %d: %v\n", page, err)
			continue
		}

		// TMDb sorts by a rating that can be slightly older than the one it returns.
		sort.SliceStable(resp.Results, func(i, j int) bool {
			return resp.Results[i].VoteAverage > resp.Results[j].VoteAverage
		})

		for _, show := range resp.Results {
			if resultsFound >= config.MaxResultsToDisplay {
				break
			}

			if !filters.MeetsRatingCriteria(show.VoteAverage, show.VoteCount, finalMinRating, finalMinVotes) {
				continue
			}

			details, err := client.GetShowBundle(show.ID, query.Language)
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
