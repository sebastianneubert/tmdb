package commands

import (
	"errors"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sebastianneubert/tmdb/internal/config"
	"github.com/sebastianneubert/tmdb/internal/models"
)

func regionsFixture() *fakeClient {
	return &fakeClient{regionList: []models.Region{
		{Code: "GB", Name: "United Kingdom"}, {Code: "DE", Name: "Germany"}, {Code: "BE", Name: "Belgium"},
		{Code: "DZ", Name: "Algeria"}, // sorted by name, not by code
	}}
}

func TestRegionsListsTheLanguageAndMarksTheRegionInUse(t *testing.T) {
	out := run(t, regionsFixture(), "config", "regions")
	want := "   DZ  Algeria         ar\n   BE  Belgium         nl\n ✓ DE  Germany         de\n   GB  United Kingdom  en\n"
	if !strings.Contains(out, want) {
		t.Errorf("rows missing or in the wrong order, want\n%sgot\n%s", want, out)
	}
	for _, text := range []string{"4 regions", "In use: DE"} {
		if !strings.Contains(out, text) {
			t.Errorf("%q is missing:\n%s", text, out)
		}
	}
	if strings.Contains(out, "TMDB_LANGUAGE") {
		t.Errorf("TMDB_LANGUAGE is not set:\n%s", out)
	}
}

func TestRegionsReportsSettings(t *testing.T) {
	for want, cfg := range map[string]config.Config{
		"In use: BE":                                  {Region: "be"},
		`Your REGION "Germany" is not a country`:      {Region: "Germany"},
		"no streaming providers for your REGION KN":   {Region: "KN"},
		"Your TMDB_LANGUAGE=fr replaces the language": {Region: "DE", Language: "fr"},
	} {
		out, err := runCmdWith(t, cfg, regionsFixture(), "config", "regions")
		if err != nil || !strings.Contains(out, want) {
			t.Errorf("%q is missing (%v):\n%s", want, err, out)
		}
	}
}

func TestRegionsReportsAPIErrors(t *testing.T) {
	fake := regionsFixture()
	fake.err = errors.New("timeout")
	if msg := runFails(t, fake, "config", "regions"); !strings.Contains(msg, "fetching regions: timeout") {
		t.Errorf("unexpected error %q", msg)
	}
}

func TestConfigWithoutACommand(t *testing.T) {
	if msg := runFails(t, &fakeClient{}, "config", "foo"); !strings.Contains(msg, `unknown command "foo" for "tmdb config"`) {
		t.Errorf("unexpected error %q", msg)
	}
}

// genres and providers were top-level commands up to 0.10.0.
func TestOldCommandNamesStillWork(t *testing.T) {
	for _, args := range [][]string{{"genres", "--region", "IT"}, {"providers", "--region", "US"}} {
		oldFake, newFake := genreFixture(), genreFixture()
		oldOut := run(t, oldFake, args...)
		newOut := run(t, newFake, append([]string{"config"}, args...)...)
		if oldOut != newOut || oldFake.langs["genres"] != newFake.langs["genres"] || oldFake.langs["provider list"] != newFake.langs["provider list"] {
			t.Errorf("%v differs from tmdb config %v:\n%s\n%s", args, args, oldOut, newOut)
		}
	}
}

// A wrong value must not stop the commands that do not use the config, e.g. the one that creates it.
func TestCommandsWithoutConfigIgnoreAWrongValue(t *testing.T) {
	program := filepath.Join(t.TempDir(), "tmdb.exe")
	if out, err := exec.Command("go", "build", "-o", program, "../../cmd/main.go").CombinedOutput(); err != nil {
		t.Fatalf("%v:\n%s", err, out)
	}
	t.Setenv("MIN_RATING", "abc")
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	for args, want := range map[string]string{
		"--help":             "Available Commands",
		"completion zsh":     "#compdef tmdb",
		"config init":        "needs an interactive terminal",
		"config clear-cache": "The cache is empty",
		"top":                "cannot convert config", // needs it
	} {
		out, _ := exec.Command(program, strings.Fields(args)...).CombinedOutput()
		if !strings.Contains(string(out), want) || (args != "top" && strings.Contains(string(out), "FATAL")) {
			t.Errorf("%s: %q is missing:\n%.300s", args, want, out)
		}
	}
}

// Only the real program adds --help to the flags.
func TestHelpShowsSwitchesWithoutValues(t *testing.T) {
	cmd := exec.Command("go", "run", "../../cmd/main.go", "config", "set", "--help")
	out, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range []string{
		"  -h, --help   help for set\n",
		"  -y, --yes    Save without asking\n",
		"  -r, --region string     Country code",
	} {
		if !strings.Contains(string(out), line) {
			t.Errorf("%q is missing:\n%s", line, out)
		}
	}
}
