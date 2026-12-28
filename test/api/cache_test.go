package api

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/sebastianneubert/tmdb/internal/api"
)

// cacheServer answers with a list of genres and counts the requests.
type cacheServer struct {
	*httptest.Server
	requests atomic.Int32
	status   int
	header   map[string]string
	body     string
}

func newCacheServer(t *testing.T) *cacheServer {
	s := &cacheServer{status: 200, header: map[string]string{"Cache-Control": "public, max-age=3600"}, body: `{"genres":[{"id":1,"name":"Drama"}]}`}
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		s.requests.Add(1)
		for k, v := range s.header {
			w.Header().Set(k, v)
		}
		w.WriteHeader(s.status)
		w.Write([]byte(s.body))
	}))
	t.Cleanup(s.Close)
	return s
}

// genres makes a request with a new client, like a new call of tmdb.
func (s *cacheServer) genres(t *testing.T, dir, key, language string, refresh bool) error {
	t.Helper()
	c, err := api.NewClient(key, 5, api.WithBaseURL(s.URL), api.WithCache(dir, refresh))
	if err != nil {
		t.Fatal(err)
	}
	list, err := c.GetGenres(language)
	if err == nil && (len(list.Genres) != 1 || list.Genres[0].Name != "Drama") {
		t.Errorf("unexpected genres %+v", list)
	}
	return err
}

func (s *cacheServer) wantRequests(t *testing.T, want int32) {
	t.Helper()
	if got := s.requests.Load(); got != want {
		t.Errorf("%d requests, want %d", got, want)
	}
}

func savedFiles(t *testing.T, dir string) []string {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(dir, "*"))
	if err != nil {
		t.Fatal(err)
	}
	return files
}

func TestCacheAsksOnlyOnce(t *testing.T) {
	s, dir := newCacheServer(t), filepath.Join(t.TempDir(), "new", "tmdb")
	for range 3 {
		if err := s.genres(t, dir, "secretkey", "de", false); err != nil {
			t.Fatal(err)
		}
	}
	s.wantRequests(t, 1)

	s.genres(t, dir, "secretkey", "fr", false) // another request
	s.wantRequests(t, 2)
	s.genres(t, dir, "otherkey", "de", false) // a wrong key has to be noticed
	s.wantRequests(t, 3)
	s.genres(t, "", "secretkey", "de", false) // no folder, no cache
	s.wantRequests(t, 4)
}

func TestCacheRefreshReplacesTheSavedResponse(t *testing.T) {
	s, dir := newCacheServer(t), t.TempDir()
	s.genres(t, dir, "k", "de", false)
	s.genres(t, dir, "k", "de", true)
	s.wantRequests(t, 2)
	s.genres(t, dir, "k", "de", false)
	s.wantRequests(t, 2)
	if files := savedFiles(t, dir); len(files) != 1 {
		t.Errorf("files = %v, want one", files)
	}
}

// A new response always replaces the old one, even if it cannot be saved. An error does not.
func TestCacheDoesNotKeepOutdatedResponses(t *testing.T) {
	for name, tt := range map[string]struct {
		change func(s *cacheServer, dir string)
		kept   bool
	}{
		"max-age=0": {func(s *cacheServer, _ string) { s.header = map[string]string{"Cache-Control": "public, max-age=0"} }, false},
		"no-store":  {func(s *cacheServer, _ string) { s.header = map[string]string{"Cache-Control": "no-store"} }, false},
		"no header": {func(s *cacheServer, _ string) { s.header = nil }, false},
		"error 500": {func(s *cacheServer, _ string) { s.status = 500 }, true},
		"no JSON":   {func(s *cacheServer, _ string) { s.body = "<html>" }, true},
		"no server": {func(s *cacheServer, _ string) { s.CloseClientConnections(); s.Close() }, true},
	} {
		t.Run(name, func(t *testing.T) {
			s, dir := newCacheServer(t), t.TempDir()
			s.genres(t, dir, "k", "de", false)
			tt.change(s, dir)
			if err := s.genres(t, dir, "k", "de", true); (err != nil) != tt.kept {
				t.Errorf("error = %v", err)
			}
			if files := savedFiles(t, dir); (len(files) == 1) != tt.kept {
				t.Errorf("files = %v, kept should be %v", files, tt.kept)
			}
		})
	}
}

func TestCacheThatCannotBeWrittenDoesNotKeepOutdatedResponses(t *testing.T) {
	s, dir := newCacheServer(t), t.TempDir()
	s.genres(t, dir, "k", "de", false)
	// a folder with the name of the saved response: the new one cannot replace it
	path := savedFiles(t, dir)[0]
	if err := errors.Join(os.Remove(path), os.Mkdir(path, 0o700)); err != nil {
		t.Fatal(err)
	}
	if err := s.genres(t, dir, "k", "de", true); err != nil {
		t.Fatal(err)
	}
	if files := savedFiles(t, dir); len(files) != 0 {
		t.Errorf("files = %v, want none", files)
	}
}

