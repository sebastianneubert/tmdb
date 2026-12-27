package config_test

import (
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
