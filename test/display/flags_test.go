package display_test

import (
	"testing"

	"github.com/sebastianneubert/tmdb/internal/display"
	"github.com/spf13/pflag"
)

func TestFlagUsages(t *testing.T) {
	flags := pflag.NewFlagSet("", pflag.ContinueOnError)
	flags.BoolP("verbose", "v", false, "Show   more")
	flags.Bool("include-unrated", true, "Also unrated")
	flags.String("genre", "", "Filter")
	flags.Int("max", 20, "Maximum")

	want := `      --genre string      Filter
      --include-unrated   Also unrated (default true)
      --max int           Maximum (default 20)
  -v, --verbose           Show   more
`
	if got := display.FlagUsages(flags); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}
