package commands

import (
	"os"
	"strings"

	"github.com/sebastianneubert/tmdb/internal/config"
	"github.com/sebastianneubert/tmdb/internal/display"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var rootCmd = &cobra.Command{
	Use:   "tmdb",
	Short: "A CLI to find movies and TV shows on your streaming services.",
	Long: `tmdb is a command line interface to find movies and TV shows on your
subscribed streaming services with params and filters that match your criteria.`,
	Run: func(cmd *cobra.Command, args []string) {
		cmd.Help()
	},
	// Execute() prints errors, so that cobra does not print them a second time.
	SilenceErrors: true,
	// Runs after the arguments were validated: from here on an error is not a usage
	// problem, so the usage text is only shown for wrong arguments and flags.
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		cmd.SilenceUsage = true
		if err := checkRegion(cmd); err != nil {
			return err
		}
		return checkLanguage(cmd)
	},
}

// checkRegion reports a wrong region before the first request. TMDb would just answer in
// English or find nothing. Commands without --region do not use the region, and --language
// overrides it, also if it comes from --region.
func checkRegion(cmd *cobra.Command) error {
	flag := cmd.Flags().Lookup("region")
	if flag == nil || languageFlag(cmd) != "" {
		return nil
	}
	if flag.Changed {
		return config.CheckRegion(flag.Value.String())
	}
	return config.CheckRegion(config.Get().Region)
}

// checkLanguage reports a wrong language before the first request. TMDb would just answer in
// English. It only checks the setting for commands that use it: `tmdb config languages` has to work
// with a wrong one, because the error message refers to it. The order is the one of
// config.GenreLanguage: for genres --language and --region both replace the setting.
func checkLanguage(cmd *cobra.Command) error {
	if language := languageFlag(cmd); language != "" {
		return config.CheckLanguage("--language", language)
	}
	region := cmd.Flags().Lookup("region")
	if region == nil || cmd.Name() == "providers" || cmd.Name() == "genres" && region.Changed {
		return nil
	}
	return config.CheckLanguage(config.LanguageSetting, config.Get().Language)
}

// languageFlag returns the value of --language, "" if it is not set or the command has none.
func languageFlag(cmd *cobra.Command) string {
	if flag := cmd.Flags().Lookup("language"); flag != nil {
		return strings.TrimSpace(flag.Value.String())
	}
	return ""
}

func init() {
	cobra.OnInitialize(initConfig)
	rootCmd.AddCommand(topCmd)
	rootCmd.AddCommand(popularCmd)
	rootCmd.AddCommand(actorCmd)
	rootCmd.AddCommand(showsCmd)
	rootCmd.AddCommand(searchCmd)
	rootCmd.AddCommand(configCmd)
	addCompletionToConfig()
	rootCmd.AddCommand(movedToConfig(newGenresCmd()))
	rootCmd.AddCommand(movedToConfig(newProvidersCmd()))
	rootCmd.AddCommand(initCmd)
}

// commandsWithoutConfig never need a config file. For them the config is loaded silently and
// without questions: output or prompts would break shell completion and help.
var commandsWithoutConfig = map[string]bool{
	"help":             true,
	"completion":       true,
	"bash":             true,
	"zsh":              true,
	"fish":             true,
	"powershell":       true,
	"__complete":       true,
	"__completeNoDesc": true,
	"init":             true,
}

// initConfig loads the config before a command runs.
func initConfig() {
	args := os.Args[1:]

	quiet := false
	for _, arg := range args {
		if arg == "--" {
			break
		}
		if arg == "-h" || arg == "--help" || arg == "--version" {
			quiet = true
		}
	}

	cmd, _, err := rootCmd.Find(args)
	if err != nil || cmd == rootCmd || cmd == configCmd { // both only show the help
		quiet = true
	}
	for c := cmd; c != nil; c = c.Parent() {
		if commandsWithoutConfig[c.Name()] {
			quiet = true
		}
	}

	config.InitWith(config.InitOptions{Quiet: quiet, AllowSetup: !quiet})
}

func activeConfigHint() string {
	if path := config.ActiveFile(); path != "" {
		return "Active config: " + path
	}
	return "Active config: none (Environment variables and defaults)"
}

func Execute() {
	rootCmd.Version = config.AppVersion()
	rootCmd.Long += "\n" + activeConfigHint()

	bindCommandFlags(topCmd)
	bindCommandFlags(popularCmd)
	bindCommandFlags(actorCmd)
	bindCommandFlags(searchCmd)
	bindCommandFlags(showsCmd)

	if err := rootCmd.Execute(); err != nil {
		display.PrintError(err)
		os.Exit(1)
	}
}

func bindCommandFlags(cmd *cobra.Command) {
	viper.BindPFlag("PROVIDERS", cmd.Flags().Lookup("providers"))
	viper.BindPFlag("REGION", cmd.Flags().Lookup("region"))
	viper.BindPFlag("MIN_RATING", cmd.Flags().Lookup("min-rating"))
	viper.BindPFlag("MIN_VOTES", cmd.Flags().Lookup("min-votes"))
	viper.BindPFlag("API_TIMEOUT_SECONDS", cmd.Flags().Lookup("timeout"))
}
