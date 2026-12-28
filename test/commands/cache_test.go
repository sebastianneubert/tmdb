package commands

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/sebastianneubert/tmdb/internal/commands"
	"github.com/sebastianneubert/tmdb/internal/config"
)

func TestNoCacheAsksAgain(t *testing.T) {
	requests := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests++
		w.Header().Set("Cache-Control", "max-age=600")
		w.Write([]byte(`{"genres":[{"id":1,"name":"Drama"}]}`))
	}))
	defer srv.Close()
	home := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", home)

	for i, tt := range []struct {
		args []string
		want int
	}{{nil, 1}, {nil, 1}, {[]string{"--no-cache"}, 2}, {nil, 2}} {
		finish := withState(t, config.Config{APIKey: "k", Region: "US", Timeout: 5, BaseURL: srv.URL}, nil)
		err := commands.RunCommand(append([]string{"config", "genres"}, tt.args...))
		if out := finish(); err != nil || requests != tt.want {
			t.Errorf("call %d: %d requests, want %d (%v)\n%s", i+1, requests, tt.want, err, out)
		}
	}
	if files, _ := filepath.Glob(filepath.Join(home, "tmdb", "*.json.gz")); len(files) != 1 {
		t.Errorf("files = %v, want one", files)
	}
}

func TestCacheDir(t *testing.T) {
	t.Setenv("HOME", "/home/me")
	t.Setenv("USERPROFILE", "/home/me")
	for _, unusable := range []string{"", "relative/path"} {
		t.Setenv("XDG_CACHE_HOME", unusable)
		if got, want := config.CacheDir(), filepath.Join("/home/me", ".cache", "tmdb"); got != want {
			t.Errorf("CacheDir() with %q = %s, want %s", unusable, got, want)
		}
	}
	t.Setenv("XDG_CACHE_HOME", "/x")
	if got, want := config.CacheDir(), filepath.Join("/x", "tmdb"); got != want {
		t.Errorf("CacheDir() = %s, want %s", got, want)
	}
}

func TestClearCacheAsksFirst(t *testing.T) {
	const asked = `^Cache: .*tmdb\n2 files, 3 KB\nDelete\? \[Y/n\] `
	const notAsked = `^Cache: .*tmdb\n2 files, 3 KB\n✓ Deleted\n$`
	for name, tt := range map[string]struct {
		stdin, stdout, stderr bool // is it a terminal?
		answer                string
		args                  []string
		deleted               bool
		wantOut, wantErrOut   string // regular expressions
		wantError             string
	}{
		"enter":             {true, true, true, "\n", nil, true, `^✓ Deleted\n$`, asked + `$`, ""},
		"no":                {true, true, true, "n\n", nil, false, `^$`, asked + `Nothing changed\.\n$`, ""},
		"no answer":         {true, true, true, "", nil, false, `^$`, asked, "nothing was changed"},
		"stdout redirected": {true, false, true, "n\n", nil, false, `^$`, asked, ""},
		"stderr redirected": {true, true, false, "n\n", nil, false, asked, `^$`, ""},
		"both redirected":   {true, false, false, "y\n", nil, false, `^$`, `^$`, "Use --yes"},
		"flag":              {true, true, true, "n\n", []string{"--yes"}, true, notAsked, `^$`, ""},
		"no input":          {false, true, true, "n\n", nil, true, notAsked, `^$`, ""},
	} {
		t.Run(name, func(t *testing.T) {
			home := t.TempDir()
			t.Setenv("XDG_CACHE_HOME", home)
			dir := filepath.Join(home, "tmdb")
			if err := os.Mkdir(dir, 0o700); err != nil {
				t.Fatal(err)
			}
			for _, name := range []string{strings.Repeat("a", 64) + ".json.gz", strings.Repeat("b", 64) + ".json.gz"} {
				if err := os.WriteFile(filepath.Join(dir, name), make([]byte, 1500), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			answer(t, tt.answer)
			errOutput := withTerminals(t, tt.stdin, tt.stdout, tt.stderr)
			finish := withState(t, config.Config{}, nil)
			err := commands.RunCommand(append([]string{"config", "clear-cache"}, tt.args...))
			out := finish()

			if (err != nil) != (tt.wantError != "") || err != nil && !strings.Contains(err.Error(), tt.wantError) {
				t.Errorf("error = %v, want %q", err, tt.wantError)
			}
			if !regexp.MustCompile(tt.wantOut).MatchString(out) {
				t.Errorf("stdout = %q, want %s", out, tt.wantOut)
			}
			if got := errOutput(); !regexp.MustCompile(tt.wantErrOut).MatchString(got) {
				t.Errorf("stderr = %q, want %s", got, tt.wantErrOut)
			}
			if files, _ := os.ReadDir(dir); (len(files) == 0) != tt.deleted {
				t.Errorf("files = %v, deleted should be %v", files, tt.deleted)
			}
		})
	}
}

func TestClearCacheWithoutFiles(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	errOutput := withTerminals(t, true, true, true)
	finish := withState(t, config.Config{}, nil)
	err := commands.RunCommand([]string{"config", "clear-cache"})
	if out := finish(); err != nil || !strings.HasPrefix(out, "The cache is empty: ") || errOutput() != "" {
		t.Errorf("%v:\n%s%s", err, out, errOutput())
	}
}
