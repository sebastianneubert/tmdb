package api_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/sebastianneubert/tmdb/internal/api"
)

// fake is a tiny TMDb stand-in: it serves canned JSON per path and records requests.
type fake struct {
	mu     sync.Mutex
	routes map[string]string // path -> JSON body
	calls  []*http.Request
	srv    *httptest.Server
}

func newFake(t *testing.T, routes map[string]string) (*fake, *api.Client) {
	t.Helper()
	f := &fake{routes: routes}
	f.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		f.calls = append(f.calls, r)
		f.mu.Unlock()
		body, ok := f.routes[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Write([]byte(body))
	}))
	t.Cleanup(f.srv.Close)
	c, err := api.NewClient("k", 5, api.WithBaseURL(f.srv.URL))
	if err != nil {
		t.Fatal(err)
	}
	return f, c
}

func (f *fake) lastQuery(key string) string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.calls[len(f.calls)-1].URL.Query().Get(key)
}

func TestNewClientRequiresKey(t *testing.T) {
	if _, err := api.NewClient("", 5); err == nil {
		t.Fatal("expected error for empty key")
	}
}

func TestMovieListEndpoints(t *testing.T) {
	list := `{"page":2,"results":[{"id":1,"title":"A","vote_average":8.1,"vote_count":5000}],"total_pages":3,"total_results":50}`
	f, c := newFake(t, map[string]string{
		"/movie/top_rated": list,
		"/movie/popular":   list,
		"/discover/movie":  list,
	})

	r, err := c.GetTopRatedMovies(2, "de-DE")
	if err != nil || len(r.Results) != 1 || r.Results[0].Title != "A" || r.Page != 2 {
		t.Fatalf("top rated: %+v %v", r, err)
	}
	if f.lastQuery("page") != "2" || f.lastQuery("language") != "de-DE" {
		t.Error("top rated params not sent")
	}

	if _, err := c.GetPopularMovies(1, "en-US"); err != nil {
		t.Fatal(err)
	}

	if _, err := c.GetTopRatedMoviesByYear(1, "en-US", 1999, 500); err != nil {
		t.Fatal(err)
	}
	if f.lastQuery("primary_release_year") != "1999" ||
		f.lastQuery("vote_count.gte") != "500" ||
		f.lastQuery("sort_by") != "vote_average.desc" {
		t.Error("discover params not sent")
	}
}

func TestMovieBundleNeedsOneRequest(t *testing.T) {
	f, c := newFake(t, map[string]string{"/movie/7": `{
		"id":7, "title":"Titel", "original_title":"Titre",
		"watch/providers":{"results":{"DE":{"flatrate":[{"provider_name":"Netflix"}]}}},
		"external_ids":{"imdb_id":"tt0000007"},
		"release_dates":{"results":[{"iso_3166_1":"DE","release_dates":[{"certification":"12","type":3}]}]},
		"translations":{"translations":[{"iso_3166_1":"US","iso_639_1":"en","data":{"title":"Title"}}]}
	}`})

	b, err := c.GetMovieBundle(7, "de-DE")
	if err != nil {
		t.Fatal(err)
	}
	if b.ID != 7 || b.Title != "Titel" || b.OriginalTitle != "Titre" || b.EnglishTitle() != "Title" {
		t.Errorf("titles: %+v", b)
	}
	if p := b.WatchProviders.Results["DE"].Flatrate; len(p) != 1 || p[0].ProviderName != "Netflix" {
		t.Errorf("providers: %+v", b.WatchProviders)
	}
	if b.ExternalIDs.ImdbID != "tt0000007" {
		t.Errorf("external ids: %+v", b.ExternalIDs)
	}
	if r := b.ReleaseDates.Results; len(r) != 1 || r[0].ReleaseDates[0].Certification != "12" {
		t.Errorf("release dates: %+v", b.ReleaseDates)
	}

	if len(f.calls) != 1 {
		t.Errorf("expected a single request, got %d", len(f.calls))
	}
	if got := f.lastQuery("language"); got != "de-DE" {
		t.Errorf("language = %q", got)
	}
	if got := f.lastQuery("append_to_response"); got != "watch/providers,external_ids,release_dates,translations" {
		t.Errorf("append_to_response = %q", got)
	}
}

