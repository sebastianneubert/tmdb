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
)

var genresCmd = &cobra.Command{
	Use:   "genres",
	Short: "List all available movie genres.",
	Long: `Display a list of all movie genres available on TMDb.
Use genre IDs or names with --genre flag in other commands.

Examples:
  tmdb genres
  tmdb genres --language en-US`,
	RunE: runGenres,
}

func init() {
	genresCmd.Flags().StringVarP(&genresLanguage, "language", "l", "", "Language for genre names (default: the language of your region, e.g. de-DE for DE)")
}

func runGenres(cmd *cobra.Command, args []string) error {
	cfg := config.Get()

	client, err := newClient(cfg.APIKey, cfg.Timeout)
	if err != nil {
		return err
	}

	display.Status("Fetching genres…")

	language := genresLanguage
	if language == "" {
		language = config.LanguageForRegion(cfg.Region)
	}

	genreResp, err := client.GetGenres(language)
	if err != nil {
		return fmt.Errorf("fetching genres: %w", err)
	}

	if len(genreResp.Genres) == 0 {
		display.PrintNothingFound("No genres found")
		return nil
	}

	// Sort genres by name
	sort.Slice(genreResp.Genres, func(i, j int) bool {
		return genreResp.Genres[i].Name < genreResp.Genres[j].Name
	})

	rows := make([]display.IDRow, len(genreResp.Genres))
	for i, genre := range genreResp.Genres {
		rows[i] = display.IDRow{Name: genre.Name, ID: genre.ID}
	}
	display.PrintListHeader("🎭", "Movie Genres", fmt.Sprintf("%d genres with their TMDb IDs", len(rows)))
	display.PrintIDRows(rows, 2)
	display.Println()
	display.PrintHint(fmt.Sprintf("Filter by name, English name or ID: tmdb top --genre %q", rows[0].Name))

	return nil
}
