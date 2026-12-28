package commands

import "github.com/spf13/pflag"

// SetClientFactory replaces the API client factory and returns a function that restores
// the previous one. It exists so tests can inject a fake client.
func SetClientFactory(f func(apiKey string, timeout int) (Client, error)) (restore func()) {
	old := newClient
	newClient = f
	return func() { newClient = old }
}

// SetInteractive lets the commands ask questions, or not, and returns a function that restores the
// previous behavior. It exists because tests do not run in a terminal.
func SetInteractive(interactive bool) (restore func()) {
	old := isInteractive
	isInteractive = func() bool { return interactive }
	return func() { isInteractive = old }
}

// RunCommand runs a single command (e.g. "top", "--min-rating", "8") the way the CLI would
// and returns the error the CLI would print,
// but without loading config files: the caller controls config.AppConfig. Flags are reset
// to their defaults first, because the commands keep their flag values in package variables.
// It is meant for tests.
func RunCommand(args []string) error {
	cmd, rest, err := rootCmd.Find(args)
	if err != nil {
		return err
	}
	reset := func(f *pflag.Flag) {
		_ = f.Value.Set(f.DefValue)
		f.Changed = false
	}
	cmd.Flags().VisitAll(reset)
	rootCmd.PersistentFlags().VisitAll(reset)
	if err := cmd.ParseFlags(rest); err != nil {
		return err
	}
	if cmd.Args != nil {
		if err := cmd.Args(cmd, cmd.Flags().Args()); err != nil {
			return err
		}
	}
	if err := rootCmd.PersistentPreRunE(cmd, cmd.Flags().Args()); err != nil {
		return err
	}
	if cmd.RunE != nil {
		return cmd.RunE(cmd, cmd.Flags().Args())
	}
	cmd.Run(cmd, cmd.Flags().Args())
	return nil
}
