package display_test

import (
	"os"
	"strings"
	"testing"

	"github.com/sebastianneubert/tmdb/internal/display"
)

// captureStyled prints a styled line while stdout is a pipe and returns the output.
func captureStyled(t *testing.T) string {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()

	old := os.Stdout
	os.Stdout = w
	defer func() { os.Stdout = old }()

	display.Println(display.HeadingStyle.Render("Heat"))
	display.Printf("%s|%d\n", display.RatingStyle.Render("8.0"), 7)
	w.Close()

	buf := make([]byte, 4096)
	n, err := r.Read(buf)
	if err != nil {
		t.Fatal(err)
	}
	return string(buf[:n])
}

func TestStyledOutputHasNoColorsInPipe(t *testing.T) {
	t.Setenv("CLICOLOR_FORCE", "")
	if got, want := captureStyled(t), "Heat\n8.0|7\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestStyledOutputKeepsColorsWhenForced(t *testing.T) {
	t.Setenv("CLICOLOR_FORCE", "1")
	t.Setenv("NO_COLOR", "")
	t.Setenv("TERM", "xterm-256color")
	if got := captureStyled(t); !strings.Contains(got, "\x1b[") {
		t.Errorf("expected ANSI colors, got %q", got)
	}
}
