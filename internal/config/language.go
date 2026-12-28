package config

import (
	"fmt"
	"slices"
	"strings"
)

// LanguageSetting is the name of the optional language setting. It is not just LANGUAGE,
// because GNU gettext uses that environment variable for values like "en_US:en".
const LanguageSetting = "TMDB_LANGUAGE"

// regionLanguages maps a watch region to the TMDb language (ISO 639-1 plus ISO 3166-1) in
// which titles and descriptions are requested for that region. Other regions get
// fallbackLanguage, also those whose language has hardly any texts on TMDb (sq-AL, ms-MY,
// hi-IN, ... have no description for at least 75% of 104 well-known movies).
//
// Regional variants like de-AT or en-GB are not used on purpose: TMDb has few translations
// for them and does not fall back to the main language, so many movies would come back with
// an empty description (62% of 104 well-known movies for de-AT). The texts that do exist hardly
// differ, and en-GB, en-CA and en-AU equal en-US. Regions that share a language use the main
// variant instead. es-MX is the exception: it is complete and has its own titles.
var regionLanguages = map[string]string{
	// German, French, Italian, Dutch. Belgium and Luxembourg have several languages.
	"DE": "de-DE", "AT": "de-DE", "CH": "de-DE", "LI": "de-DE",
	"FR": "fr-FR", "LU": "fr-FR", "MC": "fr-FR", "GF": "fr-FR", "GP": "fr-FR", "PF": "fr-FR",
	"BF": "fr-FR", "CD": "fr-FR", "CI": "fr-FR", "ML": "fr-FR", "MU": "fr-FR", "NE": "fr-FR", "SN": "fr-FR",
	"IT": "it-IT", "SM": "it-IT", "VA": "it-IT",
	"NL": "nl-NL", "BE": "nl-NL",

	// Spanish and Portuguese
	"ES": "es-ES", "GQ": "es-ES", "AR": "es-AR",
	"MX": "es-MX", "BO": "es-MX", "CL": "es-MX", "CO": "es-MX", "CR": "es-MX", "CU": "es-MX",
	"DO": "es-MX", "EC": "es-MX", "GT": "es-MX", "HN": "es-MX", "NI": "es-MX", "PA": "es-MX",
	"PE": "es-MX", "PY": "es-MX", "SV": "es-MX", "UY": "es-MX", "VE": "es-MX",
	"PT": "pt-PT", "AO": "pt-PT", "CV": "pt-PT", "MZ": "pt-PT", "BR": "pt-BR",
	"AD": "ca-ES",

	// Northern and Eastern Europe
	"SE": "sv-SE", "DK": "da-DK", "NO": "no-NO", "FI": "fi-FI",
	"EE": "et-EE", "LT": "lt-LT", "LV": "lv-LV",
	"PL": "pl-PL", "CZ": "cs-CZ", "SK": "sk-SK", "HU": "hu-HU", "SI": "sl-SI", "HR": "hr-HR",
	"RS": "sr-RS", "ME": "sr-RS", "BG": "bg-BG", "RO": "ro-RO", "MD": "ro-RO",
	"GR": "el-GR", "CY": "el-GR", "UA": "uk-UA", "RU": "ru-RU", "TR": "tr-TR",

	// Middle East and North Africa
	"IL": "he-IL",
	"SA": "ar-SA", "AE": "ar-SA", "BH": "ar-SA", "DZ": "ar-SA", "EG": "ar-SA", "IQ": "ar-SA",
	"JO": "ar-SA", "KW": "ar-SA", "LB": "ar-SA", "LY": "ar-SA", "MA": "ar-SA", "OM": "ar-SA",
	"PS": "ar-SA", "QA": "ar-SA", "TD": "ar-SA", "TN": "ar-SA", "YE": "ar-SA",

	// Asia
	"JP": "ja-JP", "KR": "ko-KR", "CN": "zh-CN", "TW": "zh-TW", "HK": "zh-HK",
	"TH": "th-TH", "ID": "id-ID",
}

// fallbackLanguage is used for every region that is not in regionLanguages. The region code
// itself is not a language: BE is Belgium, but "be" is Belarusian.
const fallbackLanguage = "en-US"

