package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/sebastianneubert/tmdb/internal/api"
)

func newClientFor(t *testing.T, handler http.HandlerFunc) *api.Client {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	c, err := api.NewClient("k", 5, api.WithBaseURL(srv.URL))
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestTooManyRequestsAreRepeated(t *testing.T) {
	for name, tt := range map[string]struct {
		failures   int
		retryAfter string
		requests   int
		ok         bool
		atLeast    time.Duration
	}{
		"once, own delay":   {1, "", 2, true, 500 * time.Millisecond},
		"once, given delay": {1, "1", 2, true, time.Second},
		"three times":       {3, "0", 4, true, 0},
		"always":            {99, "0", 4, false, 0},
		"wait too long":     {1, "11", 1, false, 0},
		"date":              {1, "date+2s", 2, true, 2 * time.Second},
		"date in the past":  {1, "date-60s", 2, true, 0},
		"date too late":     {1, "date+60s", 1, false, 0},
		"wrong number":      {1, "-5", 2, true, 500 * time.Millisecond},
		"wrong text":        {1, "soon", 2, true, 500 * time.Millisecond},
		"huge number":       {1, "9223372036854775807", 1, false, 0},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			requests := 0
			c := newClientFor(t, func(w http.ResponseWriter, _ *http.Request) {
				requests++
				if requests <= tt.failures {
					value := tt.retryAfter
					if offset, isDate := strings.CutPrefix(value, "date"); isDate {
						// the clock of the server is an hour ahead
						now := time.Now().Add(time.Hour)
						d, _ := time.ParseDuration(offset)
						w.Header().Set("Date", now.UTC().Format(http.TimeFormat))
						value = now.Add(d).UTC().Format(http.TimeFormat)
					}
					if value != "" {
						w.Header().Set("Retry-After", value)
					}
					w.WriteHeader(http.StatusTooManyRequests)
					return
				}
				w.Write([]byte(`{"genres":[]}`))
			})
			start := time.Now()
			if _, err := c.GetGenres("en"); (err == nil) != tt.ok {
				t.Errorf("error = %v", err)
			}
			if requests != tt.requests {
				t.Errorf("%d requests, want %d", requests, tt.requests)
			}
			if took := time.Since(start); took < tt.atLeast {
				t.Errorf("took %v, want at least %v", took, tt.atLeast)
			}
		})
	}
}

func TestOtherErrorsAreNotRepeated(t *testing.T) {
	requests := 0
	c := newClientFor(t, func(w http.ResponseWriter, _ *http.Request) {
		requests++
		w.WriteHeader(http.StatusInternalServerError)
	})
	if _, err := c.GetGenres("en"); err == nil || requests != 1 {
		t.Errorf("%d requests, error %v", requests, err)
	}
}

func TestRequestsAreNotTooFast(t *testing.T) {
	var mu sync.Mutex
	var times []time.Time
	c := newClientFor(t, func(w http.ResponseWriter, _ *http.Request) {
		mu.Lock()
		times = append(times, time.Now())
		mu.Unlock()
		w.Write([]byte(`{"genres":[]}`))
	})
	start := time.Now()
	var wg sync.WaitGroup
	for range 21 {
		wg.Go(func() { c.GetGenres("en") })
	}
	wg.Wait()
	if took := time.Since(start); took < 500*time.Millisecond { // 20 breaks of 25 ms
		t.Errorf("%d requests in %v, that is more than 40 per second", len(times), took)
	}
}

// The first response stops all requests that wait for their turn.
func TestTooManyRequestsHoldsBackTheOthers(t *testing.T) {
	var mu sync.Mutex
	var begin time.Time
	var times []time.Duration // since the first request
	c := newClientFor(t, func(w http.ResponseWriter, _ *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		if begin.IsZero() {
			begin = time.Now()
			w.Header().Set("Retry-After", "2")
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		times = append(times, time.Since(begin))
		w.Write([]byte(`{"genres":[]}`))
	})

	var wg sync.WaitGroup
	for range 40 { // without the pause they take a second
		wg.Go(func() {
			if _, err := c.GetGenres("en"); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	if len(times) != 40 {
		t.Errorf("%d successful requests, want 40", len(times))
	}
	for _, at := range times { // some can start before the client knows the response
		if at > 300*time.Millisecond && at < 1900*time.Millisecond {
			t.Errorf("a request started after %v, during the pause of 2 s", at)
		}
	}
}

// The first page is requested alone, the others at the same time. The results keep their order.
func TestSearchLoadsPagesInParallel(t *testing.T) {
	for name, tt := range map[string]struct{ total, want int }{"few": {3, 3}, "one": {1, 1}, "limit": {500, 20}} {
		t.Run(name, func(t *testing.T) {
			var mu sync.Mutex
			running, most := 0, 0
			c := newClientFor(t, func(w http.ResponseWriter, r *http.Request) {
				mu.Lock()
				running++
				most = max(most, running)
				mu.Unlock()
				page, _ := strconv.Atoi(r.URL.Query().Get("page"))
				page = max(page, 1)
				time.Sleep(time.Duration(200-5*page) * time.Millisecond) // later pages are faster
				json.NewEncoder(w).Encode(map[string]any{"page": page, "total_pages": tt.total, "results": []any{map[string]any{"id": page}}})
				mu.Lock()
				running--
				mu.Unlock()
			})
			resp, err := c.SearchMovie("x", "de", "DE")
			if err != nil {
				t.Fatal(err)
			}
			got, want := "", ""
			for _, m := range resp.Results {
				got += fmt.Sprint(m.ID, " ")
			}
			for i := range tt.want {
				want += fmt.Sprint(i+1, " ")
			}
			if got != want {
				t.Errorf("pages %s, want %s", got, want)
			}
			if limit := min(8, max(1, tt.want-1)); most > limit || (tt.want > 1 && most < 2) {
				t.Errorf("%d requests at the same time, want 2 to %d", most, limit)
			}
		})
	}
}

func TestSearchFailsIfAPageFails(t *testing.T) {
	c := newClientFor(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("page") == "3" {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.Write([]byte(`{"total_pages":5,"results":[{"id":1}]}`))
	})
	if _, err := c.SearchMovie("x", "de", "DE"); err == nil {
		t.Error("SearchMovie: expected an error")
	}
	if _, err := c.SearchActor("x", "de"); err == nil {
		t.Error("SearchActor: expected an error")
	}
}
