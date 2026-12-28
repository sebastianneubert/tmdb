package commands

import (
	"errors"
	"strings"
	"testing"

	"github.com/sebastianneubert/tmdb/internal/config"
	"github.com/sebastianneubert/tmdb/internal/models"
)

func withLanguage(language string) config.Config {
	cfg := testConfig
	cfg.Language = language
	return cfg
}

// fullFixture has a result for every command.
func fullFixture() *fakeClient {
	fake := genreFixture()
	fake.actors = []models.Actor{{ID: 7, Name: "Solo Star"}}
	fake.cast = fake.movies
	fake.shows = []models.Show{{ID: 1, Name: "Serie", VoteAverage: 9, VoteCount: 5000}}
	return fake
}

// commandsWithLanguage are all commands that show texts, and how many methods of the client
// they call with a language.
var commandsWithLanguage = []struct {
	args    []string
	methods int
}{
	{[]string{"top"}, 3}, {[]string{"popular"}, 3}, {[]string{"shows"}, 2}, {[]string{"search", "x"}, 3},
	{[]string{"actor", "Solo Star"}, 4}, {[]string{"actor"}, 2}, {[]string{"genres"}, 1},
}

func TestLanguageSettingReachesEveryRequest(t *testing.T) {
	for _, tt := range commandsWithLanguage {
		runs := [][]string{tt.args}
		if tt.args[0] != "genres" { // there --region selects the language
			runs = append(runs, append(append([]string(nil), tt.args...), "--region", "US"))
		}
		for _, args := range runs {
			fake := fullFixture()
			if _, err := runCmdWith(t, withLanguage("fr-ca"), fake, args...); err != nil {
				t.Fatalf("%v: %v", args, err)
			}
			delete(fake.langs, "provider list") // a region
			if len(fake.langs) != tt.methods {
				t.Errorf("%v: requests %v, want %d", args, fake.langs, tt.methods)
			}
			for method, language := range fake.langs {
				if language != "fr-CA" {
					t.Errorf("%v: %s requested in %q, want fr-CA", args, method, language)
				}
			}
		}
	}
}

func TestOrderOfTheGenresLanguage(t *testing.T) {
	for _, tt := range []struct {
		setting string
		args    []string
		want    string
	}{
		{"fr-FR", []string{"--language", "ja-jp", "--region", "IT"}, "ja-JP"},
		{"fr-FR", []string{"--region", "IT"}, "it-IT"},
		{"fr-FR", nil, "fr-FR"},
		{"", nil, "de-DE"},
	} {
		fake := genreFixture()
		if _, err := runCmdWith(t, withLanguage(tt.setting), fake, append([]string{"genres"}, tt.args...)...); err != nil {
			t.Fatal(err)
		}
		if got := fake.langs["genres"]; got != tt.want {
			t.Errorf("setting %q, %v: %q, want %q", tt.setting, tt.args, got, tt.want)
		}
	}
}

func TestInvalidLanguageFailsBeforeTheFirstRequest(t *testing.T) {
	for _, tt := range commandsWithLanguage {
		for _, language := range []string{"german", "de_DE", "xx-XX"} {
			fake := fullFixture()
			_, err := runCmdWith(t, withLanguage(language), fake, tt.args...)
			if err == nil || !strings.Contains(err.Error(), `invalid TMDB_LANGUAGE "`+language+`"`) {
				t.Errorf("%v with %q: got %v", tt.args, language, err)
			}
			if len(fake.langs) > 0 {
				t.Errorf("%v: requests were sent: %v", tt.args, fake.langs)
			}
		}
	}

	fake := genreFixture()
	if msg := runFails(t, fake, "genres", "--language", "german"); !strings.Contains(msg, `invalid --language "german"`) {
		t.Errorf("unexpected error %q", msg)
	}
	if len(fake.langs) > 0 {
		t.Errorf("requests were sent: %v", fake.langs)
	}
}

