package commands

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/charmbracelet/x/term"
	"github.com/sebastianneubert/tmdb/internal/config"
	"github.com/sebastianneubert/tmdb/internal/display"
	"github.com/spf13/cobra"
)

// isTerminal tells whether somebody types into a file or reads it. Tests replace it.
var isTerminal = func(f *os.File) bool { return term.IsTerminal(f.Fd()) }

func addYesFlag(cmd *cobra.Command, usage string) {
	cmd.Flags().BoolP("yes", "y", false, usage)
}

// changeOutput returns where a command with --yes shows what it is going to change, and whether it
// has to ask first. If so, both are shown at the same place.
func changeOutput(cmd *cobra.Command) (out io.Writer, ask bool, err error) {
	if yes, _ := cmd.Flags().GetBool("yes"); yes {
		return display.Writer(os.Stdout), false, nil
	}
	question, err := questionOutput(cmd.InOrStdin())
	if err != nil {
		return nil, false, err
	}
	if question == nil {
		return display.Writer(os.Stdout), false, nil
	}
	return display.Writer(question), true, nil
}

// questionOutput returns where a question can be seen, or nil if there is nobody to answer it. Only
// the input decides that: with a redirected output, like in `tmdb config set region BE > log`, the
// question is shown on the other one. It is an error if both are redirected.
func questionOutput(in io.Reader) (*os.File, error) {
	if f, ok := in.(*os.File); !ok || !isTerminal(f) {
		return nil, nil
	}
	for _, out := range []*os.File{os.Stderr, os.Stdout} {
		if isTerminal(out) {
			return out, nil
		}
	}
	return nil, errors.New("nothing was changed, because the output is redirected and you would not see the question. Use --yes to continue without it")
}

// confirmChange asks a question. Enter means yes.
func confirmChange(cmd *cobra.Command, out io.Writer, question string) (bool, error) {
	yes, err := config.Confirm(bufio.NewReader(cmd.InOrStdin()), out, question, true)
	if err != nil {
		return false, errors.New("nothing was changed, the question was not answered")
	}
	if !yes {
		fmt.Fprintln(out, "Nothing changed.")
	}
	return yes, nil
}
