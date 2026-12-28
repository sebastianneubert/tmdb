package models

import (
	"cmp"
	"slices"
)

// MovieBundle is the response of /movie/{id} with everything tmdb needs to filter and show a
// movie appended to it, so that one request per movie is enough.
type MovieBundle struct {
	ID               int                   `json:"id"`
	Title            string                `json:"title"` // in the requested language
	OriginalTitle    string                `json:"original_title"`
	OriginalLanguage string                `json:"original_language"`
	WatchProviders   WatchProviderResponse `json:"watch/providers"`
	ExternalIDs      ExternalIDs           `json:"external_ids"`
	ReleaseDates     ReleaseDatesResponse  `json:"release_dates"`
	Translations     TranslationsResponse  `json:"translations"`
}

// ShowBundle is MovieBundle for a TV show: the response of /tv/{id} with everything appended.
type ShowBundle struct {
	ID               int                       `json:"id"`
	Name             string                    `json:"name"` // in the requested language
	OriginalName     string                    `json:"original_name"`
	OriginalLanguage string                    `json:"original_language"`
	WatchProviders   ShowWatchProviderResponse `json:"watch/providers"`
	ExternalIDs      ShowExternalIDs           `json:"external_ids"`
	Translations     TranslationsResponse      `json:"translations"`
}

// TranslationsResponse is the response of /movie/{id}/translations and /tv/{id}/translations.
type TranslationsResponse struct {
	Translations []Translation `json:"translations"`
}

// Translation holds the texts of a movie or show in one language and country.
type Translation struct {
	ISO31661 string          `json:"iso_3166_1"`
	ISO6391  string          `json:"iso_639_1"`
	Data     TranslationData `json:"data"`
}

// TranslationData has a Title for movies and a Name for shows.
type TranslationData struct {
	Title    string `json:"title"`
	Name     string `json:"name"`
	Overview string `json:"overview"`
}

// in returns the texts for a locale (de-AT), or empty ones if there is no such translation.
func (r TranslationsResponse) in(locale string) TranslationData {
	for _, t := range r.Translations {
		if t.ISO6391+"-"+t.ISO31661 == locale {
			return t.Data
		}
	}
	return TranslationData{}
}

const englishLocale = "en-US"

// Overview returns the description for the locale: the one of the region if there is one, then
// the requested one, i.e. what TMDb returned for the language, then the English one.
func (r TranslationsResponse) Overview(locale Locale, requested string) string {
	return cmp.Or(r.in(locale.String()).Overview, requested, r.in(englishLocale).Overview)
}

// title is Overview for titles. TMDb returns the original title if it has none in the requested
// language, and mostly leaves the title of a translation empty if it is the same as the original.
func (r TranslationsResponse) title(locale Locale, requested, original, originalLanguage string) string {
	texts := r.in(locale.String())
	if title := cmp.Or(texts.Title, texts.Name); title != "" {
		return title
	}
	isTranslated := slices.ContainsFunc(r.Translations, func(t Translation) bool {
		return t.ISO6391 == locale.Language && cmp.Or(t.Data.Title, t.Data.Name) == requested
	})
	if requested != original || originalLanguage == locale.Language || isTranslated {
		return requested
	}
	english := r.in(englishLocale)
	return cmp.Or(english.Title, english.Name, original)
}

// LocalTitle returns the title for the locale, or the English one if there is none. The movie
// must have been requested in the language of the locale.
func (b *MovieBundle) LocalTitle(locale Locale) string {
	return b.Translations.title(locale, b.Title, b.OriginalTitle, b.OriginalLanguage)
}

// LocalTitle is MovieBundle.LocalTitle for shows.
func (b *ShowBundle) LocalTitle(locale Locale) string {
	return b.Translations.title(locale, b.Name, b.OriginalName, b.OriginalLanguage)
}
