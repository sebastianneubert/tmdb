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
	{[]string{"actor", "Solo Star"}, 4}, {[]string{"actor"}, 2}, {[]string{"config", "genres"}, 1},
}

func TestLanguageSettingReachesEveryRequest(t *testing.T) {
	for _, tt := range commandsWithLanguage {
		runs := [][]string{tt.args}
		if tt.args[0] != "config" { // there --region selects the language
			runs = append(runs, append(append([]string(nil), tt.args...), "--region", "US"))
		}
		for _, args := range runs {
			fake := fullFixture()
			if _, err := runCmdWith(t, withLanguage("FR"), fake, args...); err != nil {
				t.Fatalf("%v: %v", args, err)
			}
			delete(fake.langs, "provider list") // a region
			if len(fake.langs) != tt.methods {
				t.Errorf("%v: requests %v, want %d", args, fake.langs, tt.methods)
			}
			for method, language := range fake.langs {
				if language != "fr" {
					t.Errorf("%v: %s requested in %q, want fr", args, method, language)
				}
			}
		}
	}
}

func TestLanguageFlagReachesEveryRequest(t *testing.T) {
	for _, tt := range commandsWithLanguage {
		for _, flags := range [][]string{{"--language", "FR"}, {"-l", "fr", "-r", "US"}} {
			fake := fullFixture()
			// it comes before the setting, also before a wrong one
			if _, err := runCmdWith(t, withLanguage("german"), fake, append(append([]string(nil), tt.args...), flags...)...); err != nil {
				t.Fatalf("%v %v: %v", tt.args, flags, err)
			}
			if region, used := fake.langs["provider list"]; used && (region == "US") != (len(flags) > 2) {
				t.Errorf("%v %v: providers of %s", tt.args, flags, region)
			}
			delete(fake.langs, "provider list")
			if len(fake.langs) != tt.methods {
				t.Errorf("%v: requests %v, want %d", tt.args, fake.langs, tt.methods)
			}
			for method, language := range fake.langs {
				if language != "fr" {
					t.Errorf("%v %v: %s requested in %q, want fr", tt.args, flags, method, language)
				}
			}
		}
	}
}

// Only genres does not need the region if there is a language.
func TestWrongFlagsAreErrorsForEveryCommand(t *testing.T) {
	all := [][]string{{"config", "providers"}, {"config", "languages"}, {"config", "regions"}}
	for _, tt := range commandsWithLanguage {
		all = append(all, tt.args)
	}
	for _, args := range all {
		fake := fullFixture()
		if msg := runFails(t, fake, append(append([]string(nil), args...), "--language", "german")...); !strings.Contains(msg, `invalid --language "german"`) {
			t.Errorf("%v: unexpected error %q", args, msg)
		}
		if args[len(args)-1] != "genres" {
			if msg := runFails(t, fake, append(append([]string(nil), args...), "--language", "en", "--region", "Germany")...); !strings.Contains(msg, `invalid region "Germany"`) {
				t.Errorf("%v: unexpected error %q", args, msg)
			}
		}
		if len(fake.langs) > 0 {
			t.Errorf("%v: requests were sent: %v", args, fake.langs)
		}
	}
}

// The marks show the config. A flag does not change it.
func TestListsDoNotMarkTheValuesOfTheFlags(t *testing.T) {
	for _, flags := range [][]string{{"--language", "fr"}, {"--region", "FR"}} {
		out := run(t, languagesFixture(), append([]string{"config", "languages"}, flags...)...)
		if !strings.Contains(out, "✓ de") || strings.Contains(out, "✓ fr") || !strings.Contains(out, "tmdb config set language") {
			t.Errorf("%v:\n%s", flags, out)
		}
	}
	out := run(t, regionsFixture(), "config", "regions", "--region", "BE")
	if !strings.Contains(out, "✓ DE") || strings.Contains(out, "✓ BE") || !strings.Contains(out, "tmdb config set region") {
		t.Errorf("unexpected output:\n%s", out)
	}
}

