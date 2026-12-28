package config_test

import (
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/sebastianneubert/tmdb/internal/config"
)

func setting(t *testing.T, name string) config.Setting {
	t.Helper()
	s, err := config.FindSetting(name)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestFindSetting(t *testing.T) {
	for _, name := range []string{"min-rating", "MIN_RATING", "Min-Rating"} {
		if s := setting(t, name); s.Key != "MIN_RATING" {
			t.Errorf("FindSetting(%q) = %s", name, s.Key)
		}
	}
	if _, err := config.FindSetting("regoin"); err == nil || !strings.Contains(err.Error(), "region, language, providers") {
		t.Errorf("expected the valid names, got %v", err)
	}
}

// Every value of the config can be shown and changed.
func TestSettingsAreComplete(t *testing.T) {
	keys := map[string]bool{}
	for _, s := range config.Settings() {
		keys[s.Key] = true
	}
	fields := reflect.TypeFor[config.Config]()
	for i := range fields.NumField() {
		if key := fields.Field(i).Tag.Get("mapstructure"); !keys[key] {
			t.Errorf("%s (%s) is missing in Settings()", fields.Field(i).Name, key)
		}
	}
	if len(keys) != fields.NumField() {
		t.Errorf("%d settings, but Config has %d fields", len(keys), fields.NumField())
	}
}

func TestSettingParse(t *testing.T) {
	for _, tt := range []struct{ name, value, want string }{
		{"region", "be", "BE"}, {"language", "FR", "fr"}, {"language", "", ""},
		{"providers", "Netflix,Disney Plus", "Netflix,Disney Plus"},
		{"min-rating", "7", "7"}, {"min-rating", "7.50", "7.5"}, {"min-rating", "0", "0"}, {"min-rating", "10", "10"},
		{"min-votes", "0", "0"}, {"max-age", "12", "12"}, {"timeout", "1", "1"},
		{"include-unrated", "TRUE", "true"}, {"api-key", "abc123", "abc123"},
		{"debug", "1", "true"}, {"debug", "false", "false"},
		{"api-base-url", "http://localhost:8080/3", "http://localhost:8080/3"}, {"api-base-url", "", ""},
	} {
		if got, err := setting(t, tt.name).Parse(tt.value); err != nil || got != tt.want {
			t.Errorf("%s %q = %q, %v, want %q", tt.name, tt.value, got, err, tt.want)
		}
	}
	for name, values := range map[string][]string{
		"region": {"", "Germany", "UK"}, "language": {"german", "de-DE"}, "providers": {"", " , ", `a"b`, "a$HOME", `a\b`, "a\nb"},
		"min-rating": {"", "abc", "-1", "10.1", "NaN"}, "min-votes": {"", "-1", "1.5"}, "max-age": {"-1", "x"},
		"timeout": {"0", ""}, "include-unrated": {"", "maybe"}, "debug": {"", "abc"},
		"api-base-url": {"localhost:8080", "ftp://x/3", "https://", "http://:80", "https://x/3?a=b", "https://x/#a", "https://x/$HOME", "https://x y"},
		"api-key":      {"", "your_api_key_here", "a b", "a$b"},
	} {
		for _, value := range values {
			if _, err := setting(t, name).Parse(value); err == nil {
				t.Errorf("%s %q should be an error", name, value)
			}
		}
	}
	// the message must not contain the key
	if _, err := setting(t, "api-key").Parse("secret key"); err == nil || strings.Contains(err.Error(), "secret") {
		t.Errorf("unexpected error %v", err)
	}
}

func TestSaveSettingChangesOnlyOneLine(t *testing.T) {
	const header = "# tmdb version 0.7.0\n"
	for name, tt := range map[string]struct{ setting, value, before, after string }{
		"value":             {"region", "BE", "MIN_VOTES=5\nREGION=DE\nMAX_AGE=6\n", "MIN_VOTES=5\nREGION=BE\nMAX_AGE=6\n"},
		"comment after it":  {"region", "BE", "REGION=DE  # home\n", "REGION=BE  # home\n"},
		"quotes stay":       {"providers", "Wow", "PROVIDERS=\"Netflix,Disney Plus\" # mine\n", "PROVIDERS=\"Wow\" # mine\n"},
		"quotes are added":  {"providers", "Disney Plus", "PROVIDERS=Netflix\n", "PROVIDERS=\"Disney Plus\"\n"},
		"single quotes":     {"providers", "Wow", "PROVIDERS='Disney Plus'\n", "PROVIDERS=Wow\n"},
		"export and spaces": {"region", "BE", "export REGION = DE\n", "export REGION = BE\n"},
		"empty value":       {"region", "BE", "REGION=\nMIN_VOTES=5\n", "REGION=BE\nMIN_VOTES=5\n"},
		"the last one wins": {"region", "BE", "REGION=DE\nREGION=AT\n", "REGION=DE\nREGION=BE\n"},
		"commented out":     {"language", "fr", "REGION=DE\n# language, see TMDB_LANGUAGE\n# TMDB_LANGUAGE=en\nMAX_AGE=6\n", "REGION=DE\n# language, see TMDB_LANGUAGE\nTMDB_LANGUAGE=fr\nMAX_AGE=6\n"},
		"example and value": {"max-age", "6", "# MAX_AGE=12\nMAX_AGE=16\n", "# MAX_AGE=12\nMAX_AGE=6\n"},
		"comment stays":     {"max-age", "6", "# MAX_AGE=12  # FSK\n", "MAX_AGE=6  # FSK\n"},
		"quoted example":    {"providers", "Wow", "# PROVIDERS=\"Disney Plus\"\n", "PROVIDERS=\"Wow\"\n"},
		"a sentence":        {"region", "BE", "# REGION=DE is the default\nMAX_AGE=6\n", "# REGION=DE is the default\nMAX_AGE=6\nREGION=BE\n"},
		"new":               {"max-age", "6", "REGION=DE\n", "REGION=DE\nMAX_AGE=6\n"},
		"no last newline":   {"max-age", "6", "REGION=DE", "REGION=DE\nMAX_AGE=6\n"},
		"windows":           {"region", "BE", "REGION=DE\r\n# MAX_AGE=1\r\n", "REGION=BE\r\n# MAX_AGE=1\r\n"},
		"windows comment":   {"max-age", "6", "REGION=DE\r\n# MAX_AGE=1\r\n", "REGION=DE\r\nMAX_AGE=6\r\n"},
		"removed":           {"language", "", "TMDB_LANGUAGE=en\nREGION=DE\nTMDB_LANGUAGE=fr\n", "# TMDB_LANGUAGE=en\nREGION=DE\n# TMDB_LANGUAGE=fr\n"},
		"nothing to remove": {"language", "", "REGION=DE\n", "REGION=DE\n"},
		"similar name":      {"region", "BE", "MY_REGION=1\nREGION_X=2\nREGION=DE\n", "MY_REGION=1\nREGION_X=2\nREGION=BE\n"},
	} {
		t.Run(name, func(t *testing.T) {
			path := writeFile(t, t.TempDir(), header+tt.before)
			if err := config.SaveSetting(path, setting(t, tt.setting), tt.value); err != nil {
				t.Fatal(err)
			}
			if got, _ := os.ReadFile(path); string(got) != header+tt.after {
				t.Errorf("got  %q\nwant %q", got, header+tt.after)
			}
		})
	}
}

// If the result would be read in another way than intended, nothing is written.
func TestSaveSettingLeavesAFileItCannotChange(t *testing.T) {
	for name, content := range map[string]string{
		"broken line":        "REGION=DE\nthis is not a setting\n",
		"used by another":    "REGION=DE\nPROVIDERS=\"Netflix $REGION\"\n",
		"inside a multiline": "PROVIDERS=\"Netflix\nREGION=AT\n\"\n",
	} {
		dir := t.TempDir()
		path := writeFile(t, dir, content)
		if err := config.SaveSetting(path, setting(t, "region"), "BE"); err == nil {
			t.Errorf("%s: expected an error", name)
		}
		if got, _ := os.ReadFile(path); string(got) != content {
			t.Errorf("%s: the file was changed: %q", name, got)
		}
		if files, _ := os.ReadDir(dir); len(files) != 1 {
			t.Errorf("%s: temporary files are left: %v", name, files)
		}
	}
}

func TestSaveSettingKeepsLinksAndProtectsTheFile(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("unix permissions and links")
	}
	target := writeFile(t, t.TempDir(), "REGION=DE\n")
	if err := os.Chmod(target, 0o644); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(t.TempDir(), ".env")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	if err := config.SaveSetting(link, setting(t, "region"), "BE"); err != nil {
		t.Fatal(err)
	}
	if info, err := os.Lstat(link); err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Errorf("the link was replaced by a file (%v)", err)
	}
	info, err := os.Stat(target)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("permissions = %v, %v, want 600", info.Mode().Perm(), err)
	}
	if got, _ := os.ReadFile(target); string(got) != "REGION=BE\n" {
		t.Errorf("content = %q", got)
	}
}

func TestSettingValueAndSource(t *testing.T) {
	workDir, _ := isolate(t)
	writeFile(t, workDir, "# tmdb version 0.7.0\nREGION=Germany\nMIN_RATING=abc\nMIN_VOTES=5\n")
	t.Setenv("MIN_VOTES", "7")
	config.InitWith(config.InitOptions{Quiet: true, AllowInvalid: true})

	for _, tt := range []struct {
		name, value string
		source      config.Source
	}{
		{"region", "Germany", config.FromFile}, // as entered, also if it is wrong
		{"min-rating", "abc", config.FromFile},
		{"min-votes", "7", config.FromEnvironment},
		{"timeout", "20", config.FromDefault},
		{"language", "", config.FromDefault},
	} {
		if value, source := setting(t, tt.name).Value(); value != tt.value || source != tt.source {
			t.Errorf("%s = %q, %v, want %q, %v", tt.name, value, source, tt.value, tt.source)
		}
	}
}
