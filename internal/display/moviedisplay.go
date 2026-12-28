package display

import (
	"cmp"

	"github.com/sebastianneubert/tmdb/internal/config"
	"github.com/sebastianneubert/tmdb/internal/models"
)

// NewMovieDisplay assembles the output of a movie from its entry in a list and its details.
// Titles that are missing in the details are taken from the list entry. If TMDb has no description
// in the requested language, config.DescriptionFallbacks decides which one is shown.
func NewMovieDisplay(number int, movie *models.Movie, details *models.MovieBundle, language string, providers []string, genres []string) MovieDisplay {
	title := details.Title
	if title == "" {
		title = movie.GetTitle()
	}

	englishTitle := details.EnglishTitle()
	if englishTitle == "" {
		englishTitle = movie.OriginalTitle
	}

	return MovieDisplay{
		Number:       number,
		Title:        title,
		EnglishTitle: englishTitle,
		Year:         movie.GetYear(),
		Rating:       movie.VoteAverage,
		Votes:        movie.VoteCount,
		Providers:    providers,
		TmdbID:       movie.ID,
		ImdbID:       details.ExternalIDs.ImdbID,
		Overview:     cmp.Or(movie.Overview, details.Translations.Overview(config.DescriptionFallbacks(language)...)),
		Character:    movie.Character,
		Genres:       genres,
	}
}
