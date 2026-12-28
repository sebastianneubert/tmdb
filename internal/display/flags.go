package display

import (
	"regexp"
	"strings"

	"github.com/spf13/pflag"
)

// flagLine splits a line of pflag's help into the flag and its description.
var flagLine = regexp.MustCompile(`^( +-.*?) {3,}(.*)$`)

// FlagUsages returns the help for flags like pflag does, but shows a switch as "--verbose" instead
// of "--verbose[=true|false]".
func FlagUsages(flags *pflag.FlagSet) string {
	lines := strings.Split(strings.ReplaceAll(flags.FlagUsages(), "[=true|false]", ""), "\n")

	width := 0
	for _, line := range lines {
		if m := flagLine.FindStringSubmatch(line); m != nil {
			width = max(width, len(m[1]))
		}
	}
	for i, line := range lines {
		if m := flagLine.FindStringSubmatch(line); m != nil {
			lines[i] = padRight(m[1], width) + "   " + m[2]
		}
	}
	return strings.Join(lines, "\n")
}
