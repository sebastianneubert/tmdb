package display

import (
	"fmt"
	"strings"
)

type MovieDisplay struct {
	Number        int
	Title         string
	OriginalTitle string
	Year          string
	Rating        float64
	Votes         int
	Providers     []string
	TmdbID        int
	ImdbID        string
	Overview      string
	Character     string
	Genres        []string
	// AgeRating is the age recommendation, e.g. "12+". Empty = unknown / not shown.
	AgeRating string
}

func DisplayMovie(m MovieDisplay) {
	printCardHead(m.Number, m.Title, m.OriginalTitle, m.Year)

	facts := []string{
		RatingStyle.Render(fmt.Sprintf("★ %.1f", m.Rating)),
		fmt.Sprintf("%d votes", m.Votes),
	}
	if m.AgeRating != "" {
		facts = append(facts, AgeRatingStyle.Render("age "+m.AgeRating))
	}
	if len(m.Genres) > 0 {
		facts = append(facts, strings.Join(m.Genres, ", "))
	}
	links := []string{fmt.Sprintf("https://www.themoviedb.org/movie/%d", m.TmdbID)}
	if m.ImdbID != "" {
		links = append(links, fmt.Sprintf("https://www.imdb.com/title/%s", m.ImdbID))
	}

	printCardBody(facts, m.Character, m.Providers, m.Overview, links)
}

// printCardHead prints the title line of a result, with the original title if it is another one.
func printCardHead(number int, title, originalTitle, year string) {
	head := fmt.Sprintf("%2d %s", number, HeadingStyle.Render(title))
	if originalTitle != "" && originalTitle != title {
		head += " " + OriginalTitleStyle.Render(originalTitle)
	}
	if year != "" {
		head += " " + MutedStyle.Render(year)
	}
	Println(head)
}

// printCardBody prints the details of a result, indented below its title.
func printCardBody(facts []string, character string, providers []string, overview string, links []string) {
	Println("   " + strings.Join(facts, MutedStyle.Render(separator)))
	if character != "" {
		Println("   as " + character)
	}
	Println("   " + ProviderStyle.Render("▶ "+strings.Join(providers, ", ")))
	// some descriptions contain line breaks, which would break the indentation
	if overview = strings.Join(strings.Fields(overview), " "); overview != "" {
		Println("   " + truncateString(overview, 100))
	}
	Println("   " + MutedStyle.Render(strings.Join(links, "  ")))
	Println()
}

// truncateString shortens s to maxLen characters (not bytes, so that umlauts stay intact).
func truncateString(s string, maxLen int) string {
	if runes := []rune(s); len(runes) > maxLen {
		return strings.TrimSpace(string(runes[:maxLen])) + "..."
	}
	return s
}

type ShowDisplay struct {
	Number        int
	Title         string
	OriginalTitle string
	Year          string
	Rating        float64
	Votes         int
	Providers     []string
	TmdbID        int
	ImdbID        string
	TvdbID        int
	Overview      string
}

func DisplayShow(s ShowDisplay) {
	printCardHead(s.Number, s.Title, s.OriginalTitle, s.Year)

	facts := []string{
		RatingStyle.Render(fmt.Sprintf("★ %.1f", s.Rating)),
		fmt.Sprintf("%d votes", s.Votes),
	}
	links := []string{fmt.Sprintf("https://www.themoviedb.org/tv/%d", s.TmdbID)}
	if s.ImdbID != "" {
		links = append(links, fmt.Sprintf("https://www.imdb.com/title/%s", s.ImdbID))
	}
	if s.TvdbID > 0 {
		links = append(links, fmt.Sprintf("https://thetvdb.com/?tab=series&id=%d", s.TvdbID))
	}

	printCardBody(facts, "", s.Providers, s.Overview, links)
}
