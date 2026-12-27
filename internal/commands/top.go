package commands

import (
	"fmt"
	"time"

	"github.com/sebastianneubert/tmdb/internal/models"
	"github.com/spf13/cobra"
)

var (
	topFlags = MovieCommandFlags{}
	topYear  int
)

var topCmd = &cobra.Command{
	Use:   "top",
	Short: "Find top-rated movies available on your streaming providers.",
	Long:  "Lists the movies on your streaming providers with the best TMDb rating.",
	RunE:  runTop,
}

func init() {
	topFlags.Register(topCmd, true)
	topFlags.RegisterAge(topCmd)
	topCmd.Flags().IntVarP(&topYear, "year", "y", 0, "Only movies released in this year (e.g. 2024)")
}

func runTop(cmd *cobra.Command, args []string) error {
	if topYear != 0 && (topYear < 1888 || topYear > time.Now().Year()+1) {
		return fmt.Errorf("invalid year %d", topYear)
	}

	title := "Top Rated Movies"
	if topYear > 0 {
		title = fmt.Sprintf("Top Rated Movies of %d", topYear)
	}
	return runMovieList(cmd, &topFlags, movieList{icon: "🏆", title: title, sortBy: models.SortByRating, year: topYear})
}
