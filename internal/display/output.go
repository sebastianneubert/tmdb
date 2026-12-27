package display

import (
	"fmt"
	"strconv"
	"strings"
)

// SearchInfo describes a search and its filters for the header.
type SearchInfo struct {
	Icon      string
	Title     string
	MinRating float64
	MinVotes  int
	Region    string
	Providers string // comma-separated, as configured
	Genre     string // empty = all
	SortedBy  string // sort criterion, empty = not shown
	// MaxAge is the age limit, 0 = off.
	MaxAge         int
	IncludeUnrated bool
}

const separator = " · "

// PrintHeader prints what is searched and which filters are active.
func PrintHeader(s SearchInfo) {
	filters := []string{
		RatingStyle.Render("★ " + formatMinRating(s.MinRating) + "+"),
		fmt.Sprintf("%d+ votes", s.MinVotes),
	}
	if s.Genre != "" {
		filters = append(filters, s.Genre)
	}
	if s.MaxAge > 0 {
		age := fmt.Sprintf("up to age %d", s.MaxAge)
		if s.IncludeUnrated {
			age += " or unrated"
		}
		filters = append(filters, AgeRatingStyle.Render(age))
	}
	filters = append(filters, strings.ToUpper(s.Region), ProviderStyle.Render(joinProviders(s.Providers)))
	if s.SortedBy != "" {
		filters = append(filters, "sorted by "+s.SortedBy)
	}

	Printf("\n%s %s\n", s.Icon, HeadingStyle.Render(s.Title))
	Printf("   %s\n\n", strings.Join(filters, MutedStyle.Render(separator)))
}

// formatMinRating shows at least one decimal, but does not round: 7 -> "7.0", 7.55 -> "7.55".
func formatMinRating(rating float64) string {
	text := strconv.FormatFloat(rating, 'f', -1, 64)
	if !strings.Contains(text, ".") {
		text += ".0"
	}
	return text
}

// joinProviders formats the comma-separated provider setting for reading.
func joinProviders(setting string) string {
	names := strings.Split(setting, ",")
	for i := range names {
		names[i] = strings.TrimSpace(names[i])
	}
	return strings.Join(names, ", ")
}

// PrintResult prints how many titles matched. noun is the plural, e.g. "movies".
// checked is the number of titles that were filtered, 0 = not known.
func PrintResult(found, checked int, noun string) {
	text := "No matches"
	switch {
	case found == 1:
		text = "1 match"
	case found > 1:
		text = fmt.Sprintf("%d matches", found)
	}
	if checked == 1 {
		text += " in 1 " + strings.TrimSuffix(noun, "s")
	} else if checked > 1 {
		text += fmt.Sprintf(" in %d %s", checked, noun)
	}

	if found == 0 {
		PrintNothingFound(text)
		return
	}
	Println(SuccessStyle.Render("✓ " + text))
}

// PrintNothingFound prints a message for an empty result.
func PrintNothingFound(text string) {
	Println(FailureStyle.Render("✗ " + text))
}

// PrintHint prints a secondary line below a result.
func PrintHint(text string) {
	Println("  " + MutedStyle.Render(text))
}

// PrintSkipped tells the user that the result is incomplete, because the availability of some
// titles could not be requested. noun is the plural, e.g. "movies", reason the first error.
func PrintSkipped(count int, noun string, reason error) {
	if count == 1 {
		noun = strings.TrimSuffix(noun, "s")
	}
	Println(FailureStyle.Render(fmt.Sprintf("  ! %d %s skipped, availability unknown (%v)", count, noun, reason)))
}