func TestOrderOfTheGenresLanguage(t *testing.T) {
	for _, tt := range []struct {
		setting string
		args    []string
		want    string
	}{
		{"fr", []string{"--language", "JA", "--region", "IT"}, "ja"},
		{"fr", []string{"--region", "IT"}, "it"},
		{"fr", nil, "fr"},
		{"", nil, "de"},
	} {
		fake := genreFixture()
		if _, err := runCmdWith(t, withLanguage(tt.setting), fake, append([]string{"config", "genres"}, tt.args...)...); err != nil {
			t.Fatal(err)
		}
		if got := fake.langs["genres"]; got != tt.want {
			t.Errorf("setting %q, %v: %q, want %q", tt.setting, tt.args, got, tt.want)
		}
	}
}

func TestInvalidLanguageFailsBeforeTheFirstRequest(t *testing.T) {
	for _, tt := range commandsWithLanguage {
		for _, language := range []string{"german", "de_DE", "xx"} {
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
	if msg := runFails(t, fake, "config", "genres", "--language", "german"); !strings.Contains(msg, `invalid --language "german"`) {
		t.Errorf("unexpected error %q", msg)
	}
	if len(fake.langs) > 0 {
		t.Errorf("requests were sent: %v", fake.langs)
	}
}

// A value that is overridden by another one is not checked.
func TestGenresOnlyChecksTheSettingsItUses(t *testing.T) {
	for _, tt := range []struct {
		language, region string // settings
		args             []string
		want             string // requested language
		err              string
	}{
		{"german", "DE", []string{"--region", "IT"}, "it", ""},
		{"german", "DE", []string{"--language", "en"}, "en", ""},
		{"", "Germany", []string{"--language", "en"}, "en", ""},
		{"german", "Germany", []string{"--language", "en"}, "en", ""},
		{"german", "Germany", []string{"--region", "IT"}, "it", ""},
		{"german", "DE", nil, "", `invalid TMDB_LANGUAGE "german"`},
		{"", "Germany", nil, "", `invalid region "Germany"`},
		{"", "Germany", []string{"--language", " "}, "", `invalid region "Germany"`},
		{"", "DE", []string{"--language", "en", "--region", "Germany"}, "en", ""}, // --language comes first
		{"", "DE", []string{"--language", "german", "--region", "DE"}, "", `invalid --language "german"`},
		{"", "DE", []string{"--region", "Germany"}, "", `invalid region "Germany"`},
	} {
		cfg := withLanguage(tt.language)
		cfg.Region = tt.region
		fake := genreFixture()
		_, err := runCmdWith(t, cfg, fake, append([]string{"config", "genres"}, tt.args...)...)
		if tt.err == "" && err != nil || tt.err != "" && (err == nil || !strings.Contains(err.Error(), tt.err)) {
			t.Errorf("%+v: got error %v", tt, err)
		}
		if got := fake.langs["genres"]; got != tt.want {
			t.Errorf("%+v: requested %q", tt, got)
		}
	}

	// for the other commands --region does not replace the language setting
	if _, err := runCmdWith(t, withLanguage("german"), fullFixture(), "top", "--region", "US"); err == nil {
		t.Error("top --region US with TMDB_LANGUAGE=german: expected an error")
	}
}

func TestInvalidLanguageDoesNotStopCommandsThatDoNotUseIt(t *testing.T) {
	fake := fullFixture()
	fake.translationIDs = []string{"de-DE"}
	for _, args := range [][]string{{"config", "providers"}, {"config", "languages"}, {"config", "genres", "--language", "de"}} {
		if _, err := runCmdWith(t, withLanguage("german"), fake, args...); err != nil {
			t.Errorf("%v: %v", args, err)
		}
	}
}

func TestTextsOfTheRegionComeFirst(t *testing.T) {
	for _, args := range [][]string{{"top"}, {"popular"}, {"search", "x"}, {"actor", "Solo Star"}, {"shows"}} {
		fake := fullFixture()
		fake.movies[0].Overview, fake.movies[1].Overview, fake.shows[0].Overview = "Deutscher Text.", "Deutscher Text.", "Deutscher Text."
		fake.english, fake.austrian = "English text.", "Text aus Österreich."
		for region, want := range map[string]string{"AT": "Text aus Österreich.", "DE": "Deutscher Text."} {
			if out := run(t, fake, append(args, "--region", region)...); strings.Count(out, " Text") == 0 || !strings.Contains(out, want) || strings.Contains(out, "English text.") {
				t.Errorf("%v --region %s: expected %q:\n%s", args, region, want, out)
			}
		}
	}
}

// A missing title is shown in English, with the original one after it, also in the list of -v.
func TestMissingTitleIsShownInEnglish(t *testing.T) {
	for _, args := range [][]string{{"top"}, {"popular"}, {"search", "x"}, {"actor", "Solo Star"}, {"shows"}, {"search", "x", "-v", "--min-votes", "9000"}} {
		fake := fullFixture()
		fake.englishTitle = "Parasite"
		fake.movies = fake.movies[:1]
		fake.movies[0].Title = "기생충"
		fake.cast = fake.movies
		fake.shows[0].Name, fake.shows[0].FirstAirDate = "기생충", "2020-05-01"
		fake.details = map[int]models.MovieBundle{1: {Title: "기생충", OriginalTitle: "기생충", OriginalLanguage: "ko"}}

		want := "Parasite 기생충 (2020)"
		if len(args) > 2 {
			want = "Parasite (2020)"
		}
		if out := run(t, fake, args...); !strings.Contains(out, want) {
			t.Errorf("%v: expected %q:\n%s", args, want, out)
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
	out := run(t, languagesFixture(), "config", "languages")
	last := -1
	for _, row := range []string{"   hy  Armenian\n", "   fr  French    français\n", " ✓ de  German    Deutsch\n", "   ky  Kyrgyz\n", "   yy  yy\n"} {
		i := strings.Index(out, row)
		if i <= last {
			t.Errorf("row %q is missing or in the wrong place:\n%s", row, out)
		}
		last = i
	}
	for _, want := range []string{"5 languages", "In use: de, the language of the region DE", "needs an update of tmdb: yy"} {
		if !strings.Contains(out, want) {
			t.Errorf("%q is missing:\n%s", want, out)
		}
	}

	out, err := runCmdWith(t, withLanguage("FR"), languagesFixture(), "config", "languages")
	if err != nil || !strings.Contains(out, "✓ fr") || strings.Contains(out, "✓ de") || !strings.Contains(out, "In use: fr, from TMDB_LANGUAGE") {
		t.Errorf("expected fr to be marked (%v):\n%s", err, out)
	}
}

func TestLanguagesReportsWrongSettings(t *testing.T) {
	wrongRegion := testConfig
	wrongRegion.Region = "Germany"
	for want, cfg := range map[string]config.Config{
		`Your TMDB_LANGUAGE "german" is not a valid language`: withLanguage("german"),
		`invalid region "Germany"`:                            wrongRegion,
	} {
		out, err := runCmdWith(t, cfg, languagesFixture(), "config", "languages")
		if err != nil || !strings.Contains(out, want) || strings.Contains(out, "✓ de") || strings.Contains(out, "In use:") {
			t.Errorf("expected %q and no mark (%v):\n%s", want, err, out)
		}
	}
}

func TestLanguagesReportsAPIErrors(t *testing.T) {
	fake := languagesFixture()
	fake.err = errors.New("timeout")
	if msg := runFails(t, fake, "config", "languages"); !strings.Contains(msg, "fetching languages: timeout") {
		t.Errorf("unexpected error %q", msg)
	}
	fake = languagesFixture()
	fake.languagesErr = errors.New("timeout")
	if msg := runFails(t, fake, "config", "languages"); !strings.Contains(msg, "names of the languages: timeout") {
		t.Errorf("unexpected error %q", msg)
	}
}
