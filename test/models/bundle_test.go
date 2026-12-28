package models_test

import (
	"testing"

	"github.com/sebastianneubert/tmdb/internal/models"
)

var austria = models.Locale{Language: "de", Region: "AT"}

// text is a translation of a movie (title) and a show (name).
func text(language, country, title, overview string) models.Translation {
	return models.Translation{ISO6391: language, ISO31661: country, Data: models.TranslationData{Title: title, Name: title, Overview: overview}}
}

func TestLocaleIsLanguageAndRegion(t *testing.T) {
	if got := austria.String(); got != "de-AT" {
		t.Errorf("String() = %q, want de-AT", got)
	}
}

func TestLocalTitle(t *testing.T) {
	english := text("en", "US", "English", "")
	for name, tt := range map[string]struct {
		requested    string // what TMDb returned for "de"
		language     string // of the original title
		translations []models.Translation
		want         string
	}{
		"title of the region":               {"Deutsch", "ko", []models.Translation{english, text("de", "DE", "Deutsch", ""), text("de", "AT", "Austria", "")}, "Austria"},
		"title of the language":             {"Deutsch", "ko", []models.Translation{english, text("de", "DE", "Deutsch", ""), text("de", "AT", "", "")}, "Deutsch"},
		"another language of the region":    {"Deutsch", "ko", []models.Translation{text("hr", "AT", "Naslov", "")}, "Deutsch"},
		"English if there is none":          {"Original", "ko", []models.Translation{english, text("de", "DE", "", "Text")}, "English"},
		"title is the same as the original": {"Original", "sv", []models.Translation{english, text("de", "DE", "Original", "")}, "Original"},
		"original in the same language":     {"Original", "de", []models.Translation{english}, "Original"},
		"original if English has none too":  {"Original", "en", []models.Translation{text("en", "US", "", "Text")}, "Original"},
		"no translations":                   {"Original", "ko", nil, "Original"},
	} {
		texts := models.TranslationsResponse{Translations: tt.translations}
		movie := models.MovieBundle{Title: tt.requested, OriginalTitle: "Original", OriginalLanguage: tt.language, Translations: texts}
		if got := movie.LocalTitle(austria); got != tt.want {
			t.Errorf("%s: movie %q, want %q", name, got, tt.want)
		}
		show := models.ShowBundle{Name: tt.requested, OriginalName: "Original", OriginalLanguage: tt.language, Translations: texts}
		if got := show.LocalTitle(austria); got != tt.want {
			t.Errorf("%s: show %q, want %q", name, got, tt.want)
		}
	}
}

func TestOverview(t *testing.T) {
	english, region := text("en", "US", "", "English"), text("de", "AT", "", "Austria")
	for _, tt := range []struct {
		requested    string
		translations []models.Translation
		want         string
	}{
		{"Deutsch", []models.Translation{english, region}, "Austria"},
		{"Deutsch", []models.Translation{english, text("de", "AT", "", "")}, "Deutsch"},
		{"", []models.Translation{english}, "English"},
		{"", nil, ""},
	} {
		r := models.TranslationsResponse{Translations: tt.translations}
		if got := r.Overview(austria, tt.requested); got != tt.want {
			t.Errorf("got %q, want %q", got, tt.want)
		}
	}
}
