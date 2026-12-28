package models_test

import (
	"testing"

	"github.com/sebastianneubert/tmdb/internal/models"
)

func TestBundleEnglishTitle(t *testing.T) {
	translation := func(language, country, title string) models.Translation {
		return models.Translation{ISO6391: language, ISO31661: country, Data: models.TranslationData{Title: title}}
	}
	tests := map[string]struct {
		translations []models.Translation
		want         string
	}{
		"US translation":              {[]models.Translation{translation("de", "DE", "Titel"), translation("en", "US", "Title")}, "Title"},
		"empty means original title":  {[]models.Translation{translation("en", "US", "")}, "Original"},
		"no English translation":      {[]models.Translation{translation("de", "DE", "Titel")}, "Original"},
		"other language in the US":    {[]models.Translation{translation("es", "US", "Título")}, "Original"},
		"no translations in response": {nil, "Original"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			b := models.MovieBundle{OriginalTitle: "Original", Translations: models.TranslationsResponse{Translations: tt.translations}}
			if got := b.EnglishTitle(); got != tt.want {
				t.Errorf("EnglishTitle() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestShowBundleEnglishTitle(t *testing.T) {
	b := models.ShowBundle{OriginalName: "Original"}
	if got := b.EnglishTitle(); got != "Original" {
		t.Errorf("without translation: %q, want the original name", got)
	}
	b.Translations.Translations = []models.Translation{{ISO6391: "en", ISO31661: "US", Data: models.TranslationData{Name: "Series"}}}
	if got := b.EnglishTitle(); got != "Series" {
		t.Errorf("EnglishTitle() = %q, want Series", got)
	}
}

func TestOverviewUsesTheFirstLanguageThatHasOne(t *testing.T) {
	r := models.TranslationsResponse{Translations: []models.Translation{
		{ISO6391: "en", ISO31661: "US", Data: models.TranslationData{Overview: "English"}},
		{ISO6391: "de", ISO31661: "AT"}, // exists, but has no description
		{ISO6391: "de", ISO31661: "DE", Data: models.TranslationData{Overview: "Deutsch"}},
	}}
	for want, languages := range map[string][]string{
		"Deutsch": {"de-AT", "de-DE", "en-US"},
		"English": {"fr-FR", "en-US"},
		"":        {"fr-FR"},
	} {
		if got := r.Overview(languages...); got != want {
			t.Errorf("Overview(%v) = %q, want %q", languages, got, want)
		}
	}
}