func TestClearCacheReportsOneError(t *testing.T) {
	if runtime.GOOS == "windows" || os.Getuid() == 0 {
		t.Skip("needs unix permissions")
	}
	s, dir := newCacheServer(t), t.TempDir()
	s.genres(t, dir, "k", "de", false)
	s.genres(t, dir, "k", "fr", false)
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(dir, 0o700)
	err := api.ClearCache(dir)
	if err == nil || !strings.HasPrefix(err.Error(), "cannot delete 2 of 2 files: ") || strings.Contains(err.Error(), "\n") {
		t.Errorf("unexpected error %v", err)
	}
}

func TestCacheLifetime(t *testing.T) {
	for name, tt := range map[string]struct {
		header map[string]string
		want   time.Duration // 0 = not saved
	}{
		"max-age":      {map[string]string{"Cache-Control": "public, max-age=600"}, 10 * time.Minute},
		"upper case":   {map[string]string{"Cache-Control": "Public, Max-Age=600"}, 10 * time.Minute},
		"age":          {map[string]string{"Cache-Control": "max-age=600", "Age": "300"}, 5 * time.Minute},
		"at most":      {map[string]string{"Cache-Control": "max-age=99999999"}, 24 * time.Hour},
		"huge":         {map[string]string{"Cache-Control": "max-age=9223372036854775807"}, 24 * time.Hour},
		"too old":      {map[string]string{"Cache-Control": "max-age=600", "Age": "700"}, 0},
		"zero":         {map[string]string{"Cache-Control": "public, max-age=0"}, 0},
		"negative":     {map[string]string{"Cache-Control": "max-age=-5"}, 0},
		"no header":    {nil, 0},
		"no-store":     {map[string]string{"Cache-Control": "max-age=600, no-store"}, 0},
		"private":      {map[string]string{"Cache-Control": "private, max-age=600"}, 0},
		"not a number": {map[string]string{"Cache-Control": "max-age=abc"}, 0},
	} {
		t.Run(name, func(t *testing.T) {
			s, dir := newCacheServer(t), t.TempDir()
			s.header = tt.header
			s.genres(t, dir, "k", "de", false)
			files := savedFiles(t, dir)
			if tt.want == 0 {
				if len(files) != 0 {
					t.Errorf("saved %v", files)
				}
				return
			}
			if len(files) != 1 {
				t.Fatalf("files = %v, want one", files)
			}
			info, err := os.Stat(files[0])
			if err != nil {
				t.Fatal(err)
			}
			if rest := time.Until(info.ModTime()); rest > tt.want || rest < tt.want-time.Minute {
				t.Errorf("valid for %v, want %v", rest, tt.want)
			}
		})
	}
}

func TestCacheDoesNotSaveErrors(t *testing.T) {
	for name, change := range map[string]func(*cacheServer){
		"status": func(s *cacheServer) { s.status = 429 },
		"body":   func(s *cacheServer) { s.body = "<html>" },
	} {
		s, dir := newCacheServer(t), t.TempDir()
		change(s)
		if err := s.genres(t, dir, "k", "de", false); err == nil {
			t.Errorf("%s: expected an error", name)
		}
		if files := savedFiles(t, dir); len(files) != 0 {
			t.Errorf("%s: saved %v", name, files)
		}
	}
}

// Whatever is wrong with the files, tmdb asks TMDb and repairs them.
func TestCacheIgnoresUnusableFiles(t *testing.T) {
	setTime := func(d time.Duration) func(string) error {
		return func(path string) error { return os.Chtimes(path, time.Now(), time.Now().Add(d)) }
	}
	write := func(change func([]byte) []byte) func(string) error {
		return func(path string) error {
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			if err := os.WriteFile(path, change(data), 0o600); err != nil {
				return err
			}
			return setTime(time.Hour)(path)
		}
	}
	for name, damage := range map[string]func(string) error{
		"expired":        setTime(-time.Second),
		"wrong date":     setTime(48 * time.Hour),
		"empty":          write(func([]byte) []byte { return nil }),
		"incomplete":     write(func(b []byte) []byte { return b[:len(b)-6] }),
		"changed":        write(func(b []byte) []byte { b[len(b)-6] ^= 1; return b }),
		"not compressed": write(func([]byte) []byte { return []byte(`{"genres":[]}`) }),
	} {
		s, dir := newCacheServer(t), t.TempDir()
		s.genres(t, dir, "k", "de", false)
		if err := damage(savedFiles(t, dir)[0]); err != nil {
			t.Fatal(err)
		}
		for range 2 {
			if err := s.genres(t, dir, "k", "de", false); err != nil {
				t.Errorf("%s: %v", name, err)
			}
		}
		if got := s.requests.Load(); got != 2 {
			t.Errorf("%s: %d requests, want 2", name, got)
		}
	}
}

