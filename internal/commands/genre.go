package commands

import (
	"fmt"
	"sort"

	"github.com/sebastianneubert/tmdb/internal/config"
	"github.com/sebastianneubert/tmdb/internal/display"
	"github.com/spf13/cobra"
)

var (
	genresLanguage string
	genresRegion   string
)

func newGenresCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "genres",
		Short: "List all available movie genres.",
		Long: `Display a list of all movie genres available on TMDb.
Use genre IDs or names with --genre flag in other commands.

Examples:
  tmdb config genres
  tmdb config genres --region FR
  tmdb config genres --language en`,
		RunE: runGenres,
	}
	cmd.Flags().StringVarP(&genresRegion, "region", "r", config.DefaultRegion, "Show the genre names in the language of this region")
	cmd.Flags().StringVarP(&genresLanguage, "language", "l", "", "Language for genre names, overrides --region, see tmdb config languages (default: TMDB_LANGUAGE or the language of your region)")
	return cmd
}

func runGenres(cmd *cobra.Command, args []string) error {
	cfg := config.Get()

	client, err := newClient(cfg.APIKey, cfg.Timeout)
	if err != nil {
		return err
	}

	display.Status("Fetching genres…")

	region := ""
	if cmd.Flags().Changed("region") {
		region = genresRegion
	}

	genres, _, err := fetchGenres(client, cfg.GenreLanguage(genresLanguage, region))
	if err != nil {
		return fmt.Errorf("fetching genres: %w", err)
	}

	if len(genres) == 0 {
		display.PrintNothingFound("No genres found")
		return nil
	}

	// Sort genres by name
	sort.Slice(genres, func(i, j int) bool {
		return genres[i].Name < genres[j].Name
	})

	rows := make([]display.IDRow, len(genres))
	for i, genre := range genres {
		rows[i] = display.IDRow{Name: genre.Name, ID: genre.ID}
	}
	display.PrintListHeader("🎭", "Movie Genres", fmt.Sprintf("%d genres with their TMDb IDs", len(rows)))
	display.PrintIDRows(rows, 2)
	display.Println()
	display.PrintHint(fmt.Sprintf("Filter by name, English name or ID: tmdb top --genre %q", rows[0].Name))

	return nil
}
