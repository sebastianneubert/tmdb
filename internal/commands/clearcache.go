package commands

import (
	"errors"
	"fmt"

	"github.com/sebastianneubert/tmdb/internal/api"
	"github.com/sebastianneubert/tmdb/internal/config"
	"github.com/sebastianneubert/tmdb/internal/display"
	"github.com/spf13/cobra"
)

var clearCacheCmd = &cobra.Command{
	Use:   "clear-cache",
	Short: "Delete the saved responses of TMDb.",
	Long: `Delete the responses that tmdb has saved to answer repeated commands faster. Other files in the
folder stay. tmdb deletes expired responses itself, so this is only needed to free the space or to
remove what you have searched for.

It shows the folder and the size, and asks before it deletes. With --yes, or if nobody can answer
because the input is not a terminal (pipe, cron), it deletes without a question.

To get current data for a single command use --no-cache.`,
	Args: cobra.NoArgs,
	RunE: runClearCache,
}

func init() {
	addYesFlag(clearCacheCmd, "Delete without asking")
}

func runClearCache(cmd *cobra.Command, args []string) error {
	dir := config.CacheDir()
	if dir == "" {
		return errors.New("there is no home folder for the cache")
	}
	count, size, err := api.CacheSize(dir)
	if err != nil {
		return err
	}
	if count == 0 {
		display.Println("The cache is empty: " + shortPath(dir))
		return nil
	}

	out, ask, err := changeOutput(cmd)
	if err != nil {
		return err
	}
	noun := "files"
	if count == 1 {
		noun = "file"
	}
	fmt.Fprintf(out, "Cache: %s\n%d %s, %s\n", shortPath(dir), count, noun, fileSize(size))
	if ask {
		if remove, err := confirmChange(cmd, out, "Delete?"); err != nil || !remove {
			return err
		}
	}

	if err := api.ClearCache(dir); err != nil {
		return fmt.Errorf("cannot delete all files: %w", err)
	}
	display.PrintSuccess("Deleted")
	return nil
}

func fileSize(bytes int64) string {
	const kb, mb = 1 << 10, 1 << 20
	if bytes < mb {
		return fmt.Sprintf("%d KB", (bytes+kb-1)/kb)
	}
	return fmt.Sprintf("%.1f MB", float64(bytes)/mb)
}
