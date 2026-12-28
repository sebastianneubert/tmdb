package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/viper"

	"github.com/sebastianneubert/tmdb/internal/config"
)

// isolate runs a test in an empty work dir and an empty config dir, without any tmdb
// environment variables, and restores the global config state afterwards.
func isolate(t *testing.T) (workDir, configDir string) {
	t.Helper()
	withAppVersion(t, "0.7.0")

	workDir = t.TempDir()
	configDir = filepath.Join(t.TempDir(), "tmdb")
	t.Chdir(workDir)
	t.Setenv("XDG_CONFIG_HOME", filepath.Dir(configDir))

	// An empty value counts as "not set" for viper.
	for _, key := range []string{
		"TMDB_API_KEY", "REGION", "TMDB_LANGUAGE", "PROVIDERS", "MIN_RATING", "MIN_VOTES",
		"API_TIMEOUT_SECONDS", "API_BASE_URL", "MAX_AGE", "INCLUDE_UNRATED", "DEBUG",
	} {
		t.Setenv(key, "")
	}

	old := config.AppConfig
	viper.Reset()
	t.Cleanup(func() {
		viper.Reset()
		config.AppConfig = old
	})
	return workDir, configDir
}

func sameFile(t *testing.T, got, want string) {
	t.Helper()
	g, err1 := filepath.EvalSymlinks(got)
	w, err2 := filepath.EvalSymlinks(want)
	if err1 != nil || err2 != nil || g != w {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestInitWithoutAnyConfigUsesDefaults(t *testing.T) {
	isolate(t)

	config.InitWith(config.InitOptions{Quiet: true})

	c := config.Get()
	if c.APIKey != "" || c.Region != config.DefaultRegion || c.Providers != config.DefaultProviders ||
		c.MinRating != config.DefaultMinRating || c.MinVotes != config.DefaultMinVotes ||
		c.Timeout != config.DefaultTimeout || c.BaseURL != config.DefaultAPIBaseURL ||
		c.MaxAge != config.DefaultMaxAge || c.IncludeUnrated || c.DEBUG {
		t.Errorf("unexpected defaults: %+v", c)
	}
	if config.ActiveFile() != "" {
		t.Errorf("ActiveFile() = %q, want none", config.ActiveFile())
	}
}

func TestInitReadsConfigFromWorkDir(t *testing.T) {
	workDir, _ := isolate(t)
	path := writeFile(t, workDir, "# tmdb version 0.7.0\n"+
		"TMDB_API_KEY=from-file\nREGION=AT\nMIN_RATING=6.5\nMIN_VOTES=42\n"+
		"API_TIMEOUT_SECONDS=9\nMAX_AGE=12\nINCLUDE_UNRATED=true\n"+
		"API_BASE_URL=http://localhost:8080/3\nPROVIDERS=Netflix\n")

	config.InitWith(config.InitOptions{Quiet: true})

	c := config.Get()
	if c.APIKey != "from-file" || c.Region != "AT" || c.MinRating != 6.5 || c.MinVotes != 42 ||
		c.Timeout != 9 || c.MaxAge != 12 || !c.IncludeUnrated ||
		c.BaseURL != "http://localhost:8080/3" || c.Providers != "Netflix" {
		t.Errorf("config not read from file: %+v", c)
	}
	sameFile(t, config.ActiveFile(), path)
}

func TestInitReadsConfigFromConfigDir(t *testing.T) {
	_, configDir := isolate(t)
	path := writeFile(t, configDir, "# tmdb version 0.7.0\nTMDB_API_KEY=from-home\n")

	config.InitWith(config.InitOptions{Quiet: true})

	if got := config.Get().APIKey; got != "from-home" {
		t.Errorf("APIKey = %q", got)
	}
	sameFile(t, config.ActiveFile(), path)
}

func TestWorkDirConfigWinsOverConfigDir(t *testing.T) {
	workDir, configDir := isolate(t)
	writeFile(t, workDir, "# tmdb version 0.7.0\nTMDB_API_KEY=local\n")
	writeFile(t, configDir, "# tmdb version 0.7.0\nTMDB_API_KEY=home\n")

	config.InitWith(config.InitOptions{Quiet: true})

	if got := config.Get().APIKey; got != "local" {
		t.Errorf("APIKey = %q, want the local one", got)
	}
}

func TestEnvironmentOverridesConfigFile(t *testing.T) {
	workDir, _ := isolate(t)
	writeFile(t, workDir, "# tmdb version 0.7.0\nTMDB_API_KEY=from-file\nREGION=AT\n")
	t.Setenv("REGION", "US")

	config.InitWith(config.InitOptions{Quiet: true})

	c := config.Get()
	if c.Region != "US" {
		t.Errorf("Region = %q, environment should win", c.Region)
	}
	if c.APIKey != "from-file" {
		t.Errorf("APIKey = %q, other values still come from the file", c.APIKey)
	}
}

func TestForeignEnvFileIsIgnored(t *testing.T) {
	workDir, _ := isolate(t)
	// a .env of some other project: no tmdb header, must never be read
	writeFile(t, workDir, "TMDB_API_KEY=not-ours\nREGION=XX\n")

	config.InitWith(config.InitOptions{Quiet: true})

	c := config.Get()
	if c.APIKey != "" || c.Region != config.DefaultRegion {
		t.Errorf("foreign .env was used: %+v", c)
	}
	if config.ActiveFile() != "" {
		t.Errorf("ActiveFile() = %q, want none", config.ActiveFile())
	}
}

func TestInitWithAPIKeyFromEnvironmentOnly(t *testing.T) {
	isolate(t)
	t.Setenv("TMDB_API_KEY", "env-key")

	config.InitWith(config.InitOptions{Quiet: true})

	if got := config.Get().APIKey; got != "env-key" {
		t.Errorf("APIKey = %q", got)
	}
}

func TestIsInteractiveIsFalseWithoutTerminal(t *testing.T) {
	oldIn, oldOut, oldErr := os.Stdin, os.Stdout, os.Stderr
	defer func() { os.Stdin, os.Stdout, os.Stderr = oldIn, oldOut, oldErr }()

	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	defer w.Close()
	os.Stdin, os.Stdout, os.Stderr = r, w, w

	if config.IsInteractive() {
		t.Error("pipes are not a terminal, setup must not be offered")
	}
}
