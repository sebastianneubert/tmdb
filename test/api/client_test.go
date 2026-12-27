package api_test

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/sebastianneubert/tmdb/internal/api"
	"github.com/sebastianneubert/tmdb/internal/config"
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

// captureStderr runs f and returns everything it wrote to os.Stderr.
func captureStderr(t *testing.T, f func()) string {
	t.Helper()
	old := os.Stderr
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stderr = w
	done := make(chan string)
	go func() {
		var buf bytes.Buffer
		io.Copy(&buf, r)
		done <- buf.String()
	}()
	defer func() { os.Stderr = old }()

	f()
	w.Close()
	return <-done
}

func TestDebugDumpGoesToStderrNotStdout(t *testing.T) {
	old := config.AppConfig
	config.AppConfig.DEBUG = true
	defer func() { config.AppConfig = old }()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"page":1,"results":[]}`))
	}))
	defer srv.Close()
	c, _ := api.NewClient("k", 5, api.WithBaseURL(srv.URL))

	// stdout must stay clean so that piping works
	oldOut := os.Stdout
	outR, outW, _ := os.Pipe()
	os.Stdout = outW
	var stderr string
	stderr = captureStderr(t, func() {
		if _, err := c.GetPopularMovies(1, "en"); err != nil {
			t.Error(err)
		}
	})
	outW.Close()
	os.Stdout = oldOut
	stdout, _ := io.ReadAll(outR)

	if len(stdout) != 0 {
		t.Errorf("debug output leaked to stdout: %q", stdout)
	}
	if !strings.Contains(stderr, "API Response Body") || !strings.Contains(stderr, "\"page\": 1") {
		t.Errorf("expected the pretty-printed response on stderr, got %q", stderr)
	}
}

func TestDebugDumpPrintsNonJSONBodyAsIs(t *testing.T) {
	old := config.AppConfig
	config.AppConfig.DEBUG = true
	defer func() { config.AppConfig = old }()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "<html>Bad Gateway</html>", http.StatusBadGateway)
	}))
	defer srv.Close()
	c, _ := api.NewClient("k", 5, api.WithBaseURL(srv.URL))

	var err error
	stderr := captureStderr(t, func() { _, err = c.GetPopularMovies(1, "en") })
	if err == nil || !strings.Contains(err.Error(), "502") {
		t.Errorf("want 502 error, got %v", err)
	}
	if !strings.Contains(stderr, "<html>Bad Gateway</html>") {
		t.Errorf("expected the raw body on stderr, got %q", stderr)
	}
}

func TestNoDebugOutputByDefault(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"results":[]}`))
	}))
	defer srv.Close()
	c, _ := api.NewClient("k", 5, api.WithBaseURL(srv.URL))

	stderr := captureStderr(t, func() { c.GetPopularMovies(1, "en") })
	if stderr != "" {
		t.Errorf("expected no output without DEBUG, got %q", stderr)
	}
}

func TestStatusErrorsAreShort(t *testing.T) {
	tests := map[string]struct {
		status int
		body   string
		want   string
	}{
		"TMDb message":                {429, `{"status_code":25,"status_message":"Your request count is over the limit.","success":false}`, "API returned status 429: Your request count is over the limit."},
		"HTML page":                   {502, "<html>\n<body>Oops</body></html>", "API returned status 502: Bad Gateway"},
		"empty body":                  {429, "", "API returned status 429: Too Many Requests"},
		"unknown status":              {520, "<html>Web server is returning an unknown error</html>", "API returned status 520"},
		"unknown status with message": {520, `{"status_message":"Try again later."}`, "API returned status 520: Try again later."},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tt.status)
				w.Write([]byte(tt.body))
			}))
			defer srv.Close()
			c, err := api.NewClient("k", 5, api.WithBaseURL(srv.URL))
			if err != nil {
				t.Fatal(err)
			}
			if _, err = c.GetPopularMovies(1, "en"); err == nil || err.Error() != tt.want {
				t.Errorf("error %v, want %q", err, tt.want)
			}
		})
	}
}
