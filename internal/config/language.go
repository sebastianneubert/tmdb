package config

import "strings"

// regionLanguages maps a watch region to the TMDb language (ISO 639-1 plus ISO 3166-1) in
// which titles and descriptions are requested for that region.
//
// Regional variants like de-AT or en-GB are not used on purpose: TMDb has few translations
// for them and does not fall back to the main language, so many movies would come back with
// an empty description (62% of 104 well-known movies for de-AT). The texts that do exist hardly
// differ, and en-GB, en-CA and en-AU equal en-US. Regions that share a language use the main
// variant instead. es-MX is the exception: it is complete and has its own titles.
var regionLanguages = map[string]string{
	"DE": "de-DE", "AT": "de-DE", "CH": "de-DE",
	"US": "en-US", "GB": "en-US", "CA": "en-US", "AU": "en-US", "NZ": "en-US", "IE": "en-US",
	"FR": "fr-FR", "ES": "es-ES", "MX": "es-MX", "AR": "es-AR", "IT": "it-IT",
	"PT": "pt-PT", "BR": "pt-BR", "NL": "nl-NL",
	"SE": "sv-SE", "DK": "da-DK", "NO": "no-NO", "FI": "fi-FI",
	"PL": "pl-PL", "CZ": "cs-CZ", "GR": "el-GR", "UA": "uk-UA",
	"JP": "ja-JP", "KR": "ko-KR", "CN": "zh-CN", "TW": "zh-TW",
}

// LanguageForRegion returns the TMDb language for a watch region, e.g. "AT" -> "de-DE".
// A region that is not in the table falls back to its lower-case code ("xx" -> "xx"), which
// is a valid language only if region and language code happen to be the same.
func LanguageForRegion(region string) string {
	region = strings.ToUpper(strings.TrimSpace(region))
	if lang, ok := regionLanguages[region]; ok {
		return lang
	}
	return strings.ToLower(region)
}
