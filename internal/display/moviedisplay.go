package display

import "github.com/sebastianneubert/tmdb/internal/models"

// NewMovieDisplay assembles the output of a movie from its entry in a list and its details.
// Titles that are missing in the details are taken from the list entry.
func NewMovieDisplay(number int, movie *models.Movie, details *models.MovieBundle, providers []string, genres []string) MovieDisplay {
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
		Overview:     movie.Overview,
		Character:    movie.Character,
		Genres:       genres,
	}
}