func TestCacheFolderCannotBeUsed(t *testing.T) {
	s, file := newCacheServer(t), filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, []byte("mine"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{file, filepath.Join(file, "tmdb")} {
		if err := s.genres(t, dir, "k", "de", false); err != nil {
			t.Errorf("%s: %v", dir, err)
		}
	}
	if data, _ := os.ReadFile(file); string(data) != "mine" {
		t.Errorf("the file was changed: %q", data)
	}
}

func TestCacheRemovesOnlyItsOldFiles(t *testing.T) {
	s, dir := newCacheServer(t), t.TempDir()
	old, soon := time.Now().Add(-2*time.Hour), time.Now().Add(time.Hour)
	a, b := strings.Repeat("a", 64)+".json.gz", strings.Repeat("b", 64)+".json.gz"
	for name, keep := range map[string]bool{a: false, "new-1.tmp": false, b: true, "notes.txt": true, "backup.json.gz": true, "new-2.tmp": true} {
		path, when := filepath.Join(dir, name), old
		if name == b {
			when = soon
		} else if name == "new-2.tmp" { // another tmdb is writing it
			when = time.Now()
		}
		if err := os.WriteFile(path, nil, 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(path, when, when); err != nil {
			t.Fatal(err)
		}
		defer func() {
			if _, err := os.Stat(path); (err == nil) != keep {
				t.Errorf("%s: kept = %v, want %v", name, err == nil, keep)
			}
		}()
	}
	s.genres(t, dir, "k", "de", false)
}

func TestClearCache(t *testing.T) {
	s, dir := newCacheServer(t), t.TempDir()
	s.genres(t, dir, "k", "de", false)
	s.genres(t, dir, "k", "fr", false)
	for _, name := range []string{"notes.txt", "backup.json.gz"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("mine"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if count, size, err := api.CacheSize(dir); count != 2 || size <= 0 || err != nil {
		t.Errorf("CacheSize() = %d, %d, %v, want 2 files", count, size, err)
	}
	if err := api.ClearCache(dir); err != nil {
		t.Fatal(err)
	}
	if files := savedFiles(t, dir); len(files) != 2 {
		t.Errorf("files = %v, want the two that are not from tmdb", files)
	}
	s.genres(t, dir, "k", "de", false)
	s.wantRequests(t, 3)

	missing := filepath.Join(dir, "missing")
	if count, _, err := api.CacheSize(missing); count != 0 || err != nil {
		t.Errorf("without a folder: %d, %v", count, err)
	}
	if err := api.ClearCache(missing); err != nil {
		t.Errorf("without a folder: %v", err)
	}
	// for Windows this folder just does not exist
	if _, _, err := api.CacheSize(filepath.Join(dir, "notes.txt")); err == nil && runtime.GOOS != "windows" {
		t.Error("a file instead of a folder should be an error")
	}
}

func TestCacheIsPrivate(t *testing.T) {
	s, dir := newCacheServer(t), filepath.Join(t.TempDir(), "tmdb")
	s.genres(t, dir, "secretkey", "de", false)
	file := savedFiles(t, dir)[0]
	data, err := os.ReadFile(file)
	if err != nil || strings.Contains(file+string(data), "secretkey") {
		t.Errorf("the API key is in %s (%v)", file, err)
	}
	if runtime.GOOS == "windows" {
		return
	}
	for path, want := range map[string]os.FileMode{dir: 0o700, file: 0o600} {
		if info, err := os.Stat(path); err != nil || info.Mode().Perm() != want {
			t.Errorf("%s: %v, %v, want %v", path, info.Mode().Perm(), err, want)
		}
	}
}

func TestCacheWithSeveralProcesses(t *testing.T) {
	s, dir := newCacheServer(t), t.TempDir()
	var wg sync.WaitGroup
	for i := range 40 {
		wg.Go(func() {
			if err := s.genres(t, dir, "k", "de", i%2 == 0); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	// Windows does not replace a file that is read at the same time, then there is no saved response
	if files := savedFiles(t, dir); len(files) > 1 || len(files) == 0 && runtime.GOOS != "windows" {
		t.Errorf("files = %v, want one", files)
	}
	if err := s.genres(t, dir, "k", "de", false); err != nil {
		t.Error(err)
	}
}
