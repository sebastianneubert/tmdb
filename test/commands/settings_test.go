package commands

import (
	"errors"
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

// The values of the file are not in use, so get must not look as if everything was fine.
func TestConfigWithAnUnusableFile(t *testing.T) {
	const header = "# tmdb version 0.7.0\n"
	for name, tt := range map[string]struct{ content, reason string }{
		"broken line": {header + "REGION=AT\nfoo bar\n", "foo bar"},
		"no header":   {"REGION=AT\n", "has no \"# tmdb version x.y.z\" header"},
		"too old":     {"# tmdb version 0.0.1\nREGION=AT\n", "it was written by tmdb 0.0.1"},
	} {
		t.Run(name, func(t *testing.T) {
			_, _, _ = withFile(t, "", "config", "get") // an empty folder, the file is written below
			home := filepath.Join(os.Getenv("XDG_CONFIG_HOME"), "tmdb")
			path := filepath.Join(home, ".env")
			if err := errors.Join(os.Mkdir(home, 0o700), os.WriteFile(path, []byte(tt.content), 0o600)); err != nil {
				t.Fatal(err)
			}

			out, err := runLoaded(t, "config", "get")
			if err != nil || !strings.Contains(out, "Your config file is not used") || !strings.Contains(out, tt.reason) || strings.Contains(out, "config init") {
				t.Errorf("get: %v:\n%s", err, out)
			}
			if out, err := runLoaded(t, "config", "get", "region"); out != "DE\n" || err == nil || !strings.Contains(err.Error(), tt.reason) {
				t.Errorf("get region = %q, %v, want the default and the reason", out, err)
			}
			if _, err := runLoaded(t, "config", "set", "region", "BE"); err == nil || !strings.Contains(err.Error(), tt.reason) {
				t.Errorf("set: %v", err)
			}
			if data, _ := os.ReadFile(path); string(data) != tt.content {
				t.Errorf("the file was changed: %q", data)
			}
		})
	}
}

func TestABrokenLineDoesNotShowTheAPIKey(t *testing.T) {
	for _, args := range [][]string{{"get"}, {"get", "region"}, {"set", "region", "BE"}} {
		out, err, _ := withFile(t, "TMDB_API_KEY "+secretKey+"\n", append([]string{"config"}, args...)...)
		if err != nil {
			out += err.Error()
		}
		if strings.Contains(out, secretKey) || !strings.Contains(out, "the line with TMDB_API_KEY has a wrong format") {
			t.Errorf("%v:\n%s", args, out)
		}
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
	if err != nil || !strings.Contains(out, "region: AT → BE\n✓ Saved\n") {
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
	if err != nil || !strings.Contains(out, "api-base-url: http://localhost:1/3 → (default)\n✓ Saved\n") {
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

// answer replaces the keyboard.
func answer(t *testing.T, text string) {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	w.WriteString(text)
	w.Close()
	old := os.Stdin
	os.Stdin = r
	t.Cleanup(func() { os.Stdin = old; r.Close() })
}

// withTerminals defines which of stdin, stdout and stderr are a terminal, and returns what is
// printed to stderr.
func withTerminals(t *testing.T, stdin, stdout, stderr bool) (errOutput func() string) {
	t.Helper()
	f, err := os.Create(filepath.Join(t.TempDir(), "stderr"))
	if err != nil {
		t.Fatal(err)
	}
	old := os.Stderr
	os.Stderr = f
	restore := commands.SetTerminal(func(f *os.File) bool {
		return f == os.Stdin && stdin || f == os.Stdout && stdout || f == os.Stderr && stderr
	})
	t.Cleanup(func() { restore(); os.Stderr = old; f.Close() })
	return func() string {
		data, _ := os.ReadFile(f.Name())
		return string(data)
	}
}

const askedChange = `^Config file: .*\.env\nmin-votes: 1000 → 300\nSave\? \[Y/n\] `

func TestConfigSetAsksBeforeItSaves(t *testing.T) {
	const old, changed = "MIN_VOTES=1000\n", "MIN_VOTES=300\n"
	for name, tt := range map[string]struct {
		stdin, stdout, stderr bool // is it a terminal?
		answer                string
		args                  []string
		file                  string
		wantOut, wantErrOut   string // regular expressions
		wantError             string
	}{
		"enter":     {true, true, true, "\n", nil, changed, `^✓ Saved\n$`, askedChange + `$`, ""},
		"yes":       {true, true, true, "y\n", nil, changed, `^✓ Saved\n$`, askedChange + `$`, ""},
		"no":        {true, true, true, "n\n", nil, old, `^$`, askedChange + `Nothing changed\.\n$`, ""},
		"no answer": {true, true, true, "", nil, old, `^$`, askedChange, "nothing was changed"},
		// a redirected output is no reason to save without a question, which has to be visible
		"stdout redirected":      {true, false, true, "n\n", nil, old, `^$`, askedChange, ""},
		"stdout redirected, yes": {true, false, true, "y\n", nil, changed, `^✓ Saved\n$`, askedChange, ""},
		"stderr redirected":      {true, true, false, "n\n", nil, old, askedChange, `^$`, ""},
		"both redirected":        {true, false, false, "y\n", nil, old, `^$`, `^$`, "Use --yes"},
		"both, with the flag":    {true, false, false, "", []string{"--yes"}, changed, `1000 → 300\n✓ Saved\n$`, `^$`, ""},
		"flag":                   {true, true, true, "n\n", []string{"-y"}, changed, `1000 → 300\n✓ Saved\n$`, `^$`, ""},
		"no input":               {false, true, true, "n\n", nil, changed, `1000 → 300\n✓ Saved\n$`, `^$`, ""},
	} {
		t.Run(name, func(t *testing.T) {
			answer(t, tt.answer)
			errOutput := withTerminals(t, tt.stdin, tt.stdout, tt.stderr)
			out, err, path := withFile(t, old, append([]string{"config", "set", "min-votes", "300"}, tt.args...)...)
			if (err != nil) != (tt.wantError != "") || err != nil && !strings.Contains(err.Error(), tt.wantError) {
				t.Errorf("error = %v, want %q", err, tt.wantError)
			}
			if !regexp.MustCompile(tt.wantOut).MatchString(out) {
				t.Errorf("stdout = %q, want %s", out, tt.wantOut)
			}
			if got := errOutput(); !regexp.MustCompile(tt.wantErrOut).MatchString(got) {
				t.Errorf("stderr = %q, want %s", got, tt.wantErrOut)
			}
			if data, _ := os.ReadFile(path); !strings.HasSuffix(string(data), "\n"+tt.file) {
				t.Errorf("file = %q, want %q", data, tt.file)
			}
		})
	}
}

func TestConfigSetDoesNotAskWithoutAChange(t *testing.T) {
	for want, args := range map[string][]string{
		"region is already AT":                         {"region", "at"},
		"language is already (language of the region)": {"language", ""},
	} {
		answer(t, "")
		errOutput := withTerminals(t, true, true, true)
		_, err, _ := withFile(t, "REGION=AT\n", append([]string{"config", "set"}, args...)...)
		if out := errOutput(); err != nil || !strings.Contains(out, want) || strings.Contains(out, "?") {
			t.Errorf("%v: %v:\n%s", args, err, out)
		}
	}
}

// The old value is the one in the file, not the one of the environment.
func TestConfigSetShowsTheOldValueOfTheFile(t *testing.T) {
	t.Setenv("MIN_VOTES", "7")
	if out, _, _ := withFile(t, "MIN_VOTES=1000\n", "config", "set", "min-votes", "7"); !strings.Contains(out, "min-votes: 1000 → 7\n") {
		t.Errorf("unexpected output:\n%s", out)
	}
	if out, _, _ := withFile(t, "REGION=AT\n", "config", "set", "max-age", "12"); !strings.Contains(out, "max-age: not set → 12\n") {
		t.Errorf("unexpected output:\n%s", out)
	}
}

func TestConfigSetReadsTheAPIKeyFromAPipe(t *testing.T) {
	answer(t, secretKey+"\n")
	out, err, path := withFile(t, "TMDB_API_KEY=fedcba9876543210old1\n", "config", "set", "api-key")
	if err != nil || strings.Contains(out, secretKey) || !strings.Contains(out, "api-key: ****old1 → ****cdef\n") {
		t.Errorf("%v:\n%s", err, out)
	}
	if data, _ := os.ReadFile(path); !strings.HasSuffix(string(data), "TMDB_API_KEY="+secretKey+"\n") {
		t.Error("the API key was not saved")
	}
}
