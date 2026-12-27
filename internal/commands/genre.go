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

var genresCmd = &cobra.Command{
	Use:   "genres",
	Short: "List all available movie genres.",
	Long: `Display a list of all movie genres available on TMDb.
Use genre IDs or names with --genre flag in other commands.

Examples:
  tmdb genres
  tmdb genres --region FR
  tmdb genres --language en-US`,
	RunE: runGenres,
}

func init() {
	genresCmd.Flags().StringVarP(&genresRegion, "region", "r", config.DefaultRegion, "Show the genre names in the language of this region")
	genresCmd.Flags().StringVarP(&genresLanguage, "language", "l", "", "Language for genre names, overrides --region (default: the language of your region, e.g. de-DE for DE)")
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
		region := cfg.Region
		if cmd.Flags().Changed("region") {
			region = genresRegion
		}
		language = config.LanguageForRegion(region)
	}

	genres, _, err := fetchGenres(client, language)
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
