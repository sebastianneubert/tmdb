package display_test

import (
	"reflect"
	"testing"

	"github.com/sebastianneubert/tmdb/internal/display"
	"github.com/sebastianneubert/tmdb/internal/models"
)

var austria = models.Locale{Language: "de", Region: "AT"}

func TestNewMovieDisplay(t *testing.T) {
	movie := &models.Movie{
		ID: 129, Title: "List Title", OriginalTitle: "List Original", ReleaseDate: "2001-07-20",
		VoteAverage: 8.5, VoteCount: 25000, Overview: "A girl in a bathhouse.", Character: "Chihiro (voice)",
	}
	details := &models.MovieBundle{
		ID: 129, Title: "Chihiros Reise ins Zauberland", OriginalTitle: "千と千尋の神隠し",
		ExternalIDs: models.ExternalIDs{ImdbID: "tt0245429"},
		Translations: models.TranslationsResponse{Translations: []models.Translation{
			{ISO6391: "en", ISO31661: "US", Data: models.TranslationData{Title: "Spirited Away"}},
		}},
	}

	got := display.NewMovieDisplay(3, movie, details, austria, []string{"Netflix", "WOW"}, []string{"Animation"})
	want := display.MovieDisplay{
		Number: 3, Title: "Chihiros Reise ins Zauberland", OriginalTitle: "千と千尋の神隠し", Year: "(2001)",
		Rating: 8.5, Votes: 25000, Providers: []string{"Netflix", "WOW"}, TmdbID: 129, ImdbID: "tt0245429",
		Overview: "A girl in a bathhouse.", Character: "Chihiro (voice)", Genres: []string{"Animation"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %+v\nwant %+v", got, want)
	}
}

func TestNewMovieDisplayFallsBackToTheListEntry(t *testing.T) {
	movie := &models.Movie{ID: 1, Title: "List Title", OriginalTitle: "List Original"}
	got := display.NewMovieDisplay(1, movie, &models.MovieBundle{}, austria, nil, nil)
	if got.Title != "List Title" || got.OriginalTitle != "List Original" {
		t.Errorf("titles = %q / %q", got.Title, got.OriginalTitle)
	}
}