// LanguageForRegion returns the TMDb language for a watch region, e.g. "AT" -> "de-DE".
func LanguageForRegion(region string) string {
	if lang, ok := regionLanguages[strings.ToUpper(strings.TrimSpace(region))]; ok {
		return lang
	}
	return fallbackLanguage
}

// languages are the identifiers of /configuration/primary_translations. They are part of tmdb, so
// that a wrong language is reported without a request.
var languages = strings.Fields(`
	af-ZA ar-AE ar-BH ar-EG ar-IQ ar-JO ar-LY ar-MA ar-QA ar-SA ar-TD ar-YE be-BY bg-BG bn-BD bn-IN
	br-FR ca-AD ca-ES ch-GU cs-CZ cy-GB da-DK de-AT de-CH de-DE el-CY el-GR en-AG en-AU en-BB en-BZ
	en-CA en-CM en-GB en-GG en-GH en-GI en-GY en-IE en-JM en-KE en-LC en-MW en-NZ en-PG en-TC en-US
	en-ZM en-ZW eo-EO es-AR es-CL es-DO es-EC es-ES es-GQ es-GT es-HN es-MX es-NI es-PA es-PE es-PY
	es-SV es-UY et-EE eu-ES fa-IR fi-FI fr-BF fr-CA fr-CD fr-CI fr-FR fr-GF fr-GP fr-MC fr-ML fr-MU
	fr-PF ga-IE gd-GB gl-ES he-IL hi-IN hr-HR hu-HU hy-AM id-ID it-IT it-VA ja-JP ka-GE kk-KZ kn-IN
	ko-KR ku-TR ky-KG lt-LT lv-LV ml-IN mn-MN mr-IN ms-MY ms-SG nb-NO ne-NP nl-BE nl-NL no-NO oc-FR
	pa-IN pl-PL pt-AO pt-BR pt-MZ pt-PT ro-MD ro-RO ru-RU si-LK sk-SK sl-SI so-SO sq-AL sq-XK sr-ME
	sr-RS sv-SE sw-TZ ta-IN te-IN th-TH tl-PH tr-TR uk-UA ur-PK uz-UZ vi-VN zh-CN zh-HK zh-SG zh-TW
	zu-ZA
`)

// mainVariants maps the languages that have several variants to their main one.
// Norwegian has two language codes, most of its texts are stored for no-NO.
var mainVariants = map[string]string{
	"ar": "ar-SA", "bn": "bn-BD", "ca": "ca-ES", "de": "de-DE", "el": "el-GR", "en": "en-US",
	"es": "es-ES", "fr": "fr-FR", "it": "it-IT", "ms": "ms-MY", "nb": "no-NO", "nl": "nl-NL",
	"pt": "pt-PT", "ro": "ro-RO", "sq": "sq-AL", "sr": "sr-RS", "zh": "zh-CN",
}

// IsLanguage reports whether tmdb accepts the identifier, e.g. "de-DE".
func IsLanguage(language string) bool {
	return slices.Contains(languages, normalizeLanguage(language))
}

// CheckLanguage returns an error if the value of a setting or flag is not a language of TMDb.
// An empty value is valid, it means that the setting is not used.
func CheckLanguage(name, value string) error {
	if strings.TrimSpace(value) == "" || IsLanguage(value) {
		return nil
	}
	return fmt.Errorf("invalid %s %q, run `tmdb languages` to list all languages", name, value)
}

// normalizeLanguage returns the identifier the way TMDb writes it: "de-de" -> "de-DE".
func normalizeLanguage(language string) string {
	code, country, _ := strings.Cut(strings.TrimSpace(language), "-")
	if country == "" {
		return code
	}
	return strings.ToLower(code) + "-" + strings.ToUpper(country)
}

// LanguageFor returns the language of titles, descriptions and genre names for a watch region:
// the language setting, or the language of the region if there is none.
func (c Config) LanguageFor(region string) string {
	if language := normalizeLanguage(c.Language); language != "" {
		return language
	}
	return LanguageForRegion(region)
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
	return c.LanguageFor(c.Region)
}

// DescriptionFallbacks returns the languages for a description that TMDb does not have in the
// given language: first the main variant of the language (de-AT -> de-DE), then English.
func DescriptionFallbacks(language string) []string {
	code, _, _ := strings.Cut(language, "-")
	if main, ok := mainVariants[code]; ok {
		return []string{main, fallbackLanguage}
	}
	return []string{fallbackLanguage}
}
