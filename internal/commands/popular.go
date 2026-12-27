package commands

import (
	"github.com/sebastianneubert/tmdb/internal/models"
	"github.com/spf13/cobra"
)

var popularFlags = MovieCommandFlags{}

var popularCmd = &cobra.Command{
	Use:   "popular",
	Short: "Find popular movies available on your streaming providers.",
	Long:  "Lists the movies on your streaming providers that are most popular on TMDb.",
	RunE:  runPopular,
}

func init() {
	popularFlags.Register(popularCmd, true)
	popularFlags.RegisterAge(popularCmd)
}

func runPopular(cmd *cobra.Command, args []string) error {
	return runMovieList(cmd, &popularFlags, movieList{icon: "🔥", title: "Popular Movies", sortBy: models.SortByPopularity})
}
