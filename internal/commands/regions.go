package commands

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/sebastianneubert/tmdb/internal/config"
	"github.com/sebastianneubert/tmdb/internal/display"
	"github.com/sebastianneubert/tmdb/internal/models"
	"github.com/spf13/cobra"
)

var regionsCmd = &cobra.Command{
	Use:   "regions",
	Short: "List the regions TMDb has streaming providers for.",
	Long: `Display the regions TMDb has streaming providers for, with the code to use for REGION in your
config or for --region. The region of your config is marked with a check mark.

The last column is the language of titles, descriptions and genre names for this region. Set
TMDB_LANGUAGE in your config to use another one, see tmdb config languages.`,
	Args: cobra.NoArgs,
	RunE: runRegions,
}

func runRegions(cmd *cobra.Command, args []string) error {
	cfg := config.Get()

	client, err := newClient(cfg.APIKey, cfg.Timeout)
	if err != nil {
		return err
	}

	display.Status("Fetching regions…")

	resp, err := client.GetRegions()
	if err != nil {
		return fmt.Errorf("fetching regions: %w", err)
	}

	if len(resp.Results) == 0 {
		display.PrintNothingFound("No regions found")
		return nil
	}

	regions := resp.Results
	slices.SortFunc(regions, func(a, b models.Region) int {
		return cmp.Or(cmp.Compare(a.Name, b.Name), cmp.Compare(a.Code, b.Code))
	})

	inUse := normalizeRegion(cfg.Region)
	known := false
	rows := make([]display.CodeRow, len(regions))
	for i, r := range regions {
		rows[i] = display.CodeRow{Code: r.Code, Name: r.Name, Detail: config.LanguageForRegion(r.Code), Marked: r.Code == inUse}
		known = known || r.Code == inUse
	}
	display.PrintListHeader("🌍", "Regions", fmt.Sprintf("%d regions with streaming providers, and their language, ✓ = in use", len(rows)))
	display.PrintCodeRows(rows)
	display.Println()

	switch {
	case known:
		display.PrintHint("In use: " + inUse + ", from REGION")
	case config.CheckRegion(cfg.Region) != nil:
		display.PrintWarning(fmt.Sprintf("Your REGION %q is not a country code", cfg.Region))
	default:
		display.PrintWarning("TMDb has no streaming providers for your REGION " + inUse)
	}
	display.PrintHint("Change it with REGION in your config, or use --region")
	if language := strings.TrimSpace(cfg.Language); language != "" {
		display.PrintHint("Your " + config.LanguageSetting + "=" + language + " replaces the language of the region")
	}
	return nil
}