func TestMovieDetailEndpoints(t *testing.T) {
	_, c := newFake(t, map[string]string{
		"/movie/7":          `{"id":7,"title":"Titel","genres":[{"id":1,"name":"Drama"}]}`,
		"/genre/movie/list": `{"genres":[{"id":1,"name":"Drama"}]}`,
	})

	m, err := c.GetMovieDetails(7, "en-US")
	if err != nil || m.ID != 7 || len(m.Genres) != 1 {
		t.Fatalf("details: %+v %v", m, err)
	}

	g, err := c.GetGenres("en-US")
	if err != nil || len(g.Genres) != 1 {
		t.Fatalf("genres: %+v %v", g, err)
	}
}

func TestEndpointErrorsArePropagated(t *testing.T) {
	_, c := newFake(t, map[string]string{}) // everything is 404

	checks := map[string]func() error{
		"top":          func() error { _, e := c.GetTopRatedMovies(1, "en"); return e },
		"popular":      func() error { _, e := c.GetPopularMovies(1, "en"); return e },
		"byYear":       func() error { _, e := c.GetTopRatedMoviesByYear(1, "en", 2000, 1); return e },
		"bundle":       func() error { _, e := c.GetMovieBundle(1, "en"); return e },
		"details":      func() error { _, e := c.GetMovieDetails(1, "en"); return e },
		"genres":       func() error { _, e := c.GetGenres("en"); return e },
		"search":       func() error { _, e := c.SearchMovie("x", "en", "DE"); return e },
		"providerList": func() error { _, e := c.GetWatchProviderList("DE"); return e },
		"topShows":     func() error { _, e := c.GetTopRatedShows(1, "en"); return e },
		"showBundle":   func() error { _, e := c.GetShowBundle(1, "en"); return e },
		"searchActor":  func() error { _, e := c.SearchActor("x", "en"); return e },
		"credits":      func() error { _, e := c.GetActorCredits(1, "en"); return e },
		"popActors":    func() error { _, e := c.GetPopularActors("en", 1); return e },
	}
	for name, fn := range checks {
		if err := fn(); err == nil {
			t.Errorf("%s: expected error on 404", name)
		}
	}
}

func TestInvalidJSONIsError(t *testing.T) {
	_, c := newFake(t, map[string]string{"/movie/popular": `not json`})
	if _, err := c.GetPopularMovies(1, "en"); err == nil {
		t.Fatal("expected decode error")
	}
}

func TestSearchMoviePaginatesAndCapsAtTwentyPages(t *testing.T) {
	f, c := newFake(t, map[string]string{
		"/search/movie": `{"page":1,"results":[{"id":1,"title":"X"}],"total_pages":99,"total_results":99}`,
	})
	r, err := c.SearchMovie("x", "en-US", "DE")
	if err != nil {
		t.Fatal(err)
	}
	if len(f.calls) != 20 || len(r.Results) != 20 {
		t.Errorf("calls=%d results=%d, want 20/20", len(f.calls), len(r.Results))
	}
	if f.calls[0].URL.Query().Get("region") != "DE" || f.calls[0].URL.Query().Get("query") != "x" {
		t.Error("search params missing")
	}
}

func TestSearchMovieSinglePage(t *testing.T) {
	f, c := newFake(t, map[string]string{
		"/search/movie": `{"page":1,"results":[{"id":1}],"total_pages":1,"total_results":1}`,
	})
	r, err := c.SearchMovie("x", "en", "DE")
	if err != nil || len(r.Results) != 1 || len(f.calls) != 1 {
		t.Fatalf("results=%v calls=%d err=%v", r, len(f.calls), err)
	}
}

