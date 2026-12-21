package api_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/sebastianneubert/tmdb/internal/api"
)

func TestWithBaseURLRoutesRequests(t *testing.T) {
	var gotPath, gotKey string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotKey = r.URL.Query().Get("api_key")
		w.Write([]byte(`{"results":[]}`))
	}))
	defer srv.Close()

	// trailing slash must be tolerated
	c, err := api.NewClient("secret", 5, api.WithBaseURL(srv.URL+"/3/"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.GetPopularMovies(1, "en-US"); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(gotPath, "/3/") || strings.Contains(gotPath, "//") {
		t.Errorf("unexpected path %q", gotPath)
	}
	if gotKey != "secret" {
		t.Errorf("api_key = %q", gotKey)
	}
}

func TestEmptyBaseURLKeepsDefault(t *testing.T) {
	if _, err := api.NewClient("k", 1, api.WithBaseURL("  ")); err != nil {
		t.Fatal(err)
	}
}

func TestNetworkErrorDoesNotLeakAPIKey(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	url := srv.URL
	srv.Close() // connection refused

	c, _ := api.NewClient("topsecretkey", 2, api.WithBaseURL(url))
	_, err := c.GetPopularMovies(1, "en-US")
	if err == nil {
		t.Fatal("expected error")
	}
	if strings.Contains(err.Error(), "topsecretkey") {
		t.Errorf("error leaks api key: %v", err)
	}
}

func TestNonOKStatusIsError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, `{"status_message":"Invalid API key"}`, http.StatusUnauthorized)
	}))
	defer srv.Close()
	c, _ := api.NewClient("bad", 2, api.WithBaseURL(srv.URL))
	if _, err := c.GetPopularMovies(1, "en-US"); err == nil || !strings.Contains(err.Error(), "401") {
		t.Errorf("want 401 error, got %v", err)
	}
}
