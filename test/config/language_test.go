package config_test

import (
	"strings"
	"testing"

	"github.com/sebastianneubert/tmdb/internal/config"
)

func TestLanguageForRegion(t *testing.T) {
	tests := []struct{ region, want string }{
		{"DE", "de"},
		{"AT", "de"},
		{"CH", "de"},
		{"US", "en"},
		{"GB", "en"},
		{"JP", "ja"},
		{"BR", "pt"},
		{"de", "de"},   // case-insensitive
		{" at ", "de"}, // trimmed
		{"BE", "nl"},   // "be" is Belarusian
		{"SI", "sl"},   // "si" is Sinhala
		{"SV", "es"},   // "sv" is Swedish
		{"IN", "en"},   // not in the table
		{"XX", "en"},
		{"", "en"},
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

func TestCheckRegionRefersToTheList(t *testing.T) {
	if err := config.CheckRegion("Germany"); err == nil || !strings.Contains(err.Error(), "`tmdb config regions`") {
		t.Errorf("CheckRegion(Germany) = %v, want a hint to the list", err)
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
	for _, language := range []string{"", " ", "de", "DE", " en ", "nb"} {
		if err := config.CheckLanguage("TMDB_LANGUAGE", language); err != nil {
			t.Errorf("CheckLanguage(%q) = %v, want no error", language, err)
		}
	}
	for language, hint := range map[string]string{
		"german": "`tmdb config languages`", "xx": "`tmdb config languages`", "xx-XX": "`tmdb config languages`", "-DE": "`tmdb config languages`",
		// the region comes from REGION
		"de-DE": "use only the language: de", "de_AT": "use only the language: de", "en_US:en": "use only the language: en",
	} {
		err := config.CheckLanguage("TMDB_LANGUAGE", language)
		if err == nil || !strings.Contains(err.Error(), "invalid TMDB_LANGUAGE \""+language+"\"") || !strings.Contains(err.Error(), hint) {
			t.Errorf("CheckLanguage(%q) = %v, want the hint %q", language, err, hint)
		}
	}
}

// Whatever tmdb chooses itself has to be a language that TMDb knows.
func TestLanguagesOfAllRegionsAreValid(t *testing.T) {
	for a := 'A'; a <= 'Z'; a++ {
		for b := 'A'; b <= 'Z'; b++ {
			region := string([]rune{a, b})
			if language := config.LanguageForRegion(region); !config.IsLanguage(language) {
				t.Errorf("region %s has the unknown language %q", region, language)
			}
		}
	}
}

func TestLocaleFor(t *testing.T) {
	for _, tt := range []struct{ setting, region, want string }{
		{"", "AT", "de-AT"},
		{" ", "at", "de-AT"},
		{"en", "AT", "en-AT"},
		{"DE", "US", "de-US"},
	} {
		if got := (config.Config{Language: tt.setting}).LocaleFor(tt.region).String(); got != tt.want {
			t.Errorf("setting %q, region %q: %q, want %q", tt.setting, tt.region, got, tt.want)
		}
	}
}

func TestLanguageSettingIsRead(t *testing.T) {
	workDir, _ := isolate(t)
	writeFile(t, workDir, "# tmdb version 0.7.0\nREGION=AT\nTMDB_LANGUAGE=fr\n")
	config.InitWith(config.InitOptions{Quiet: true})
	if got := config.Get().LocaleFor("AT").Language; got != "fr" {
		t.Errorf("from the file: %q, want fr", got)
	}

	t.Setenv("TMDB_LANGUAGE", "it")
	config.InitWith(config.InitOptions{Quiet: true})
	if got := config.Get().LocaleFor("AT").Language; got != "it" {
		t.Errorf("from the environment: %q, want it", got)
	}
}

// LANGUAGE belongs to GNU gettext, many Linux systems set it.
func TestLanguageVariableOfGettextIsIgnored(t *testing.T) {
	isolate(t)
	t.Setenv("LANGUAGE", "en_US:en")
	config.InitWith(config.InitOptions{Quiet: true})
	if c := config.Get(); c.Language != "" || c.LocaleFor(c.Region).Language != "de" {
		t.Errorf("LANGUAGE was used: %+v", c)
	}
}
