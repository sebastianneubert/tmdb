package config

import (
	"errors"
	"fmt"
	"math"
	"net/url"
	"os"
	"strconv"
	"strings"

	"github.com/spf13/viper"
)

// APIKeySetting is the name of the setting with the API key, which is never shown completely.
const APIKeySetting = "api-key"

// BaseURLSetting is the key of the setting with the address of the TMDb API.
const BaseURLSetting = "API_BASE_URL"

// Setting is a value of the config that `tmdb config get` shows and `tmdb config set` changes.
type Setting struct {
	Name string // on the command line, the name of the flag if there is one: "min-rating"
	Key  string // in the config file and the environment: "MIN_RATING"
	// Parse checks a value and returns it the way it is saved, e.g. "be" -> "BE".
	Parse func(value string) (string, error)
}

// Settings returns all settings of Config in the order they are shown.
func Settings() []Setting {
	return []Setting{
		{"region", regionName, func(v string) (string, error) { return strings.ToUpper(v), CheckRegion(v) }},
		{"language", LanguageSetting, func(v string) (string, error) { return normalizeLanguage(v), CheckLanguage("language", v) }},
		{"providers", "PROVIDERS", parseProviders},
		{"min-rating", "MIN_RATING", numberBetween("min-rating", 0, 10)},
		{"min-votes", "MIN_VOTES", wholeNumberFrom("min-votes", 0)},
		{"max-age", "MAX_AGE", wholeNumberFrom("max-age", 0)},
		{"include-unrated", "INCLUDE_UNRATED", trueOrFalse("include-unrated")},
		{"timeout", "API_TIMEOUT_SECONDS", wholeNumberFrom("timeout", 1)},
		{"api-base-url", BaseURLSetting, parseBaseURL},
		{"debug", "DEBUG", trueOrFalse("debug")},
		{APIKeySetting, apiKeyName, parseAPIKey},
	}
}

// FindSetting returns the setting with a name (min-rating) or key (MIN_RATING).
func FindSetting(name string) (Setting, error) {
	var names []string
	for _, s := range Settings() {
		if strings.EqualFold(name, s.Name) || strings.EqualFold(name, s.Key) {
			return s, nil
		}
		names = append(names, s.Name)
	}
	return Setting{}, fmt.Errorf("unknown setting %q, use one of: %s", name, strings.Join(names, ", "))
}

// Source says where the value of a setting comes from.
type Source int

const (
	FromDefault Source = iota
	FromFile
	FromEnvironment
)

// Value returns the current value the way it was entered, even if it is wrong, and its source.
func (s Setting) Value() (string, Source) {
	value := viper.GetString(s.Key)
	switch {
	case s.InEnvironment():
		return value, FromEnvironment
	case viper.InConfig(s.Key):
		return value, FromFile
	default:
		return value, FromDefault
	}
}

// InEnvironment reports whether an environment variable sets the value. It overrides the config
// file. An empty variable counts as not set.
func (s Setting) InEnvironment() bool { return os.Getenv(s.Key) != "" }

func parseProviders(value string) (string, error) {
	if strings.Trim(value, ", ") == "" {
		return "", errors.New("invalid providers, use at least one name, see `tmdb config providers`")
	}
	return value, checkCharacters("providers", value)
}

func parseAPIKey(value string) (string, error) {
	if value == "" {
		return "", errors.New("the api-key is missing, get one at https://www.themoviedb.org/settings/api")
	}
	if value == apiKeyPlaceholder || strings.ContainsAny(value, " \t\"'$\\#") {
		return "", errors.New("invalid api-key, get one at https://www.themoviedb.org/settings/api")
	}
	return value, nil
}

// parseBaseURL accepts an empty value, which stands for the default.
func parseBaseURL(value string) (string, error) {
	if value == "" {
		return "", nil
	}
	u, err := url.Parse(value)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || strings.ContainsAny(value, "?# ") {
		return "", fmt.Errorf("invalid api-base-url %q, use an address like %s", value, DefaultAPIBaseURL)
	}
	return value, checkCharacters("api-base-url", value)
}

func trueOrFalse(name string) func(string) (string, error) {
	return func(value string) (string, error) {
		b, err := strconv.ParseBool(value)
		if err != nil {
			return "", fmt.Errorf("invalid %s %q, use true or false", name, value)
		}
		return strconv.FormatBool(b), nil
	}
}

func numberBetween(name string, lowest, highest float64) func(string) (string, error) {
	return func(value string) (string, error) {
		n, err := strconv.ParseFloat(value, 64)
		if err != nil || math.IsNaN(n) || n < lowest || n > highest {
			return "", fmt.Errorf("invalid %s %q, please enter a number from %g to %g, e.g. 7.5", name, value, lowest, highest)
		}
		return strconv.FormatFloat(n, 'f', -1, 64), nil
	}
}

func wholeNumberFrom(name string, lowest int) func(string) (string, error) {
	return func(value string) (string, error) {
		n, err := strconv.Atoi(value)
		if err != nil || n < lowest {
			return "", fmt.Errorf("invalid %s %q, please enter a whole number, at least %d", name, value, lowest)
		}
		return strconv.Itoa(n), nil
	}
}

// checkCharacters reports characters that have a special meaning in the config file.
func checkCharacters(name, value string) error {
	if strings.ContainsAny(value, "\"$\\\n\r") {
		return fmt.Errorf("invalid %s, the value must not contain double quotes, $, \\ or line breaks", name)
	}
	return nil
}
