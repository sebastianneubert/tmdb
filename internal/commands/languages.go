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

var languagesCmd = &cobra.Command{
	Use:   "languages",
	Short: "List the languages for titles, descriptions and genre names.",
	Long: `Display the languages TMDb supports, with the text to use for TMDB_LANGUAGE in your config
or for tmdb genres --language. The language in use is marked with a check mark.

Without TMDB_LANGUAGE the language of your REGION is used.`,
	Args: cobra.NoArgs,
	RunE: runLanguages,
}

func runLanguages(cmd *cobra.Command, args []string) error {
	cfg := config.Get()

	client, err := newClient(cfg.APIKey, cfg.Timeout)
	if err != nil {
		return err
	}

	display.Status("Fetching languages…")

	ids, err := client.GetTranslations()
	if err != nil {
		return fmt.Errorf("fetching languages: %w", err)
	}
	names, err := client.GetLanguages()
	if err != nil {
		return fmt.Errorf("fetching the names of the languages: %w", err)
	}

	if len(ids) == 0 {
		display.PrintNothingFound("No languages found")
		return nil
	}

	inUse, source, problem := languageInUse(cfg)
	rows := languageRows(ids, names, inUse)
	display.PrintListHeader("🌐", "Languages", fmt.Sprintf("%d languages, ✓ = in use", len(rows)))
	display.PrintLanguages(rows)
	display.Println()

	if problem != "" {
		display.PrintWarning(problem)
	} else {
		display.PrintHint(fmt.Sprintf("In use: %s, from %s", inUse, source))
	}
	display.PrintHint("Change it with " + config.LanguageSetting + " in your config, e.g. " + config.LanguageSetting + "=en-US")

	unsupported := slices.DeleteFunc(slices.Clone(ids), config.IsLanguage)
	if len(unsupported) > 0 {
		slices.Sort(unsupported)
		display.PrintHint("New on TMDb, needs an update of tmdb: " + strings.Join(unsupported, ", "))
	}
	return nil
}

// languageInUse returns the language of the current settings and the setting it comes from, or
// the problem if that setting is wrong. The other commands stop with an error in this case.
func languageInUse(cfg config.Config) (language, source, problem string) {
	if strings.TrimSpace(cfg.Language) != "" {
		if !config.IsLanguage(cfg.Language) {
			return "", "", fmt.Sprintf("Your %s %q is not a valid language", config.LanguageSetting, cfg.Language)
		}
		source = config.LanguageSetting
	} else {
		if err := config.CheckRegion(cfg.Region); err != nil {
			return "", "", err.Error()
		}
		source = "REGION=" + normalizeRegion(cfg.Region)
	}
	return cfg.LanguageFor(cfg.Region), source, ""
}

// languageRows adds the names to the identifiers and sorts them by English name.
func languageRows(ids []string, names []models.Language, inUse string) []display.LanguageRow {
	byCode := make(map[string]models.Language, len(names))
	for _, l := range names {
		byCode[l.Code] = l
	}

	rows := make([]display.LanguageRow, len(ids))
	for i, id := range ids {
		code, _, _ := strings.Cut(id, "-")
		native := byCode[code].NativeName
		if strings.Trim(native, "? ") == "" {
			native = "" // TMDb has "??????" for Kyrgyz
		}
		rows[i] = display.LanguageRow{
			ID:         id,
			Name:       cmp.Or(byCode[code].EnglishName, code),
			NativeName: native,
			Marked:     id == inUse,
		}
	}
	slices.SortFunc(rows, func(a, b display.LanguageRow) int {
		return cmp.Or(cmp.Compare(a.Name, b.Name), cmp.Compare(a.ID, b.ID))
	})
	return rows
}
