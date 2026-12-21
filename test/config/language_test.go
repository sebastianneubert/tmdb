package config_test

import (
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
		{"XX", "xx"},      // unknown region: lower-case code, as before
		{"", ""},
	}
	for _, tt := range tests {
		t.Run(tt.region, func(t *testing.T) {
			if got := config.LanguageForRegion(tt.region); got != tt.want {
				t.Errorf("LanguageForRegion(%q) = %q, want %q", tt.region, got, tt.want)
			}
		})
	}
}
