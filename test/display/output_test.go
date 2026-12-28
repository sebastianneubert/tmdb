package display_test

import (
	"bytes"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/sebastianneubert/tmdb/internal/display"
)

// captureOutput captures stdout during a function call
func captureOutput(f func()) string {
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	f()

	w.Close()
	os.Stdout = old

	var buf bytes.Buffer
	io.Copy(&buf, r)
	return buf.String()
}

func TestPrintHeader(t *testing.T) {
	info := display.SearchInfo{
		Icon: "🔍", Title: "Matrix", MinRating: 7.5, MinVotes: 500, Region: "us", Providers: "Netflix,Disney Plus",
	}
	output := captureOutput(func() { display.PrintHeader(info) })
	if want := "\n🔍 Matrix\n   ★ 7.5+ · 500+ votes · US · Netflix, Disney Plus\n\n"; output != want {
		t.Errorf("got %q, want %q", output, want)
	}

	info.Genre, info.MaxAge, info.IncludeUnrated = "Drama", 12, true
	output = captureOutput(func() { display.PrintHeader(info) })
	if want := "500+ votes · Drama · up to age 12 or unrated · US"; !strings.Contains(output, want) {
		t.Errorf("expected %q in %q", want, output)
	}
}

func TestPrintResult(t *testing.T) {
	tests := []struct {
		found, checked int
		want           string
	}{
		{0, 7, "✗ No matches in 7 movies\n"},
		{0, 1, "✗ No matches in 1 movie\n"},
		{1, 7, "✓ 1 match in 7 movies\n"},
		{3, 20, "✓ 3 matches in 20 movies\n"},
		{5, 0, "✓ 5 matches\n"}, // number of checked movies not known
		{0, 0, "✗ No matches\n"},
	}
	for _, tt := range tests {
		got := captureOutput(func() { display.PrintResult(tt.found, tt.checked, "movies") })
		if got != tt.want {
			t.Errorf("PrintResult(%d, %d): got %q, want %q", tt.found, tt.checked, got, tt.want)
		}
	}
}

func TestDisplayMovieCard(t *testing.T) {
	output := captureOutput(func() {
		display.DisplayMovie(display.MovieDisplay{
			Number: 1, Title: "Der Pate", OriginalTitle: "The Godfather", Year: "(1972)", Rating: 8.7, Votes: 21000,
			Providers: []string{"Netflix", "WOW"}, Genres: []string{"Drama", "Krimi"}, Character: "Michael",
			TmdbID: 238, ImdbID: "tt0068646", Overview: "Text",
		})
	})
	want := ` 1 Der Pate The Godfather (1972)
   ★ 8.7 · 21000 votes · Drama, Krimi
   as Michael
   ▶ Netflix, WOW
   Text
   https://www.themoviedb.org/movie/238  https://www.imdb.com/title/tt0068646

`
	if output != want {
		t.Errorf("got:\n%s\nwant:\n%s", output, want)
	}
}

func TestDisplayMovieShowsAgeRatingOnlyWhenAvailable(t *testing.T) {
	movie := display.MovieDisplay{
		Number:    1,
		Title:     "Test Movie",
		Rating:    8.0,
		Votes:     1000,
		Providers: []string{"Netflix"},
		TmdbID:    1,
	}

	t.Run("without age rating no age line is printed", func(t *testing.T) {
		output := captureOutput(func() { display.DisplayMovie(movie) })
		if strings.Contains(output, "age ") {
			t.Errorf("output should not contain an age line, got:\n%s", output)
		}
	})

	t.Run("with age rating the age is printed", func(t *testing.T) {
		movie.AgeRating = "12+"
		output := captureOutput(func() { display.DisplayMovie(movie) })
		if !strings.Contains(output, "age 12+") {
			t.Errorf("output should contain the age rating, got:\n%s", output)
		}
	})
}

func TestDisplayMovieTruncatesLongOverview(t *testing.T) {
	long := strings.Repeat("word ", 40) // 200 characters
	output := captureOutput(func() {
		display.DisplayMovie(display.MovieDisplay{Number: 1, Title: "T", Overview: long, TmdbID: 1})
	})
	if !strings.Contains(output, "...") {
		t.Errorf("long overview should be cut with an ellipsis:\n%s", output)
	}
	if strings.Contains(output, long) {
		t.Error("the full overview must not be printed")
	}

	short := "A short overview."
	output = captureOutput(func() {
		display.DisplayMovie(display.MovieDisplay{Number: 1, Title: "T", Overview: short, TmdbID: 1})
	})
	if !strings.Contains(output, short) || strings.Contains(output, short+"...") {
		t.Errorf("short overview should stay untouched:\n%s", output)
	}
}

func TestDisplayMovieTruncationKeepsUmlautsIntact(t *testing.T) {
	overview := strings.Repeat("ü", 150)
	output := captureOutput(func() {
		display.DisplayMovie(display.MovieDisplay{Number: 1, Title: "T", Overview: overview, TmdbID: 1})
	})
	if want := "   " + strings.Repeat("ü", 100) + "...\n"; !strings.Contains(output, want) {
		t.Errorf("expected 100 intact characters:\n%q", output)
	}
}

func TestDisplayMovieKeepsOverviewOnOneLine(t *testing.T) {
	output := captureOutput(func() {
		display.DisplayMovie(display.MovieDisplay{Number: 1, Title: "T", Overview: "First.\r\n\r\nSecond.", TmdbID: 1})
	})
	if !strings.Contains(output, "   First. Second.\n") {
		t.Errorf("line breaks should be replaced:\n%q", output)
	}
}

func TestPrintHeaderDoesNotRoundTheMinimumRating(t *testing.T) {
	for rating, want := range map[float64]string{7: "★ 7.0+", 7.5: "★ 7.5+", 7.55: "★ 7.55+"} {
		output := captureOutput(func() { display.PrintHeader(display.SearchInfo{MinRating: rating}) })
		if !strings.Contains(output, want) {
			t.Errorf("%v: expected %q in %q", rating, want, output)
		}
	}
}
