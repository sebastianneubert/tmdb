package models

// MovieBundle is the response of /movie/{id} with everything tmdb needs to filter and show a
// movie appended to it, so that one request per movie is enough.
type MovieBundle struct {
	ID             int                   `json:"id"`
	Title          string                `json:"title"` // in the requested language
	OriginalTitle  string                `json:"original_title"`
	WatchProviders WatchProviderResponse `json:"watch/providers"`
	ExternalIDs    ExternalIDs           `json:"external_ids"`
	ReleaseDates   ReleaseDatesResponse  `json:"release_dates"`
	Translations   TranslationsResponse  `json:"translations"`
}

// ShowBundle is MovieBundle for a TV show: the response of /tv/{id} with everything appended.
type ShowBundle struct {
	ID             int                       `json:"id"`
	Name           string                    `json:"name"` // in the requested language
	OriginalName   string                    `json:"original_name"`
	WatchProviders ShowWatchProviderResponse `json:"watch/providers"`
	ExternalIDs    ShowExternalIDs           `json:"external_ids"`
	Translations   TranslationsResponse      `json:"translations"`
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

// Overview returns the description in the first of the languages (de-DE) that has one, or an
// empty one if none has.
func (r TranslationsResponse) Overview(languages ...string) string {
	for _, language := range languages {
		if overview := r.in(language).Overview; overview != "" {
			return overview
		}
	}
	return ""
}

// in returns the texts in a language (de-DE), or empty ones if there is no such translation.
func (r TranslationsResponse) in(language string) TranslationData {
	for _, t := range r.Translations {
		if t.ISO6391+"-"+t.ISO31661 == language {
			return t.Data
		}
	}
	return TranslationData{}
}

func (r TranslationsResponse) english() TranslationData { return r.in("en-US") }

// EnglishTitle returns the title TMDb shows for en-US. TMDb leaves the title of a translation
// empty if it is the same as the original title.
func (b *MovieBundle) EnglishTitle() string {
	if title := b.Translations.english().Title; title != "" {
		return title
	}
	return b.OriginalTitle
}

// EnglishTitle is MovieBundle.EnglishTitle for shows.
func (b *ShowBundle) EnglishTitle() string {
	if name := b.Translations.english().Name; name != "" {
		return name
	}
	return b.OriginalName
}