func TestProviderList(t *testing.T) {
	f, c := newFake(t, map[string]string{
		"/watch/providers/movie": `{"results":[{"provider_id":8,"provider_name":"Netflix","display_priority":1}]}`,
	})
	r, err := c.GetWatchProviderList("DE")
	if err != nil || len(r.Results) != 1 || r.Results[0].ID != 8 {
		t.Fatalf("%+v %v", r, err)
	}
	if f.lastQuery("watch_region") != "DE" {
		t.Error("watch_region not sent")
	}
}

func TestShowEndpoints(t *testing.T) {
	f, c := newFake(t, map[string]string{
		"/tv/top_rated": `{"page":1,"results":[{"id":3,"name":"Serie","first_air_date":"2020-01-01"}],"total_pages":1}`,
		"/tv/3": `{
			"id":3, "name":"Serie", "original_name":"Série",
			"watch/providers":{"results":{"DE":{"flatrate":[{"provider_name":"Wow"}]}}},
			"external_ids":{"imdb_id":"tt3","tvdb_id":33},
			"translations":{"translations":[{"iso_3166_1":"US","iso_639_1":"en","data":{"name":"Series"}}]}
		}`,
	})

	r, err := c.GetTopRatedShows(1, "de-DE")
	if err != nil || r.Results[0].GetYear() != "(2020)" {
		t.Fatalf("top shows: %+v %v", r, err)
	}

	b, err := c.GetShowBundle(3, "de-DE")
	if err != nil {
		t.Fatal(err)
	}
	if b.ID != 3 || b.Name != "Serie" || b.OriginalName != "Série" || b.EnglishTitle() != "Series" {
		t.Errorf("titles: %+v", b)
	}
	if p := b.WatchProviders.Results["DE"].Flatrate; len(p) != 1 || p[0].ProviderName != "Wow" {
		t.Errorf("providers: %+v", b.WatchProviders)
	}
	if b.ExternalIDs.ImdbID != "tt3" || b.ExternalIDs.TvdbID != 33 {
		t.Errorf("external ids: %+v", b.ExternalIDs)
	}
	if len(f.calls) != 2 {
		t.Errorf("expected one request for the list and one for the show, got %d", len(f.calls))
	}
	if got := f.lastQuery("append_to_response"); got != "watch/providers,external_ids,translations" {
		t.Errorf("append_to_response = %q", got)
	}
	if got := f.lastQuery("language"); got != "de-DE" {
		t.Errorf("language = %q", got)
	}
}

func TestActorEndpoints(t *testing.T) {
	f, c := newFake(t, map[string]string{
		"/search/person":          `{"page":1,"results":[{"id":5,"name":"Jane"}],"total_pages":9,"total_results":9}`,
		"/person/5/movie_credits": `{"id":5,"cast":[{"id":1,"title":"A","character":"Bob"}]}`,
		"/person/popular":         `{"page":4,"results":[{"id":5,"name":"Jane"}],"total_pages":10}`,
	})

	r, err := c.SearchActor("jane", "en-US")
	if err != nil {
		t.Fatal(err)
	}
	// capped at 5 pages
	if len(f.calls) != 5 || len(r.Results) != 5 {
		t.Errorf("calls=%d results=%d, want 5/5", len(f.calls), len(r.Results))
	}

	cr, err := c.GetActorCredits(5, "en-US")
	if err != nil || cr.Cast[0].Character != "Bob" {
		t.Fatalf("credits: %+v %v", cr, err)
	}

	pop, err := c.GetPopularActors("en-US", 4)
	if err != nil || pop.Page != 4 {
		t.Fatalf("popular: %+v %v", pop, err)
	}
	if got := f.lastQuery("page"); got != fmt.Sprint(4) {
		t.Errorf("page = %q", got)
	}
}
