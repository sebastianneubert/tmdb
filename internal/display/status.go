package display

import (
	"fmt"
	"os"

	"github.com/sebastianneubert/tmdb/internal/config"
)

// maxStatusWidth keeps the message on one line, because only one line can be removed again.
const maxStatusWidth = 60

var statusShown bool

// Status shows a short progress message that disappears with the next output of Println or
// Printf. It goes to stderr and only to a terminal, so it never ends up in a file or pipe.
func Status(format string, a ...any) {
	if !statusSupported() {
		return
	}
	fmt.Fprint(os.Stderr, "\r\x1b[K"+fitWidth(fmt.Sprintf(format, a...), maxStatusWidth))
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
	if config.Get().DEBUG {
		return false // would get mixed up with the debug output on stderr
	}
	info, err := os.Stderr.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0 && os.Getenv("TERM") != "dumb"
}
