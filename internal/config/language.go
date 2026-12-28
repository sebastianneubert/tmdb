package config

import (
	"fmt"
	"slices"
	"strings"

	"github.com/sebastianneubert/tmdb/internal/models"
)

// LanguageSetting is the name of the optional language setting. It is not just LANGUAGE,
// because GNU gettext uses that environment variable for values like "en_US:en".
const LanguageSetting = "TMDB_LANGUAGE"

// regionLanguages maps a region to its language (ISO 639-1). Other regions get
// fallbackLanguage, also those whose language has hardly any texts on TMDb (sq, ms, hi, ...
// have no description for at least 75% of 104 well-known movies).
var regionLanguages = map[string]string{
	// German, French, Italian, Dutch. Belgium and Luxembourg have several languages.
	"DE": "de", "AT": "de", "CH": "de", "LI": "de",
	"FR": "fr", "LU": "fr", "MC": "fr", "GF": "fr", "GP": "fr", "PF": "fr",
	"BF": "fr", "CD": "fr", "CI": "fr", "ML": "fr", "MU": "fr", "NE": "fr", "SN": "fr",
	"IT": "it", "SM": "it", "VA": "it",
	"NL": "nl", "BE": "nl",

	// Spanish and Portuguese
	"ES": "es", "GQ": "es", "AR": "es",
	"MX": "es", "BO": "es", "CL": "es", "CO": "es", "CR": "es", "CU": "es",
	"DO": "es", "EC": "es", "GT": "es", "HN": "es", "NI": "es", "PA": "es",
	"PE": "es", "PY": "es", "SV": "es", "UY": "es", "VE": "es",
	"PT": "pt", "AO": "pt", "CV": "pt", "MZ": "pt", "BR": "pt",
	"AD": "ca",

	// Northern and Eastern Europe
	"SE": "sv", "DK": "da", "NO": "no", "FI": "fi",
	"EE": "et", "LT": "lt", "LV": "lv",
	"PL": "pl", "CZ": "cs", "SK": "sk", "HU": "hu", "SI": "sl", "HR": "hr",
	"RS": "sr", "ME": "sr", "BG": "bg", "RO": "ro", "MD": "ro",
	"GR": "el", "CY": "el", "UA": "uk", "RU": "ru", "TR": "tr",

	// Middle East and North Africa
	"IL": "he",
	"SA": "ar", "AE": "ar", "BH": "ar", "DZ": "ar", "EG": "ar", "IQ": "ar",
	"JO": "ar", "KW": "ar", "LB": "ar", "LY": "ar", "MA": "ar", "OM": "ar",
	"PS": "ar", "QA": "ar", "TD": "ar", "TN": "ar", "YE": "ar",

	// Asia
	"JP": "ja", "KR": "ko", "CN": "zh", "TW": "zh", "HK": "zh",
	"TH": "th", "ID": "id",
}

// fallbackLanguage is used for every region that is not in regionLanguages. The region code
// itself is not a language: BE is Belgium, but "be" is Belarusian.
const fallbackLanguage = "en"

// LanguageForRegion returns the language of a region, e.g. "AT" -> "de".
func LanguageForRegion(region string) string {
	if lang, ok := regionLanguages[strings.ToUpper(strings.TrimSpace(region))]; ok {
		return lang
	}
	return fallbackLanguage
}

// languages are the languages of /configuration/primary_translations. They are part of tmdb, so
// that a wrong language is reported without a request.
var languages = strings.Fields(`
	af ar be bg bn br ca ch cs cy da de el en eo es et eu fa fi fr ga gd gl he hi hr hu hy id it ja
	ka kk kn ko ku ky lt lv ml mn mr ms nb ne nl no oc pa pl pt ro ru si sk sl so sq sr sv sw ta te
	th tl tr uk ur uz vi zh zu
`)

// IsLanguage reports whether tmdb accepts the language code, e.g. "de".
func IsLanguage(language string) bool {
	return slices.Contains(languages, normalizeLanguage(language))
}

// CheckLanguage returns an error if the value of a setting or flag is not a language of TMDb.
// An empty value is valid, it means that the setting is not used.
func CheckLanguage(name, value string) error {
	if strings.TrimSpace(value) == "" || IsLanguage(value) {
		return nil
	}
	if code, _, found := strings.Cut(strings.ReplaceAll(value, "_", "-"), "-"); found && IsLanguage(code) {
		return fmt.Errorf("invalid %s %q, use only the language: %s", name, value, normalizeLanguage(code))
	}
	return fmt.Errorf("invalid %s %q, run `tmdb config languages` to list all languages", name, value)
}

func normalizeLanguage(language string) string {
	return strings.ToLower(strings.TrimSpace(language))
}

// LocaleFor returns the locale of titles, descriptions and genre names for a watch region. The
// language is the language setting, or the language of the region if there is none.
func (c Config) LocaleFor(region string) models.Locale {
	language := normalizeLanguage(c.Language)
	if language == "" {
		language = LanguageForRegion(region)
	}
	return models.Locale{Language: language, Region: strings.ToUpper(strings.TrimSpace(region))}
}

// GenreLanguage returns the language for the list of genres. The arguments are the values of
// --language and --region, "" = not used. There --region only selects the language, so it comes
// before the language setting.
func (c Config) GenreLanguage(language, region string) string {
	if language = normalizeLanguage(language); language != "" {
		return language
	}
	if region != "" {
		return LanguageForRegion(region)
	}
	return c.LocaleFor(c.Region).Language
}
