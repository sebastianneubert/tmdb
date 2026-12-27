package display

import (
	"fmt"
	"strings"
)

type MovieDisplay struct {
	Number       int
	Title        string
	EnglishTitle string
	Year         string
	Rating       float64
	Votes        int
	Providers    []string
	TmdbID       int
	ImdbID       string
	Overview     string
	Character    string
	Genres       []string
	// AgeRating is the age recommendation, e.g. "12+". Empty = unknown / not shown.
	AgeRating string
}

func DisplayMovie(m MovieDisplay) {
	Println(SeparatorStyle.Render(strings.Repeat("=", 60)))

	englishTitleDisplay := ""
	if m.Title != m.EnglishTitle && m.EnglishTitle != "" {
		englishTitleDisplay = OriginalTitleStyle.Render(" (" + m.EnglishTitle + ")")
	}

	Printf("%d. %s%s %s\n", m.Number, TitleStyle.Render(m.Title), englishTitleDisplay, m.Year)
	Printf("   Rating: %s/10 (Votes: %d)\n", RatingStyle.Render(fmt.Sprintf("%.1f", m.Rating)), m.Votes)

	if m.AgeRating != "" {
		Printf("   Age rating: %s\n", AgeRatingStyle.Render(m.AgeRating))
	}

	if len(m.Genres) > 0 {
		genreStr := strings.Join(m.Genres, ", ")
		Printf("   Genres: %s\n", OriginalTitleStyle.Render(genreStr))
	}

	if m.Character != "" {
		Printf("   Character: %s\n", m.Character)
	}

	styledProviders := make([]string, len(m.Providers))
	for i, p := range m.Providers {
		styledProviders[i] = ProviderStyle.Render(p)
	}
	Printf("   STREAMING on: %s\n", strings.Join(styledProviders, ", "))

	Printf("   TMDb Details: https://www.themoviedb.org/movie/%d\n", m.TmdbID)
	if m.ImdbID != "" {
		Printf("   IMDb Details: https://www.imdb.com/title/%s/\n", m.ImdbID)
	}

	Printf("   Overview: %s\n", truncateString(m.Overview, 100))
}

func DisplaySeparator() {
	Println(SeparatorStyle.Render(strings.Repeat("=", 60)))
}

// truncateString shortens s to maxLen characters (not bytes, so that umlauts stay intact).
func truncateString(s string, maxLen int) string {
	if runes := []rune(s); len(runes) > maxLen {
		return strings.TrimSpace(string(runes[:maxLen])) + "..."
	}
	return s
}

type ShowDisplay struct {
	Number       int
	Title        string
	EnglishTitle string
	Year         string
	Rating       float64
	Votes        int
	Providers    []string
	TmdbID       int
	ImdbID       string
	TvdbID       int
	Overview     string
}

type ActorDisplay struct {
	Number      int
	Name        string
	Popularity  float64
	TmdbID      int
	ProfilePath string
}

func DisplayActor(a ActorDisplay) {
	Println(SeparatorStyle.Render(strings.Repeat("-", 60)))
	Printf("%d. %s\n", a.Number, ActorNameStyle.Render(a.Name))
	Printf("   Popularity: %s\n", PopularityStyle.Render(fmt.Sprintf("%.1f", a.Popularity)))
	Printf("   TMDb Profile: https://www.themoviedb.org/person/%d\n", a.TmdbID)
}

func DisplayShow(s ShowDisplay) {
	Println(SeparatorStyle.Render(strings.Repeat("=", 60)))

	englishTitleDisplay := ""
	if s.Title != s.EnglishTitle && s.EnglishTitle != "" {
		englishTitleDisplay = OriginalTitleStyle.Render(" (" + s.EnglishTitle + ")")
	}

	Printf("%d. %s%s %s\n", s.Number, TitleStyle.Render(s.Title), englishTitleDisplay, s.Year)
	Printf("   Rating: %s/10 (Votes: %d)\n", RatingStyle.Render(fmt.Sprintf("%.1f", s.Rating)), s.Votes)

	styledProviders := make([]string, len(s.Providers))
	for i, p := range s.Providers {
		styledProviders[i] = ProviderStyle.Render(p)
	}
	Printf("   STREAMING on: %s\n", strings.Join(styledProviders, ", "))

	Printf("   TMDb Details: https://www.themoviedb.org/tv/%d\n", s.TmdbID)
	if s.ImdbID != "" {
		Printf("   IMDb Details: https://www.imdb.com/title/%s/\n", s.ImdbID)
	}
	if s.TvdbID > 0 {
		Printf("   TVDB Details: https://thetvdb.com/?tab=series&id=%d\n", s.TvdbID)
	}

	Printf("   Overview: %s\n", truncateString(s.Overview, 100))
}
