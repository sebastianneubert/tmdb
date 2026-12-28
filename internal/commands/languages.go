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
or for --language. The language in use is marked with a check mark.

Without TMDB_LANGUAGE the language of your REGION is used.`,
	Args: cobra.NoArgs,
	RunE: runLanguages,
}

func runLanguages(cmd *cobra.Command, args []string) error {
	cfg := commandConfig(cmd)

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

	// de-AT and de-DE are both German: the region comes from REGION
	var codes []string
	for _, id := range ids {
		code, _, _ := strings.Cut(id, "-")
		codes = append(codes, code)
	}
	slices.Sort(codes)
	codes = slices.Compact(codes)

	inUse, source, problem := languageInUse(cfg)
	rows := languageRows(codes, names, inUse)
	display.PrintListHeader("🌐", "Languages", fmt.Sprintf("%d languages, ✓ = in use", len(rows)))
	display.PrintCodeRows(rows)
	display.Println()

	if problem != "" {
		display.PrintWarning(problem)
	} else {
		display.PrintHint(fmt.Sprintf("In use: %s, %s", inUse, source))
	}
	display.PrintHint("Change it with " + config.LanguageSetting + " in your config or --language, e.g. " + config.LanguageSetting + "=en")

	if unsupported := slices.DeleteFunc(codes, config.IsLanguage); len(unsupported) > 0 {
		display.PrintHint("New on TMDb, needs an update of tmdb: " + strings.Join(unsupported, ", "))
	}
	return nil
}

// languageInUse returns the language of the current settings and where it comes from, or
// the problem if that setting is wrong. The other commands stop with an error in this case.
func languageInUse(cfg config.Config) (language, source, problem string) {
	if strings.TrimSpace(cfg.Language) != "" {
		if !config.IsLanguage(cfg.Language) {
			return "", "", fmt.Sprintf("Your %s %q is not a valid language", config.LanguageSetting, cfg.Language)
		}
		source = "from " + config.LanguageSetting
		if languageFlag() != "" {
			source = "from --language"
		}
	} else {
		if err := config.CheckRegion(cfg.Region); err != nil {
			return "", "", err.Error()
		}
		source = "the language of the region " + cfg.Region
	}
	return cfg.Locale().Language, source, ""
}

// languageRows adds the names to the language codes and sorts them by English name.
func languageRows(codes []string, names []models.Language, inUse string) []display.CodeRow {
	byCode := make(map[string]models.Language, len(names))
	for _, l := range names {
		byCode[l.Code] = l
	}

	rows := make([]display.CodeRow, len(codes))
	for i, code := range codes {
		native := byCode[code].NativeName
		if strings.Trim(native, "? ") == "" {
			native = "" // TMDb has "??????" for Kyrgyz
		}
		rows[i] = display.CodeRow{
			Code:   code,
			Name:   cmp.Or(byCode[code].EnglishName, code),
			Detail: native,
			Marked: code == inUse,
		}
	}
	slices.SortFunc(rows, func(a, b display.CodeRow) int {
		return cmp.Or(cmp.Compare(a.Name, b.Name), cmp.Compare(a.Code, b.Code))
	})
	return rows
}
