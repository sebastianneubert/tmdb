package models

// Language is an entry of TMDb's list of languages (/configuration/languages).
type Language struct {
	Code        string `json:"iso_639_1"` // e.g. "de"
	EnglishName string `json:"english_name"`
	NativeName  string `json:"name"` // empty for some languages
}

// Locale is a language and a region, e.g. German in Austria. Requests only use the language:
// TMDb has few texts for combinations like de-AT, and returns nothing instead of the German
// ones. The texts of the combination are part of the translations and come first.
type Locale struct {
	Language string // "de"
	Region   string // "AT"
}

// String returns the locale the way TMDb writes it, e.g. "de-AT".
func (l Locale) String() string { return l.Language + "-" + l.Region }
