package api

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	cacheSuffix = ".json.gz"
	cacheTemp   = "new-*.tmp"

	// maxLifetime limits what TMDb says. It also detects wrong dates of files, e.g. after the clock
	// of the computer was corrected.
	maxLifetime = 24 * time.Hour
)

// cache keeps responses in a folder, one compressed file for each. The modification time of a file
// is the time when the response expires. If something does not work, there is just no saved
// response, so no function returns an error.
type cache struct {
	dir     string
	refresh bool // only write
	cleanUp sync.Once
}

// WithCache saves the responses in a folder for as long as TMDb says that they are valid. With
// refresh the saved ones are not used, but replaced. An empty folder means no cache.
func WithCache(dir string, refresh bool) Option {
	return func(c *Client) {
		if dir != "" {
			c.cache = &cache{dir: dir, refresh: refresh}
		}
	}
}

// path returns the file for a request. The URL contains the API key, so every key has its own
// files. The hash does not reveal it.
func (c *cache) path(url string) string {
	hash := sha256.Sum256([]byte(url))
	return filepath.Join(c.dir, hex.EncodeToString(hash[:])+cacheSuffix)
}

// load returns the saved response for a URL if it is still valid.
func (c *cache) load(url string) ([]byte, bool) {
	if c == nil || c.refresh {
		return nil, false
	}
	f, err := os.Open(c.path(url))
	if err != nil {
		return nil, false
	}
	defer f.Close()

	if info, err := f.Stat(); err != nil || expired(info, time.Now()) {
		return nil, false
	}
	r, err := gzip.NewReader(f)
	if err != nil {
		return nil, false
	}
	body, err := io.ReadAll(r) // checks the checksum too
	return body, err == nil
}

// save keeps a response. A complete file replaces the old one, so another tmdb never reads a part.
func (c *cache) save(url string, body []byte, header http.Header) {
	valid := lifetime(header)
	if c == nil || valid <= 0 {
		return
	}
	if err := os.MkdirAll(c.dir, 0o700); err != nil {
		return
	}
	c.cleanUp.Do(c.removeExpired)

	var data bytes.Buffer
	w := gzip.NewWriter(&data)
	w.Write(body) // a buffer has no errors
	w.Close()

	f, err := os.CreateTemp(c.dir, cacheTemp) // has the permissions 0600
	if err != nil {
		return
	}
	_, err = f.Write(data.Bytes())
	err = errors.Join(err, f.Close())
	expires := time.Now().Add(valid)
	if err == nil {
		err = os.Chtimes(f.Name(), expires, expires)
	}
	if err == nil {
		err = os.Rename(f.Name(), c.path(url))
	}
	if err != nil {
		os.Remove(f.Name())
	}
}

// removeExpired deletes the responses that are not valid any more, and what a canceled tmdb left.
func (c *cache) removeExpired() {
	entries, err := os.ReadDir(c.dir)
	if err != nil {
		return
	}
	now := time.Now()
	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil || !info.Mode().IsRegular() {
			continue
		}
		isTemp, _ := filepath.Match(cacheTemp, entry.Name())
		if isTemp && now.Sub(info.ModTime()) > time.Hour ||
			strings.HasSuffix(entry.Name(), cacheSuffix) && expired(info, now) {
			os.Remove(filepath.Join(c.dir, entry.Name()))
		}
	}
}

func expired(info os.FileInfo, now time.Time) bool {
	rest := info.ModTime().Sub(now)
	return rest <= 0 || rest > maxLifetime
}

// lifetime returns how long a response is valid, 0 = it must not be saved.
func lifetime(header http.Header) time.Duration {
	seconds := 0
	for _, directive := range strings.Split(strings.ToLower(header.Get("Cache-Control")), ",") {
		name, value, _ := strings.Cut(strings.TrimSpace(directive), "=")
		switch name {
		case "no-store", "no-cache", "private":
			return 0
		case "max-age":
			seconds, _ = strconv.Atoi(value)
		}
	}
	if age, err := strconv.Atoi(header.Get("Age")); err == nil { // the time it was in a proxy
		seconds -= age
	}
	return time.Duration(min(max(seconds, 0), int(maxLifetime/time.Second))) * time.Second
}
