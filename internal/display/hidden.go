package display

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
)

// maxHiddenTitleWidth is the width of the title column in the list of filtered out movies.
const maxHiddenTitleWidth = 40

// HiddenCount is the number of movies that were filtered out for a reason.
type HiddenCount struct {
	Count  int
	Reason string
}

// HiddenMovie is a movie that was filtered out.
type HiddenMovie struct {
	Title   string // including the year
	Rating  float64
	Votes   int
	Reasons []string
	Watch   string // where the movie is available, empty = not known
}

// PrintHiddenSummary prints how many movies were filtered out for which reason.
func PrintHiddenSummary(total int, counts []HiddenCount) {
	parts := make([]string, len(counts))
	for i, c := range counts {
		parts[i] = fmt.Sprintf("%d %s", c.Count, c.Reason)
	}
	Printf("  %d filtered out: %s\n", total, strings.Join(parts, MutedStyle.Render(separator)))
}

// PrintHiddenMovies prints one line per movie. more is the number of movies not listed.
func PrintHiddenMovies(movies []HiddenMovie, more int) {
	titles := make([]string, len(movies))
	reasons := make([]string, len(movies))
	titleWidth, reasonWidth := 0, 0
	for i, m := range movies {
		titles[i] = fitWidth(m.Title, maxHiddenTitleWidth)
		reasons[i] = "✗ " + strings.Join(m.Reasons, ", ")
		titleWidth = max(titleWidth, lipgloss.Width(titles[i]))
		reasonWidth = max(reasonWidth, lipgloss.Width(reasons[i]))
	}

	Println()
	for i, m := range movies {
		line := fmt.Sprintf("  %s  %4.1f  %6d votes  ", padRight(titles[i], titleWidth), m.Rating, m.Votes)
		if m.Watch == "" {
			Println(line + OriginalTitleStyle.Render(reasons[i]))
			continue
		}
		Println(line + OriginalTitleStyle.Render(padRight(reasons[i], reasonWidth)) + "  → " + m.Watch)
	}
	if more > 0 {
		Printf("  … and %d more with fewer votes\n", more)
	}
}

// fitWidth shortens s to at most width terminal columns.
func fitWidth(s string, width int) string {
	if lipgloss.Width(s) <= width {
		return s
	}
	runes := []rune(s)
	for len(runes) > 0 && lipgloss.Width(string(runes)) > width-1 {
		runes = runes[:len(runes)-1]
	}
	return strings.TrimSpace(string(runes)) + "…"
}

func padRight(s string, width int) string {
	return s + strings.Repeat(" ", max(0, width-lipgloss.Width(s)))
}
