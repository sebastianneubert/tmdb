package commands

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/sebastianneubert/tmdb/internal/commands"
	"github.com/sebastianneubert/tmdb/internal/config"
	"github.com/spf13/viper"
)

const secretKey = "0123456789abcdef0123456789abcdef"

// withFile runs a command with a real config file, the only one that can be found. An empty
// content means that there is no file.
func withFile(t *testing.T, content string, args ...string) (out string, err error, path string) {
	t.Helper()
	dir := t.TempDir()
	t.Chdir(dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	for _, s := range config.Settings() {
		if s.Key != "MIN_VOTES" { // the tests set this one
			t.Setenv(s.Key, "")
		}
	}
	path = filepath.Join(dir, ".env")
	if content != "" {
		if err := os.WriteFile(path, []byte("# tmdb version 0.7.0\n"+content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	out, err = runLoaded(t, args...)
	return out, err, path
}

// runLoaded loads the config like the CLI does and runs a command.
func runLoaded(t *testing.T, args ...string) (string, error) {
	t.Helper()
	old := config.AppConfig
	viper.Reset()
	defer func() { viper.Reset(); config.AppConfig = old }()
	config.InitWith(config.InitOptions{Quiet: true, AllowInvalid: true})
	finish := withState(t, config.Get(), nil)
	err := commands.RunCommand(args)
	return finish(), err
}

func TestConfigGetShowsValuesAndSources(t *testing.T) {
	t.Setenv("MIN_VOTES", "7")
	out, err, _ := withFile(t, "TMDB_API_KEY="+secretKey+"\nREGION=AT\nMIN_RATING=abc\n", "config", "get")
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range []string{
		`Config file: .*\.env\n`,
		`   Setting +Value +Set in\n`,
		`   region +AT +config file\n`,
		`   language +de +language of the region\n`,
		` ! min-rating +abc +config file\n`,
		`   min-votes +7 +environment variable MIN_VOTES\n`,
		`   timeout +20 +default\n`,
		`   api-key +\*\*\*\*cdef +config file\n`,
		`! invalid min-rating "abc"`,
	} {
		if !regexp.MustCompile(row).MatchString(out) {
			t.Errorf("no match for %q:\n%s", row, out)
		}
	}
	if strings.Contains(out, secretKey[:28]) {
		t.Errorf("the API key is shown:\n%s", out)
	}
}

func TestConfigGetWithoutAFile(t *testing.T) {
	out, err, _ := withFile(t, "", "config", "get")
	if err != nil || !strings.Contains(out, "No config file, create one with `tmdb config init`") || !regexp.MustCompile(`! api-key +not set *\n`).MatchString(out) {
		t.Errorf("%v:\n%s", err, out)
	}
}

func TestConfigGetOneValue(t *testing.T) {
	const content = "TMDB_API_KEY=" + secretKey + "\nREGION=AT\nTIMEOUT=1\n"
	for name, want := range map[string]string{"region": "AT\n", "REGION": "AT\n", "language": "de\n", "min-rating": "7.5\n", "api-key": "****cdef\n"} {
		if out, err, _ := withFile(t, content, "config", "get", name); err != nil || out != want {
			t.Errorf("get %s = %q, %v, want %q", name, out, err, want)
		}
	}
	if out, err, _ := withFile(t, "REGION=Germany\n", "config", "get", "region"); out != "Germany\n" || err == nil {
		t.Errorf("wrong value: %q, %v, want the value and an error", out, err)
	}
	if _, err, _ := withFile(t, content, "config", "get", "foo"); err == nil || !strings.Contains(err.Error(), `unknown setting "foo"`) {
		t.Errorf("unexpected error %v", err)
	}
}

func TestConfigSetIsUsedByTheNextCommand(t *testing.T) {
	out, err, path := withFile(t, "# my config\nREGION=AT\n", "config", "set", "region", "be")
	if err != nil || !strings.Contains(out, "✓ Saved region: BE") {
		t.Fatalf("%v:\n%s", err, out)
	}
	if data, _ := os.ReadFile(path); string(data) != "# tmdb version 0.7.0\n# my config\nREGION=BE\n" {
		t.Errorf("file = %q", data)
	}
	if out, err := runLoaded(t, "config", "get", "language"); err != nil || out != "nl\n" {
		t.Errorf("language = %q, %v, want nl", out, err)
	}
}

func TestConfigSetCorrectsAWrongValue(t *testing.T) {
	_, err, path := withFile(t, "MIN_RATING=abc\n", "config", "set", "min-rating", "7")
	if data, _ := os.ReadFile(path); err != nil || !strings.HasSuffix(string(data), "MIN_RATING=7\n") {
		t.Errorf("%v: %q", err, data)
	}
}

// All commands stop with DEBUG=abc and refer to config get, so it has to be shown there.
func TestConfigFindsAndCorrectsAWrongDebugValue(t *testing.T) {
	out, err, _ := withFile(t, "DEBUG=abc\nREGION=AT\n", "config", "get")
	if err != nil || !regexp.MustCompile(` ! debug +abc +config file\n`).MatchString(out) || !strings.Contains(out, `invalid debug "abc"`) {
		t.Errorf("%v:\n%s", err, out)
	}
	_, err, path := withFile(t, "DEBUG=abc\nREGION=AT\n", "config", "set", "debug", "false")
	if data, _ := os.ReadFile(path); err != nil || !strings.HasSuffix(string(data), "\nDEBUG=false\nREGION=AT\n") {
		t.Errorf("%v: %q", err, data)
	}
}

func TestConfigResetsTheBaseURL(t *testing.T) {
	out, err, path := withFile(t, "API_BASE_URL=http://localhost:1/3\n", "config", "set", "api-base-url", "")
	if err != nil || !strings.Contains(out, "Saved api-base-url: (default)") {
		t.Errorf("%v:\n%s", err, out)
	}
	if data, _ := os.ReadFile(path); !strings.HasSuffix(string(data), "\n# API_BASE_URL=http://localhost:1/3\n") {
		t.Errorf("file = %q", data)
	}
	// an empty value in the file stands for the default too
	if out, err, _ := withFile(t, "API_BASE_URL=\n", "config", "get", "api-base-url"); err != nil || out != config.DefaultAPIBaseURL+"\n" {
		t.Errorf("get = %q, %v", out, err)
	}
}

func TestConfigSetErrorsDoNotChangeTheFile(t *testing.T) {
	const content = "REGION=AT\n"
	for want, args := range map[string][]string{
		`invalid region "Germany"`:         {"region", "Germany"},
		`invalid region ""`:                {"region", ""},
		`invalid language "german"`:        {"language", "german"},
		`unknown setting "foo"`:            {"foo", "1"},
		"the value is missing":             {"region"},
		"name and value are missing":       nil,
		`set providers "Netflix Wow"`:      {"providers", "Netflix", "Wow"},
		"the API key must not be an argum": {"api-key", secretKey},
	} {
		out, err, path := withFile(t, content, append([]string{"config", "set"}, args...)...)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%v: got error %v, want %q", args, err, want)
		}
		if err != nil && strings.Contains(err.Error()+out, secretKey) {
			t.Errorf("%v: the API key is shown", args)
		}
		if data, _ := os.ReadFile(path); string(data) != "# tmdb version 0.7.0\n"+content {
			t.Errorf("%v: the file was changed: %q", args, data)
		}
	}
	_, err, path := withFile(t, "", "config", "set", "region", "BE")
	if err == nil || !strings.Contains(err.Error(), "`tmdb config init`") {
		t.Errorf("without a file: %v", err)
	}
	if _, statErr := os.Stat(path); statErr == nil {
		t.Error("a file was created")
	}
}

func TestConfigSetWarnsAboutTheEnvironment(t *testing.T) {
	t.Setenv("MIN_VOTES", "7")
	out, err, _ := withFile(t, "REGION=AT\n", "config", "set", "min-votes", "5")
	if err != nil || !strings.Contains(out, "environment variable MIN_VOTES is set and overrides") {
		t.Errorf("%v:\n%s", err, out)
	}
	if out, _, _ := withFile(t, "REGION=AT\n", "config", "set", "region", "BE"); strings.Contains(out, "environment") {
		t.Errorf("REGION is not in the environment:\n%s", out)
	}
}

func TestConfigSetReadsTheAPIKeyFromAPipe(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	w.WriteString(secretKey + "\n")
	w.Close()
	oldStdin := os.Stdin
	os.Stdin = r
	defer func() { os.Stdin = oldStdin; r.Close() }()

	out, err, path := withFile(t, "TMDB_API_KEY=old\n", "config", "set", "api-key")
	if err != nil || strings.Contains(out, secretKey) || !strings.Contains(out, "****cdef") {
		t.Errorf("%v:\n%s", err, out)
	}
	if data, _ := os.ReadFile(path); !strings.HasSuffix(string(data), "TMDB_API_KEY="+secretKey+"\n") {
		t.Error("the API key was not saved")
	}
}
