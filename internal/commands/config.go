package commands

import (
	"strings"

	"github.com/spf13/cobra"
)

// configCmd groups the commands that list values for the config and the filters.
var configCmd = &cobra.Command{
	Use:   "config",
	Short: "List regions, languages, providers and genres, and set up shell completion.",
	Long: `Lists what TMDb knows, so that you can look up the values for your config and for the flags of
the other commands. The values of your config are marked with a check mark. It also generates the
scripts for shell completion.

Use tmdb init to create the config file.`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error { return cmd.Help() },
}

func init() {
	configCmd.AddCommand(regionsCmd)
	configCmd.AddCommand(languagesCmd)
	configCmd.AddCommand(newProvidersCmd())
	configCmd.AddCommand(newGenresCmd())
}

// addCompletionToConfig adds cobra's completion command to `tmdb config`, which has to be part of
// rootCmd already. `tmdb completion` still works, but is hidden. It has no deprecation message,
// because that would be shown in every new shell that loads the script.
func addCompletionToConfig() {
	rootCmd.CompletionOptions.HiddenDefaultCmd = true

	configCmd.InitDefaultCompletionCmd()
	completion, _, err := configCmd.Find([]string{"completion"})
	if err != nil {
		return
	}
	for _, shell := range completion.Commands() {
		// the instructions contain the default place of the command
		shell.Long = strings.ReplaceAll(shell.Long, "tmdb completion ", "tmdb config completion ")
	}
}

// movedToConfig keeps the old name of a command that is part of `tmdb config` now. It still works,
// but it is not listed in the help and tells the new name on stderr.
func movedToConfig(cmd *cobra.Command) *cobra.Command {
	cmd.Deprecated = "use `tmdb config " + cmd.Name() + "`"
	return cmd
}
