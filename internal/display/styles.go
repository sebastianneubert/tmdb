package display

import "charm.land/lipgloss/v2"

var (
	// HeadingStyle has no color on purpose, so that it is readable on every background.
	HeadingStyle = lipgloss.NewStyle().Bold(true).Inline(true)

	MutedStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#888888")).
			Inline(true)

	SuccessStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#5FAF5F")).
			Bold(true).
			Inline(true)

	FailureStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FF8C42")).
			Bold(true).
			Inline(true)

	OriginalTitleStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#888888")).
				Italic(true).
				Inline(true)

	RatingStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FCE043")).
			Bold(true)

	AgeRatingStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FF8C42")).
			Bold(true).
			Inline(true)

	SeparatorStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#555555"))

	ProviderStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#00BFFF")).
			Bold(true)

	ActorNameStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FDFDCD")).
			Inline(true)

	PopularityStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#00FF00")).
			Inline(true)
)
