package commands

import (
	"fmt"
	"sort"
	"strings"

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

	fmt.Printf("🎭 Fetching movie genres...\n\n")

	language := genresLanguage
	if language == "" {
		language = config.LanguageForRegion(cfg.Region)
	}

	genreResp, err := client.GetGenres(language)
	if err != nil {
		return fmt.Errorf("fetching genres: %w", err)
	}

	if len(genreResp.Genres) == 0 {
		fmt.Println("No genres found.")
		return nil
	}

	// Sort genres by name
	sort.Slice(genreResp.Genres, func(i, j int) bool {
		return genreResp.Genres[i].Name < genreResp.Genres[j].Name
	})

	display.Println(display.SeparatorStyle.Render(strings.Repeat("=", 60)))
	fmt.Printf("Available Movie Genres (%d total)\n", len(genreResp.Genres))
	display.Println(display.SeparatorStyle.Render(strings.Repeat("=", 60)))

	// Display in two columns
	half := (len(genreResp.Genres) + 1) / 2
	for i := 0; i < half; i++ {
		left := genreResp.Genres[i]
		leftText := fmt.Sprintf("%-20s %-5d", left.Name, left.ID)

		if i+half < len(genreResp.Genres) {
			right := genreResp.Genres[i+half]
			rightText := fmt.Sprintf("%-20s %-5d", right.Name, right.ID)
			display.Printf("%s | %s\n",
				display.ProviderStyle.Render(leftText),
				display.ProviderStyle.Render(rightText))
		} else {
			display.Printf("%s\n", display.ProviderStyle.Render(leftText))
		}
	}

	display.Println(display.SeparatorStyle.Render(strings.Repeat("=", 60)))
	fmt.Println("\n💡 Usage examples:")
	fmt.Println("   tmdb top --genre Action")
	fmt.Println("   tmdb search \"star\" --genre \"Science Fiction\"")
	fmt.Println("   tmdb actor \"Tom Hanks\" --genre Drama")

	return nil
}
