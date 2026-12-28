package models

// Language is an entry of TMDb's list of languages (/configuration/languages).
type Language struct {
	Code        string `json:"iso_639_1"` // without country, e.g. "de"
	EnglishName string `json:"english_name"`
	NativeName  string `json:"name"` // empty for some languages
}
