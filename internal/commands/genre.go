package commands

import (
	"fmt"
	"sort"

	"github.com/sebastianneubert/tmdb/internal/display"
	"github.com/spf13/cobra"
)

func newGenresCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "genres",
		Short: "List all available movie genres.",
		Long: `Display a list of all movie genres available on TMDb.
Use genre IDs or names with --genre flag in other commands.

The names are in the language of --language, --region, TMDB_LANGUAGE or REGION, in this order.

Examples:
  tmdb config genres
  tmdb config genres --region FR
  tmdb config genres --language en`,
		RunE: runGenres,
	}
}

func runGenres(cmd *cobra.Command, args []string) error {
	cfg := commandConfig(cmd)

	client, err := newClient(cfg.APIKey, cfg.Timeout)
	if err != nil {
		return err
	}

	display.Status("Fetching genres…")

	genres, _, err := fetchGenres(client, cfg.Locale().Language)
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
