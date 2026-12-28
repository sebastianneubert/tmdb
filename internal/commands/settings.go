package commands

import (
	"bufio"
	"cmp"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/x/term"
	"github.com/sebastianneubert/tmdb/internal/config"
	"github.com/sebastianneubert/tmdb/internal/display"
	"github.com/spf13/cobra"
)

var getCmd = &cobra.Command{
	Use:   "get [name]",
	Short: "Show your settings and where they come from.",
	Long: `Display the config file in use and all settings with their value and where it was set: in the
config file, by an environment variable, or the default of tmdb.

With a name it only prints the value, for example for scripts. The API key is never shown
completely.

Examples:
  tmdb config get
  tmdb config get region`,
	Args:              cobra.MaximumNArgs(1),
	ValidArgsFunction: completeSettingNames,
	RunE:              runGet,
}

var setCmd = &cobra.Command{
	Use:   "set <name> <value>",
	Short: "Change a setting in your config file.",
	Long: `Check a value and save it in the config file in use. Everything else in the file stays the same.

It shows the file, the old and the new value, and asks before it saves. With --yes, or if nobody
can answer because the input is not a terminal (pipe, cron), it saves without a question.

The API key is not an argument, because it would end up in the history of your shell: tmdb asks
for it, or reads it from a pipe. An empty language or api-base-url removes the setting, so that the
language of your region or the default is used again.

Examples:
  tmdb config set region BE
  tmdb config set providers "Netflix,Disney Plus"
  tmdb config set language ""
  tmdb config set api-key`,
	Args:              checkSetArgs,
	ValidArgsFunction: completeSettingNames,
	RunE:              runSet,
}

func init() {
	setCmd.Flags().BoolP("yes", "y", false, "Save without asking")
}

// isTerminal tells whether somebody types into a file or reads it. Tests replace it.
var isTerminal = func(f *os.File) bool { return term.IsTerminal(f.Fd()) }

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
	return nil, errors.New("nothing was saved, because the output is redirected and you would not see the question. Use --yes to save without it")
}

func completeSettingNames(_ *cobra.Command, args []string, _ string) ([]string, cobra.ShellCompDirective) {
	var names []string
	if len(args) == 0 {
		for _, s := range config.Settings() {
			names = append(names, s.Name)
		}
	}
	return names, cobra.ShellCompDirectiveNoFileComp
}

func runGet(cmd *cobra.Command, args []string) error {
	if len(args) == 1 {
		s, err := config.FindSetting(args[0])
		if err != nil {
			return err
		}
		value, _, problem := describeSetting(s)
		display.Println(value)
		return errors.Join(fileProblem(config.FindFiles()), problem)
	}

	files := config.FindFiles()
	unusable := fileProblem(files)
	description := "Config file: " + shortPath(files.Path)
	switch {
	case unusable != nil:
		description = "Your config file is not used, see below"
	case files.Path == "":
		description = "No config file, create one with `tmdb config init`"
	}

	var rows []display.SettingRow
	var problems []error
	if unusable != nil {
		problems = append(problems, unusable)
	}
	for _, s := range config.Settings() {
		value, source, problem := describeSetting(s)
		rows = append(rows, display.SettingRow{Name: s.Name, Value: value, Source: source, Wrong: problem != nil})
		if problem != nil {
			problems = append(problems, problem)
		}
	}

	display.PrintListHeader("🔧", "Settings", description)
	display.PrintSettings(rows)
	display.Println()
	for _, problem := range problems {
		display.PrintWarning(problem.Error())
	}
	if files.SkippedLocal != "" {
		display.PrintHint(files.SkippedLocal)
	}
	display.PrintHint("Change one with: tmdb config set region BE")
	return nil
}

// fileProblem returns why the existing config file is not used.
func fileProblem(files config.Located) error {
	if err := config.LoadError(); err != nil {
		return err
	}
	if files.Path == "" && len(files.Problems) > 0 {
		return errors.New(strings.Join(files.Problems, ", "))
	}
	return nil
}

// describeSetting returns the value of a setting, where it was set, and what is wrong with it.
func describeSetting(s config.Setting) (value, source string, problem error) {
	value, from := s.Value()
	_, problem = s.Parse(value)

	switch from {
	case config.FromEnvironment:
		source = "environment variable " + s.Key
	case config.FromFile:
		source = "config file"
	default:
		source = "default"
	}

	switch {
	case s.Name == config.APIKeySetting && value == "":
		return "not set", "", problem
	case s.Name == config.APIKeySetting:
		return maskKey(value), source, problem
	case s.Key == config.LanguageSetting && strings.TrimSpace(value) == "":
		region := config.Get().Region
		if config.CheckRegion(region) != nil {
			return "", "unknown, because the region is wrong", nil
		}
		return config.LanguageForRegion(region), "language of the region", nil
	case s.Key == config.BaseURLSetting && strings.TrimSpace(value) == "":
		return config.DefaultAPIBaseURL, "default", nil
	}
	return value, source, problem
}

