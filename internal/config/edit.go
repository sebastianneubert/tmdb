package config

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/spf13/viper"
)

// SaveSetting changes the value of one setting in a config file. All other lines stay the same.
// An empty value removes the setting: its line is commented out. The value must come from
// Setting.Parse.
func SaveSetting(path string, s Setting, value string) error {
	// a link stays a link, only the file it points to is replaced
	path, err := filepath.EvalSymlinks(path)
	if err != nil {
		return fmt.Errorf("cannot read the config: %w", err)
	}
	old, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("cannot read the config: %w", err)
	}

	content := editSetting(string(old), s.Key, value)
	if err := checkEdit(string(old), content, s.Key, value); err != nil {
		return fmt.Errorf("cannot change %s, please edit it by hand: %w", path, err)
	}
	return replaceFile(path, content)
}

// SavedValue returns the value of a setting in a config file, and false if the file does not set it.
// Unlike Setting.Value it ignores the environment.
func SavedValue(path string, s Setting) (value string, found bool, err error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return "", false, fmt.Errorf("cannot read the config: %w", err)
	}
	settings, err := readSettings(string(content))
	if err != nil {
		return "", false, fmt.Errorf("cannot change %s, please edit it by hand: %w", path, err)
	}
	value, found = settings[strings.ToLower(s.Key)].(string)
	return value, found, nil
}

// editSetting returns the content of a config file with a new value for the key.
func editSetting(content, key, value string) string {
	name := regexp.QuoteMeta(key)
	// the groups are: everything before the value, the value, a comment after it
	active := regexp.MustCompile(`^(\s*(?i:(?:export\s+)?` + name + `)(?:\s*=\s*|:\s+))("[^"]*"|'[^']*'|[^#]*?)(\s+#.*|\s*)$`)
	// a setting that is commented out, but not a sentence like "# REGION=DE is the default"
	commented := regexp.MustCompile(`^\s*#\s*((?i:(?:export\s+)?` + name + `)=(?:"[^"]*"|'[^']*'|[^\s#]*)(?:\s+#.*|\s*))$`)

	lines := strings.Split(content, "\n")
	last, example := -1, -1 // the last line counts if there are several
	for i, line := range lines {
		if active.MatchString(line) {
			last = i
			if value == "" {
				lines[i] = "# " + line
			}
		} else if example < 0 && commented.MatchString(line) {
			example = i
		}
	}

	if last < 0 && example >= 0 && value != "" {
		lines[example] = commented.FindStringSubmatch(lines[example])[1]
		last = example
	}

	switch {
	case value == "":
	case last >= 0:
		m := active.FindStringSubmatch(lines[last])
		lines[last] = m[1] + formatValue(value, strings.HasPrefix(m[2], `"`)) + m[3]
	default:
		if n := len(lines); lines[n-1] == "" { // keep the line break at the end of the file
			lines = lines[:n-1]
		}
		lines = append(lines, key+"="+formatValue(value, false), "")
	}
	return strings.Join(lines, "\n")
}

// checkEdit reads the old and the new content the way tmdb does and makes sure that only the
// value of the key is different.
func checkEdit(old, content, key, value string) error {
	before, err := readSettings(old)
	if err != nil {
		return err
	}
	after, err := readSettings(content)
	if err != nil {
		return err
	}

	key = strings.ToLower(key)
	saved, _ := after[key].(string)
	delete(before, key)
	delete(after, key)
	if saved != value || !maps.Equal(before, after) {
		return errors.New("the line of the setting has an unexpected format")
	}
	return nil
}

func readSettings(content string) (map[string]any, error) {
	v := viper.New()
	v.SetConfigType("env")
	if err := withoutAPIKey(v.ReadConfig(strings.NewReader(content))); err != nil {
		return nil, err
	}
	return v.AllSettings(), nil
}

// replaceFile writes a new file next to the old one and renames it, so that the old one stays
// complete if something fails. Only the user can read it, as it contains the API key.
func replaceFile(path, content string) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".env-*") // has the permissions 0600
	if err != nil {
		return fmt.Errorf("cannot write %s: %w", path, err)
	}
	defer os.Remove(f.Name()) // does nothing after the rename

	_, err = f.WriteString(content)
	err = errors.Join(err, f.Close())
	if err == nil {
		err = os.Rename(f.Name(), path)
	}
	if err != nil {
		return fmt.Errorf("cannot write %s: %w", path, err)
	}
	return nil
}
