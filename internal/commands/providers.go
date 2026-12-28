package commands

import (
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/sebastianneubert/tmdb/internal/config"
	"github.com/sebastianneubert/tmdb/internal/display"
	"github.com/sebastianneubert/tmdb/internal/filters"
	"github.com/sebastianneubert/tmdb/internal/models"
	"github.com/spf13/cobra"
)

var (
	providersRegion string
	providersSearch string
)

func newProvidersCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "providers",
		Short: "List streaming providers known to TMDb for a region.",
		Long: `Display the streaming providers TMDb knows for a region, exactly as TMDb names them.
Providers matched by your current --providers setting are marked with a check mark.
Entries of your setting that match no provider at all are reported as well.

Examples:
  tmdb config providers
  tmdb config providers --region AT
  tmdb config providers --search disney`,
		RunE: runProviders,
	}
	cmd.Flags().StringVarP(&providersRegion, "region", "r", config.DefaultRegion, "Watch region")
	cmd.Flags().StringVarP(&providersSearch, "search", "s", "", "Only show providers whose name contains this text")
	return cmd
}

func runProviders(cmd *cobra.Command, args []string) error {
	cfg := config.Get()

	region := cfg.Region
	if cmd.Flags().Changed("region") {
		region = providersRegion
	}
	region = normalizeRegion(region)

	client, err := newClient(cfg.APIKey, cfg.Timeout)
	if err != nil {
		return err
	}

	display.Status("Fetching streaming providers…")

	resp, err := client.GetWatchProviderList(region)
	if err != nil {
		return fmt.Errorf("fetching providers: %w", err)
	}

	if len(resp.Results) == 0 {
		display.PrintNothingFound("No providers found for region " + region)
		return nil
	}

	all := resp.Results
	sort.Slice(all, func(i, j int) bool {
		return strings.ToLower(all[i].Name) < strings.ToLower(all[j].Name)
	})

	desired := filters.ParseProviders(cfg.Providers)

	shown := all
	if providersSearch != "" {
		needle := strings.ToLower(providersSearch)
		shown = nil
		for _, p := range all {
			if strings.Contains(strings.ToLower(p.Name), needle) {
				shown = append(shown, p)
			}
		}
		if len(shown) == 0 {
			display.PrintNothingFound(fmt.Sprintf("No providers matching %q in %s", providersSearch, region))
			return nil
		}
	}

	rows := make([]display.IDRow, len(shown))
	for i, p := range shown {
		rows[i] = display.IDRow{Name: p.Name, ID: p.ID, Marked: matchesProvider(p.Name, desired)}
	}
	description := fmt.Sprintf("%d providers, ✓ = in your settings", len(all))
	if len(shown) < len(all) {
		description = fmt.Sprintf("%d of %s", len(shown), description)
	}
	display.PrintListHeader("📺", "Streaming Providers in "+region, description)
	display.PrintIDRows(rows, 1)
	display.Println()
	display.PrintHint("Your providers: " + strings.ReplaceAll(cfg.Providers, ",", ", "))

	// Report entries of the current setting that match no provider in this region.
	unmatched := unknownProviders(all, desired)

	if len(unmatched) > 0 {
		display.Println()
		display.PrintWarning("Not known in " + region + ", will never match: " + strings.Join(unmatched, ", "))
		display.PrintHint("Use the names from the list, e.g. --providers \"Netflix,Disney Plus\"")
	}

	return nil
}

// unknownProviders returns the desired names that match none of the providers, sorted.
func unknownProviders(all []models.ProviderInfo, desired map[string]bool) []string {
	var unknown []string
	for name := range desired {
		if name == "" {
			continue // e.g. from a trailing comma
		}
		single := map[string]bool{name: true}
		if !slices.ContainsFunc(all, func(p models.ProviderInfo) bool { return matchesProvider(p.Name, single) }) {
			unknown = append(unknown, name)
		}
	}
	sort.Strings(unknown)
	return unknown
}

// matchesProvider reuses the matching logic of the search commands for a single provider name.
func matchesProvider(name string, desired map[string]bool) bool {
	_, ok := filters.CheckAvailability(models.RegionProviders{
		Flatrate: []models.Provider{{ProviderName: name}},
	}, desired)
	return ok
}
