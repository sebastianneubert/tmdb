package commands

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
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
	t.Setenv("XDG_CACHE_HOME", "")
	if got, want := config.CacheDir(), filepath.Join("/home/me", ".cache", "tmdb"); got != want {
		t.Errorf("CacheDir() = %s, want %s", got, want)
	}
	t.Setenv("XDG_CACHE_HOME", "/x")
	if got, want := config.CacheDir(), filepath.Join("/x", "tmdb"); got != want {
		t.Errorf("CacheDir() = %s, want %s", got, want)
	}
}
