package commands

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/sebastianneubert/tmdb/internal/config"
	"github.com/sebastianneubert/tmdb/internal/display"
	"github.com/sebastianneubert/tmdb/internal/filters"
	"github.com/sebastianneubert/tmdb/internal/models"
	"github.com/sebastianneubert/tmdb/internal/parallel"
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
	cfg := commandConfig(cmd)

	finalProviders, finalMinRating, finalMinVotes, finalTimeout, _ := showsFlags.Resolve(cmd, cfg)
	finalRegion := cfg.Region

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

	locale := cfg.Locale()
	query := models.DiscoverQuery{
		Language:    locale.Language,
		Region:      finalRegion,
		ProviderIDs: providerIDs,
		SortBy:      models.SortByRating,
		MinRating:   finalMinRating - ratingMargin,
		MinVotes:    finalMinVotes,
	}

	shows, err := loadByRating(func(page int) ([]models.Show, int, error) {
		resp, err := client.DiscoverShows(page, query)
		if err != nil {
			return nil, 0, err
		}
		return resp.Results, resp.TotalPages, nil
	}, func(s models.Show) float64 { return s.VoteAverage })
	if err != nil {
		return fmt.Errorf("fetching page 1: %w", err)
	}

	resultsFound := 0
	skipped := 0         // shows whose details could not be fetched
	var skipReason error // why the first of them failed
	shows = slices.DeleteFunc(shows, func(s models.Show) bool {
		return !filters.MeetsRatingCriteria(s.VoteAverage, s.VoteCount, finalMinRating, finalMinVotes)
	})
	bundles := parallel.NewAhead(shows, func(s models.Show) (*models.ShowBundle, error) {
		return client.GetShowBundle(s.ID, query.Language)
	})
	for _, show := range shows {
		if resultsFound >= config.MaxResultsToDisplay {
			break
		}

		details, err := bundles.Next(config.MaxResultsToDisplay - resultsFound)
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
		display.DisplayShow(display.ShowDisplay{
			Number:        resultsFound,
			Title:         cmp.Or(details.LocalTitle(locale), show.GetTitle()),
			OriginalTitle: cmp.Or(details.OriginalName, show.OriginalName),
			Year:          show.GetYear(),
			Rating:        show.VoteAverage,
			Votes:         show.VoteCount,
			Providers:     availableProviders,
			TmdbID:        show.ID,
			ImdbID:        details.ExternalIDs.ImdbID,
			TvdbID:        details.ExternalIDs.TvdbID,
			Overview:      details.Translations.Overview(locale, show.Overview),
		})
	}

	display.PrintResult(resultsFound, 0, "shows")
	if skipped > 0 {
		display.PrintSkipped(skipped, "shows", skipReason)
	}

	return nil
}
