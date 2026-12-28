package display

import (
	"fmt"
	"io"
	"os"

	"github.com/charmbracelet/colorprofile"
)

// Styles always render with full colors. The writer below reduces them to what the terminal
// supports and removes them if stdout is not a terminal (pipe, file), so text rendered with
// a style must be printed with Println or Printf of this package instead of fmt.
var (
	styledFile   *os.File
	styledWriter io.Writer
)

// stdout returns the color-aware writer for the current os.Stdout. The terminal is only
// inspected again if os.Stdout was replaced, as the tests do.
func stdout() io.Writer {
	if styledWriter == nil || styledFile != os.Stdout {
		styledFile = os.Stdout
		styledWriter = colorprofile.NewWriter(os.Stdout, os.Environ())
	}
	return styledWriter
}

// Writer returns a color-aware writer for text with styles that does not belong on stdout.
func Writer(f *os.File) io.Writer { return colorprofile.NewWriter(f, os.Environ()) }

// Println is fmt.Println for text that contains styles.
func Println(a ...any) {
	ClearStatus()
	fmt.Fprintln(stdout(), a...)
}

// Printf is fmt.Printf for text that contains styles.
func Printf(format string, a ...any) {
	ClearStatus()
	fmt.Fprintf(stdout(), format, a...)
}
