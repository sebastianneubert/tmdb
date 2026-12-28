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
		return checkGlobals(cmd)
	},
}

func init() {
	cobra.OnInitialize(initConfig)
	registerGlobalFlags(rootCmd)
	cobra.AddTemplateFunc("flagUsages", display.FlagUsages)
	rootCmd.SetUsageTemplate(strings.NewReplacer(
		".LocalFlags.FlagUsages", "flagUsages .LocalFlags",
		".InheritedFlags.FlagUsages", "flagUsages .InheritedFlags",
	).Replace(rootCmd.UsageTemplate()))
	rootCmd.AddCommand(topCmd)
	rootCmd.AddCommand(popularCmd)
	rootCmd.AddCommand(actorCmd)
	rootCmd.AddCommand(showsCmd)
	rootCmd.AddCommand(searchCmd)
	rootCmd.AddCommand(configCmd)
	addCompletionToConfig()
	rootCmd.AddCommand(movedToConfig(newGenresCmd()))
	rootCmd.AddCommand(movedToConfig(newProvidersCmd()))
	rootCmd.AddCommand(hidden(newInitCmd()))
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
	"clear-cache":      true,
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

	// get and set are the way to find and to correct a wrong value. They report problems with the
	// file themselves.
	forSettings := cmd == getCmd || cmd == setCmd
	config.InitWith(config.InitOptions{
		Quiet:        quiet || forSettings,
		AllowSetup:   !quiet && !forSettings,
		AllowInvalid: quiet || forSettings, // quiet: the command does not need the config
	})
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
	viper.BindPFlag("MIN_RATING", cmd.Flags().Lookup("min-rating"))
	viper.BindPFlag("MIN_VOTES", cmd.Flags().Lookup("min-votes"))
	viper.BindPFlag("API_TIMEOUT_SECONDS", cmd.Flags().Lookup("timeout"))
}