// maskKey only leaves the end of the API key, to tell several keys apart.
func maskKey(key string) string {
	const visible = 4
	if len(key) < 4*visible {
		return "****"
	}
	return "****" + key[len(key)-visible:]
}

func checkSetArgs(cmd *cobra.Command, args []string) error {
	if len(args) == 0 {
		return errors.New("name and value are missing, e.g. tmdb config set region BE")
	}
	s, err := config.FindSetting(args[0])
	switch {
	case err != nil:
		return err
	case s.Name == config.APIKeySetting && len(args) > 1:
		return errors.New("the API key must not be an argument, it would end up in the history of your shell. Run `tmdb config set api-key`, it asks for the key")
	case s.Name == config.APIKeySetting:
		return nil
	case len(args) == 1:
		return fmt.Errorf("the value is missing: tmdb config set %s <value>", s.Name)
	case len(args) > 2:
		return fmt.Errorf("too many values, use quotes: tmdb config set %s %q", s.Name, strings.Join(args[1:], " "))
	}
	return nil
}

func runSet(cmd *cobra.Command, args []string) error {
	s, err := config.FindSetting(args[0])
	if err != nil {
		return err
	}

	files := config.FindFiles()
	path := files.Path
	if path == "" {
		if err := fileProblem(files); err != nil {
			return fmt.Errorf("nothing was saved: %w", err)
		}
		if files.SkippedLocal != "" {
			return fmt.Errorf("there is no config file that can be changed, create one with `tmdb config init` (%s)", files.SkippedLocal)
		}
		return errors.New("there is no config file that can be changed, create one with `tmdb config init`")
	}

	// where the change is shown: together with the question, if there is one
	changes := os.Stdout
	yes, _ := cmd.Flags().GetBool("yes")
	question, err := questionOutput(cmd.InOrStdin())
	if err != nil && !yes {
		return err
	}
	ask := question != nil && !yes
	if ask {
		changes = question
	}

	var value string
	if s.Name == config.APIKeySetting {
		if value, err = readAPIKey(cmd.InOrStdin(), cmp.Or(question, os.Stderr)); err != nil {
			return err
		}
	} else {
		value = args[1]
	}
	if value, err = s.Parse(strings.TrimSpace(value)); err != nil {
		return err
	}
	old, found, err := config.SavedValue(path, s)
	if err != nil {
		return err
	}

	out := display.Writer(changes)
	fmt.Fprintln(out, "Config file: "+shortPath(path))
	if s.InEnvironment() {
		fmt.Fprintln(out, display.Warning("The environment variable "+s.Key+" is set and overrides the config file"))
	}
	if old == value && (found || value == "") {
		fmt.Fprintln(out, "Nothing to change, "+s.Name+" is already "+savedText(s, value))
		return nil
	}
	oldText := "not set"
	if found {
		oldText = savedText(s, old)
	}
	fmt.Fprintf(out, "%s: %s → %s\n", s.Name, oldText, savedText(s, value))

	if ask {
		save, err := config.Confirm(bufio.NewReader(cmd.InOrStdin()), out, "Save?", true)
		if err != nil {
			return errors.New("nothing was saved, the question was not answered")
		}
		if !save {
			fmt.Fprintln(out, "Nothing changed.")
			return nil
		}
	}

	if err := config.SaveSetting(path, s, value); err != nil {
		return err
	}
	display.PrintSuccess("Saved")
	return nil
}

// savedText describes a value of the config file. The API key is masked.
func savedText(s config.Setting, value string) string {
	switch {
	case value == "" && s.Key == config.LanguageSetting:
		return "(language of the region)"
	case value == "" && s.Key == config.BaseURLSetting:
		return "(default)"
	case value == "":
		return "(empty)"
	case s.Name == config.APIKeySetting:
		return maskKey(value)
	}
	return value
}

// readAPIKey asks for the API key without showing it, or reads it from a pipe.
func readAPIKey(in io.Reader, out io.Writer) (string, error) {
	if f, ok := in.(*os.File); ok && isTerminal(f) {
		fmt.Fprint(out, "API key (https://www.themoviedb.org/settings/api): ")
		key, err := term.ReadPassword(f.Fd())
		fmt.Fprintln(out)
		if err != nil {
			return "", fmt.Errorf("reading the API key: %w", err)
		}
		return string(key), nil
	}

	key, err := bufio.NewReader(in).ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return "", fmt.Errorf("reading the API key: %w", err)
	}
	return key, nil
}

// shortPath replaces the home folder with ~.
func shortPath(path string) string {
	home, err := os.UserHomeDir()
	if err != nil {
		return path
	}
	if rest, ok := strings.CutPrefix(path, home+string(filepath.Separator)); ok {
		return filepath.Join("~", rest)
	}
	return path
}
