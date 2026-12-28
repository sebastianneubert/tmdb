package commands

import (
	"strings"

	"github.com/sebastianneubert/tmdb/internal/config"
	"github.com/spf13/cobra"
)

// The flags that every command has. Commands read region and language with commandConfig.
var (
	globalRegion   string
	globalLanguage string
	globalNoCache  bool
)

func registerGlobalFlags(root *cobra.Command) {
	root.PersistentFlags().StringVarP(&globalRegion, "region", "r", "",
		"Country code for streaming providers, age ratings and language, see tmdb config regions (default: REGION of your config)")
	root.PersistentFlags().StringVarP(&globalLanguage, "language", "l", "",
		"Language of titles, descriptions and genre names, see tmdb config languages (default: TMDB_LANGUAGE or the language of the region)")
	root.PersistentFlags().BoolVar(&globalNoCache, "no-cache", false, "Ask TMDb again instead of using saved responses")
}

// commandsWithTexts show titles, descriptions or genre names, so they need a valid language.
// Together with providers they are also the commands that need a valid region.
var commandsWithTexts = map[string]bool{
	"top": true, "popular": true, "shows": true, "search": true, "actor": true, "genres": true,
}

// commandConfig returns the config with the values of --region and --language. For genres the
// region only selects the language, so there --region also replaces TMDB_LANGUAGE.
func commandConfig(cmd *cobra.Command) config.Config {
	cfg := config.Get()
	if cmd.Flags().Changed("region") {
		cfg.Region = globalRegion
		if cmd.Name() == "genres" {
			cfg.Language = ""
		}
	}
	if language := languageFlag(); language != "" {
		cfg.Language = language
	}
	if config.CheckRegion(cfg.Region) == nil { // a warning shows a wrong one as it was entered
		cfg.Region = normalizeRegion(cfg.Region)
	}
	return cfg
}

// languageFlag returns the value of --language, "" = not used.
func languageFlag() string { return strings.TrimSpace(globalLanguage) }

// checkGlobals reports a wrong region or language before the first request. TMDb would just
// answer in English or find nothing. A wrong flag is always an error, a wrong setting only for
// the commands that use it: `tmdb config languages` and `tmdb config regions` have to work with
// one, because the error messages refer to them.
func checkGlobals(cmd *cobra.Command) error {
	language := languageFlag()
	regionChanged := cmd.Flags().Changed("region")
	isGenres := cmd.Name() == "genres"

	switch {
	case isGenres && language != "": // the region is not used
	case regionChanged:
		if err := config.CheckRegion(globalRegion); err != nil {
			return err
		}
	case commandsWithTexts[cmd.Name()] || cmd.Name() == "providers":
		if err := config.CheckRegion(config.Get().Region); err != nil {
			return err
		}
	}

	switch {
	case language != "":
		return config.CheckLanguage("--language", language)
	case isGenres && regionChanged: // the setting is not used
	case commandsWithTexts[cmd.Name()]:
		return config.CheckLanguage(config.LanguageSetting, config.Get().Language)
	}
	return nil
}