func TestInvalidLanguageDoesNotStopCommandsThatDoNotUseIt(t *testing.T) {
	fake := fullFixture()
	fake.translationIDs = []string{"de-DE"}
	for _, args := range [][]string{{"providers"}, {"languages"}, {"genres", "--language", "de-DE"}} {
		if _, err := runCmdWith(t, withLanguage("german"), fake, args...); err != nil {
			t.Errorf("%v: %v", args, err)
		}
	}
}

func TestMissingDescriptionIsTakenFromTheMainVariantFirst(t *testing.T) {
	for _, args := range [][]string{{"top"}, {"popular"}, {"search", "x"}, {"actor", "Solo Star"}, {"shows"}} {
		fake := fullFixture()
		fake.english, fake.german = "English text.", "Deutscher Text."
		out, err := runCmdWith(t, withLanguage("de-AT"), fake, args...)
		if err != nil || !strings.Contains(out, "Deutscher Text.") || strings.Contains(out, "English text.") {
			t.Errorf("%v: expected the German description (%v):\n%s", args, err, out)
		}

		fake.german = ""
		out, err = runCmdWith(t, withLanguage("de-AT"), fake, args...)
		if err != nil || !strings.Contains(out, "English text.") {
			t.Errorf("%v: expected the English description (%v):\n%s", args, err, out)
		}
	}
}

func languagesFixture() *fakeClient {
	return &fakeClient{
		translationIDs: []string{"ky-KG", "fr-FR", "hy-AM", "de-DE", "de-AT", "yy-YY"},
		languages: []models.Language{
			{Code: "fr", EnglishName: "French", NativeName: "français"},
			{Code: "de", EnglishName: "German", NativeName: "Deutsch"},
			{Code: "hy", EnglishName: "Armenian"},
			{Code: "ky", EnglishName: "Kyrgyz", NativeName: "??????"},
		},
	}
}

func TestLanguagesListsAndMarksTheLanguageInUse(t *testing.T) {
	out := run(t, languagesFixture(), "languages")
	last := -1
	for _, row := range []string{"   hy-AM  Armenian\n", "   fr-FR  French    français\n", "   de-AT  German    Deutsch\n", " ✓ de-DE  German    Deutsch\n", "   ky-KG  Kyrgyz\n", "   yy-YY  yy\n"} {
		i := strings.Index(out, row)
		if i <= last {
			t.Errorf("row %q is missing or in the wrong place:\n%s", row, out)
		}
		last = i
	}
	for _, want := range []string{"6 languages", "In use: de-DE, from REGION=DE", "needs an update of tmdb: yy-YY"} {
		if !strings.Contains(out, want) {
			t.Errorf("%q is missing:\n%s", want, out)
		}
	}

	out, err := runCmdWith(t, withLanguage("de-at"), languagesFixture(), "languages")
	if err != nil || !strings.Contains(out, "✓ de-AT") || strings.Contains(out, "✓ de-DE") || !strings.Contains(out, "In use: de-AT, from TMDB_LANGUAGE") {
		t.Errorf("expected de-AT to be marked (%v):\n%s", err, out)
	}
}

func TestLanguagesReportsWrongSettings(t *testing.T) {
	wrongRegion := testConfig
	wrongRegion.Region = "Germany"
	for want, cfg := range map[string]config.Config{
		`Your TMDB_LANGUAGE "german" is not a valid language`: withLanguage("german"),
		`invalid region "Germany"`:                            wrongRegion,
	} {
		out, err := runCmdWith(t, cfg, languagesFixture(), "languages")
		if err != nil || !strings.Contains(out, want) || strings.Contains(out, "✓ de") || strings.Contains(out, "In use:") {
			t.Errorf("expected %q and no mark (%v):\n%s", want, err, out)
		}
	}
}

func TestLanguagesReportsAPIErrors(t *testing.T) {
	fake := languagesFixture()
	fake.err = errors.New("timeout")
	if msg := runFails(t, fake, "languages"); !strings.Contains(msg, "fetching languages: timeout") {
		t.Errorf("unexpected error %q", msg)
	}
	fake = languagesFixture()
	fake.languagesErr = errors.New("timeout")
	if msg := runFails(t, fake, "languages"); !strings.Contains(msg, "names of the languages: timeout") {
		t.Errorf("unexpected error %q", msg)
	}
}
