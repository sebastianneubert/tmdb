package display

import (
	"fmt"
	"os"
)

var statusShown bool

// Status shows a short progress message that disappears with the next output of Println or
// Printf. It goes to stderr and only to a terminal, so it never ends up in a file or pipe.
func Status(format string, a ...any) {
	if !statusSupported() {
		return
	}
	fmt.Fprintf(os.Stderr, "\r\x1b[K"+format, a...)
	statusShown = true
}

// ClearStatus removes the progress message, if there is one.
func ClearStatus() {
	if statusShown {
		fmt.Fprint(os.Stderr, "\r\x1b[K")
		statusShown = false
	}
}

func statusSupported() bool {
	info, err := os.Stderr.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0 && os.Getenv("TERM") != "dumb"
}
