package display

import (
	"cmp"

	"github.com/sebastianneubert/tmdb/internal/models"
)

// NewMovieDisplay assembles the output of a movie from its entry in a list and its details. Both
// must have been requested in the language of the locale. Titles that are missing in the details
// are taken from the list entry.
func NewMovieDisplay(number int, movie *models.Movie, details *models.MovieBundle, locale models.Locale, providers []string, genres []string) MovieDisplay {
	return MovieDisplay{
		Number:        number,
		Title:         cmp.Or(details.LocalTitle(locale), movie.GetTitle()),
		OriginalTitle: cmp.Or(details.OriginalTitle, movie.OriginalTitle),
		Year:          movie.GetYear(),
		Rating:        movie.VoteAverage,
		Votes:         movie.VoteCount,
		Providers:     providers,
		TmdbID:        movie.ID,
		ImdbID:        details.ExternalIDs.ImdbID,
		Overview:      details.Translations.Overview(locale, movie.Overview),
		Character:     movie.Character,
		Genres:        genres,
	}
}
