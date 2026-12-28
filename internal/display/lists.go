package display

import (
	"fmt"
	"os"
	"strings"

	"charm.land/lipgloss/v2"
)

// maxKnownForWidth is the width of the "known for" column in the list of actors.
const maxKnownForWidth = 44

// ActorRow is an actor in a list.
type ActorRow struct {
	Name       string
	Popularity float64
	KnownFor   []string // titles, may be empty
	TmdbID     int
}

// IDRow is a named entry with its TMDb ID, e.g. a genre or a streaming provider.
type IDRow struct {
	Name   string
	ID     int
	Marked bool // shown with a check mark
}

// PrintListHeader prints the title of a list and a line that describes it.
func PrintListHeader(icon, title, description string) {
	Printf("\n%s %s\n   %s\n\n", icon, HeadingStyle.Render(title), MutedStyle.Render(description))
}

// PrintActors prints one line per actor, numbered from 1.
func PrintActors(actors []ActorRow) {
	knownFor := make([]string, len(actors))
	nameWidth, knownForWidth := 0, 0
	for i, a := range actors {
		knownFor[i] = fitWidth(strings.Join(a.KnownFor, ", "), maxKnownForWidth)
		nameWidth = max(nameWidth, lipgloss.Width(a.Name))
		knownForWidth = max(knownForWidth, lipgloss.Width(knownFor[i]))
	}
	for i, a := range actors {
		Printf("%2d %s  %s  %s  %s\n", i+1,
			HeadingStyle.Render(padRight(a.Name, nameWidth)),
			PopularityStyle.Render(fmt.Sprintf("%5.1f", a.Popularity)),
			padRight(knownFor[i], knownForWidth),
			MutedStyle.Render(fmt.Sprintf("https://www.themoviedb.org/person/%d", a.TmdbID)))
	}
}

// PrintIDRows prints entries with their IDs in the given number of columns, top to bottom.
func PrintIDRows(rows []IDRow, columns int) {
	width := 0
	for _, r := range rows {
		width = max(width, lipgloss.Width(r.Name))
	}
	perColumn := (len(rows) + columns - 1) / columns
	for i := 0; i < perColumn; i++ {
		var cells []string
		for j := i; j < len(rows); j += perColumn {
			r := rows[j]
			name := "  " + padRight(r.Name, width)
			if r.Marked {
				name = SuccessStyle.Render("✓ " + padRight(r.Name, width))
			}
			cells = append(cells, name+"  "+MutedStyle.Render(fmt.Sprintf("%-6d", r.ID)))
		}
		Println(" " + strings.Join(cells, "   "))
	}
}

// CodeRow is an entry with a code, e.g. a language or a region.
type CodeRow struct {
	Code   string // e.g. "de"
	Name   string // in English
	Detail string // last column, may be empty
	Marked bool   // shown with a check mark
}

// PrintCodeRows prints one line per entry. The width of some scripts differs between terminals, so
// only the last column may contain names that are not in English.
func PrintCodeRows(rows []CodeRow) {
	codeWidth, nameWidth := 0, 0
	for _, r := range rows {
		codeWidth = max(codeWidth, lipgloss.Width(r.Code))
		nameWidth = max(nameWidth, lipgloss.Width(r.Name))
	}
	for _, r := range rows {
		code := "  " + padRight(r.Code, codeWidth)
		if r.Marked {
			code = SuccessStyle.Render("✓ " + padRight(r.Code, codeWidth))
		}
		line := code + "  " + r.Name
		if r.Detail != "" {
			line = code + "  " + padRight(r.Name, nameWidth) + "  " + MutedStyle.Render(r.Detail)
		}
		Println(" " + line)
	}
}

// SettingRow is a setting in a table.
type SettingRow struct {
	Name   string
	Value  string
	Source string // where the value was set
	Wrong  bool   // the value is not valid
}

// PrintSettings prints a table with the value and the source of every setting.
func PrintSettings(rows []SettingRow) {
	nameWidth, valueWidth := lipgloss.Width("Setting"), lipgloss.Width("Value")
	for _, r := range rows {
		nameWidth = max(nameWidth, lipgloss.Width(r.Name))
		valueWidth = max(valueWidth, lipgloss.Width(r.Value))
	}
	Println("   " + HeadingStyle.Render(padRight("Setting", nameWidth)+"  "+padRight("Value", valueWidth)+"  Set in"))
	for _, r := range rows {
		name, value := "   "+padRight(r.Name, nameWidth), padRight(r.Value, valueWidth)
		if r.Wrong {
			name, value = " "+FailureStyle.Render("! "+padRight(r.Name, nameWidth)), FailureStyle.Render(value)
		}
		line := name + "  " + value
		if r.Source != "" {
			line += "  " + MutedStyle.Render(r.Source)
		}
		Println(line)
	}
}

// PrintSuccess prints that something was done.
func PrintSuccess(text string) {
	Println(SuccessStyle.Render("✓ " + text))
}

// PrintWarning prints a message that needs attention but is not an error.
func PrintWarning(text string) {
	Println(Warning(text))
}

// Warning returns the text of PrintWarning, for a Writer.
func Warning(text string) string { return FailureStyle.Render("! " + text) }

// PrintError prints an error to stderr.
func PrintError(err error) {
	ClearStatus()
	lipgloss.Fprintln(os.Stderr, FailureStyle.Render("Error:"), err)
}
