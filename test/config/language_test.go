package config_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/sebastianneubert/tmdb/internal/config"
)

func TestLanguageForRegion(t *testing.T) {
	tests := []struct{ region, want string }{
		{"DE", "de-DE"},
		{"AT", "de-DE"},
		{"CH", "de-DE"},
		{"US", "en-US"},
		{"GB", "en-US"},
		{"JP", "ja-JP"},
		{"BR", "pt-BR"},
		{"de", "de-DE"},   // case-insensitive
		{" at ", "de-DE"}, // trimmed
		{"BE", "nl-NL"},   // "be" is Belarusian
		{"SI", "sl-SI"},   // "si" is Sinhala
		{"SV", "es-MX"},   // "sv" is Swedish
		{"IN", "en-US"},   // not in the table
		{"XX", "en-US"},
		{"", "en-US"},
	}
	for _, tt := range tests {
		t.Run(tt.region, func(t *testing.T) {
			if got := config.LanguageForRegion(tt.region); got != tt.want {
				t.Errorf("LanguageForRegion(%q) = %q, want %q", tt.region, got, tt.want)
			}
		})
	}
}

func TestCheckRegion(t *testing.T) {
	for _, region := range []string{"DE", "de", " at ", "GB", "XK"} {
		if err := config.CheckRegion(region); err != nil {
			t.Errorf("CheckRegion(%q) = %v, want no error", region, err)
		}
	}
	for _, region := range []string{"", "D", "Germany", "de-DE", "D1", "DE,AT", "ÄÖ", "XX", "UK"} {
		if err := config.CheckRegion(region); err == nil {
			t.Errorf("CheckRegion(%q) should be an error", region)
		}
	}
}

func TestCheckRegionSuggestsGBForUK(t *testing.T) {
	for _, region := range []string{"UK", "uk"} {
		if err := config.CheckRegion(region); err == nil || !strings.Contains(err.Error(), "use GB") {
			t.Errorf("CheckRegion(%q) = %v, want a hint to use GB", region, err)
		}
	}
}

func TestCheckLanguage(t *testing.T) {
	for _, language := range []string{"", " ", "de-DE", "de-AT", "de-de", " DE-de ", "nb-NO", "zh-HK"} {
		if err := config.CheckLanguage("TMDB_LANGUAGE", language); err != nil {
			t.Errorf("CheckLanguage(%q) = %v, want no error", language, err)
		}
	}
	// xx-XX has the right format, but is not a language of TMDb
	for _, language := range []string{"german", "de", "de_DE", "de-", "-DE", "xx-XX", "de-DE-DE", "en_US:en"} {
		err := config.CheckLanguage("TMDB_LANGUAGE", language)
		if err == nil || !strings.Contains(err.Error(), "invalid TMDB_LANGUAGE \""+language+"\"") || !strings.Contains(err.Error(), "`tmdb languages`") {
			t.Errorf("CheckLanguage(%q) = %v", language, err)
		}
	}
}

// Whatever tmdb chooses itself has to be a language that TMDb knows.
func TestBuiltInLanguagesAreValid(t *testing.T) {
	for a := 'A'; a <= 'Z'; a++ {
		for b := 'A'; b <= 'Z'; b++ {
			region := string([]rune{a, b})
			if language := config.LanguageForRegion(region); !config.IsLanguage(language) {
				t.Errorf("region %s has the unknown language %q", region, language)
			}
			for _, language := range config.DescriptionFallbacks(strings.ToLower(region) + "-XX") {
				if !config.IsLanguage(language) {
					t.Errorf("language %s falls back to the unknown language %q", region, language)
				}
			}
		}
	}
}

func TestLanguageFor(t *testing.T) {
	for _, tt := range []struct{ setting, region, want string }{
		{"", "AT", "de-DE"},
		{" ", "AT", "de-DE"},
		{"en-US", "AT", "en-US"},
		{"de-at", "US", "de-AT"}, // written the way TMDb expects it
	} {
		if got := (config.Config{Language: tt.setting}).LanguageFor(tt.region); got != tt.want {
			t.Errorf("setting %q, region %q: %q, want %q", tt.setting, tt.region, got, tt.want)
		}
	}
}

func TestDescriptionFallbacks(t *testing.T) {
	for language, want := range map[string][]string{
		"de-AT": {"de-DE", "en-US"},
		"es-CL": {"es-ES", "en-US"},
		"nb-NO": {"no-NO", "en-US"},
		"ja-JP": {"en-US"},
	} {
		if got := config.DescriptionFallbacks(language); !reflect.DeepEqual(got, want) {
			t.Errorf("DescriptionFallbacks(%q) = %v, want %v", language, got, want)
		}
	}
}

func TestLanguageSettingIsRead(t *testing.T) {
	workDir, _ := isolate(t)
	writeFile(t, workDir, "# tmdb version 0.7.0\nREGION=AT\nTMDB_LANGUAGE=fr-FR\n")
	config.InitWith(config.InitOptions{Quiet: true})
	if got := config.Get().LanguageFor("AT"); got != "fr-FR" {
		t.Errorf("from the file: %q, want fr-FR", got)
	}

	t.Setenv("TMDB_LANGUAGE", "it-IT")
	config.InitWith(config.InitOptions{Quiet: true})
	if got := config.Get().LanguageFor("AT"); got != "it-IT" {
		t.Errorf("from the environment: %q, want it-IT", got)
	}
}

// LANGUAGE belongs to GNU gettext, many Linux systems set it.
func TestLanguageVariableOfGettextIsIgnored(t *testing.T) {
	isolate(t)
	t.Setenv("LANGUAGE", "en_US:en")
	config.InitWith(config.InitOptions{Quiet: true})
	if c := config.Get(); c.Language != "" || c.LanguageFor(c.Region) != "de-DE" {
		t.Errorf("LANGUAGE was used: %+v", c)
	}
}
