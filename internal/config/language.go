package config

import (
	"fmt"
	"regexp"
	"strings"
)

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

var regionCode = regexp.MustCompile(`^[A-Za-z]{2}$`)

// CheckRegion returns an error if the region does not have the form of a country code (DE).
// It does not check whether TMDb knows the region.
func CheckRegion(region string) error {
	if !regionCode.MatchString(strings.TrimSpace(region)) {
		return fmt.Errorf("invalid region %q, use a country code like DE", region)
	}
	return nil
}
