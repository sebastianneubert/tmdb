package display_test

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/sebastianneubert/tmdb/internal/display"
)

func TestPrintHiddenMoviesAlignsColumns(t *testing.T) {
	out := captureOutput(func() {
		display.PrintHiddenMovies([]display.HiddenMovie{
			{Title: "Über (2001)", Rating: 7.1, Votes: 5, Reasons: []string{"a"}, Watch: "X"},
			{Title: "千と千尋の神隠し (2001)", Rating: 10, Votes: 123456, Reasons: []string{"a", "b"}, Watch: "X"},
			{Title: strings.Repeat("ü", 60), Rating: 1, Votes: 1, Reasons: []string{"a"}, Watch: "X"},
		}, 0)
	})

	lines := strings.Split(strings.Trim(out, "\n"), "\n")
	if len(lines) != 3 {
		t.Fatalf("expected one line per movie:\n%s", out)
	}
	for _, sep := range []string{"✗", "→"} {
		want := lipgloss.Width(strings.SplitN(lines[0], sep, 2)[0])
		for _, l := range lines {
			if got := lipgloss.Width(strings.SplitN(l, sep, 2)[0]); got != want {
				t.Errorf("%s in column %d, want %d:\n%s", sep, got, want, out)
			}
		}
	}
	if !strings.Contains(lines[2], "ü…") {
		t.Errorf("long titles should be shortened: %q", lines[2])
	}
}
