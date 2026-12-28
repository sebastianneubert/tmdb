package config

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/viper"
)

const (
	DefaultRegion       = "DE"
	DefaultProviders    = "Netflix,Disney Plus,Wow,Rtl+,AmazonPrime"
	DefaultTimeout      = 20
	DefaultAPIBaseURL   = "https://api.themoviedb.org/3"
	DefaultMinRating    = 7.5
	DefaultMinVotes     = 1000
	DefaultMaxAge       = 0 // 0 = age filter off
	DefaultDebug        = false
	MaxPagesToSearch    = 5
	MaxResultsToDisplay = 40
)

type Config struct {
	APIKey string `mapstructure:"TMDB_API_KEY"`
	Region string `mapstructure:"REGION"`
	// Language of titles, descriptions and genre names (de), "" = the language of the region.
	// Use Locale to get the language of a request.
	Language  string  `mapstructure:"TMDB_LANGUAGE"`
	Providers string  `mapstructure:"PROVIDERS"`
	MinRating float64 `mapstructure:"MIN_RATING"`
	MinVotes  int     `mapstructure:"MIN_VOTES"`
	Timeout   int     `mapstructure:"API_TIMEOUT_SECONDS"`
	DEBUG     bool    `mapstructure:"DEBUG"`
	// BaseURL is the TMDb API base URL (optional, rarely needs changing).
	BaseURL string `mapstructure:"API_BASE_URL"`

	// MaxAge hides movies with an age recommendation above this age (0 = off).
	MaxAge int `mapstructure:"MAX_AGE"`
	// IncludeUnrated also shows movies without an age recommendation when MaxAge is set.
	IncludeUnrated bool `mapstructure:"INCLUDE_UNRATED"`
}

var AppConfig Config

// loadError is the reason why the config file could not be read.
var loadError error

// LoadError returns why the config file in use could not be read, so that its values are missing.
func LoadError() error { return loadError }

// InitOptions controls how InitWith treats the config file.
type InitOptions struct {
	// Quiet suppresses all notices. Used for commands like completion and help, where
	// extra output would get in the way of the shell.
	Quiet bool
	// AllowSetup lets InitWith offer to create the config file interactively if there is none.
	// It only asks if tmdb runs in a terminal.
	AllowSetup bool
	// AllowInvalid continues if a value has the wrong type, e.g. a rating that is not a number.
	AllowInvalid bool
}

// InitWith loads the config. The config file is searched in this order:
//  1. .env in the current folder
//  2. .env in the config folder (~/.config/tmdb, see ConfigDir)
//
// A file is only used if it starts with the "# tmdb version x.y.z" header and is compatible
// with this tmdb version. Environment variables always override values of the file.
func InitWith(opts InitOptions) {
	viper.AutomaticEnv()

	viper.SetDefault("REGION", DefaultRegion)
	viper.SetDefault(LanguageSetting, "")
	viper.SetDefault("PROVIDERS", DefaultProviders)
	viper.SetDefault("MIN_RATING", DefaultMinRating)
	viper.SetDefault("MIN_VOTES", DefaultMinVotes)
	viper.SetDefault("API_TIMEOUT_SECONDS", DefaultTimeout)
	viper.SetDefault("MAX_AGE", DefaultMaxAge)
	viper.SetDefault("INCLUDE_UNRATED", false)
	viper.SetDefault(BaseURLSetting, DefaultAPIBaseURL)
	viper.SetDefault("DEBUG", DefaultDebug)
	viper.SetDefault("TMDB_API_KEY", "")

	loadError = nil
	path := resolveConfigFile(opts)
	if path != "" {
		viper.SetConfigFile(path)
		viper.SetConfigType("env")

		if err := withoutAPIKey(viper.ReadInConfig()); err != nil {
			loadError = fmt.Errorf("cannot read %s: %w", path, err)
			path = ""
			if !opts.Quiet {
				fmt.Fprintf(os.Stderr, "ERROR: cannot read config: %v\n", err)
			}
		}
	}

	if err := viper.Unmarshal(&AppConfig); err != nil && !opts.AllowInvalid {
		fmt.Fprintf(os.Stderr, "FATAL: cannot convert config: %v\nRun `tmdb config get` to find the wrong value.\n", err)
		os.Exit(1) // critical error, the program has to stop
	}

	if AppConfig.DEBUG && path != "" && !opts.Quiet {
		fmt.Fprintf(os.Stderr, "Using config file: %s\n", path)
	}
}

// withoutAPIKey replaces an error that quotes the line with the API key.
func withoutAPIKey(err error) error {
	if err != nil && strings.Contains(strings.ToUpper(err.Error()), apiKeyName) {
		return errors.New("the line with " + apiKeyName + " has a wrong format")
	}
	return err
}

// resolveConfigFile returns the config file to load, or "" if there is none. Problems are
// reported on stderr, and the user may be asked to create a config if there is none.
func resolveConfigFile(opts InitOptions) string {
	workDir, err := os.Getwd()
	if err != nil {
		workDir = "."
	}

	configDir, err := ConfigDir()
	if err != nil {
		configDir = ""
	}

	loc := Locate(workDir, configDir)
	if loc.Path != "" || opts.Quiet {
		return loc.Path
	}

	// A file exists in the config folder, but it cannot be used: never overwrite it silently.
	if loc.HomeExists {
		for _, problem := range loc.Problems {
			fmt.Fprintf(os.Stderr, "WARNING: %s\n", problem)
		}
		fmt.Fprintln(os.Stderr, "Run `tmdb config init` to create a new config file.")
		return ""
	}

	// Setups that only use environment variables do not need a file.
	if os.Getenv(apiKeyName) != "" {
		return ""
	}

	if loc.SkippedLocal != "" {
		fmt.Fprintf(os.Stderr, "NOTE: %s\n", loc.SkippedLocal)
	}

	notFound := fmt.Sprintf("No tmdb config found (looked in %s).", loc.LocalPath)
	if loc.HomePath != "" {
		notFound = fmt.Sprintf("No tmdb config found (looked in %s and %s).", loc.LocalPath, loc.HomePath)
	}

	if opts.AllowSetup && loc.HomePath != "" && IsInteractive() {
		fmt.Fprintln(os.Stderr, notFound)
		if path := offerSetup(loc.HomePath); path != "" {
			return path
		}
		fmt.Fprintln(os.Stderr, "Continuing with environment variables and defaults. Run `tmdb config init` to create the config later.")
		return ""
	}

	fmt.Fprintf(os.Stderr, "%s Using environment variables and defaults.", notFound)
	if loc.HomePath != "" {
		fmt.Fprint(os.Stderr, " Run `tmdb config init` to create a config.")
	}
	fmt.Fprintln(os.Stderr)
	return ""
}

// offerSetup asks the user to create the config file at path.
// It returns path if the file was created, or "" if nothing was created.
func offerSetup(path string) string {
	in := bufio.NewReader(os.Stdin)

	create, err := Confirm(in, os.Stderr, fmt.Sprintf("Create %s now?", path), true)
	if err != nil || !create {
		return ""
	}

	fmt.Fprintln(os.Stderr)
	if err := SetupFromDist(in, os.Stderr, path); err != nil {
		fmt.Fprintf(os.Stderr, "Setup failed: %v\n", err)
		return ""
	}
	fmt.Fprintln(os.Stderr)
	return path
}

func Get() Config {
	return AppConfig
}
