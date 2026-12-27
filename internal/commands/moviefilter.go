package commands

import (
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/sebastianneubert/tmdb/internal/display"
	"github.com/sebastianneubert/tmdb/internal/filters"
	"github.com/sebastianneubert/tmdb/internal/models"
	"github.com/sebastianneubert/tmdb/internal/processor"
)

// maxHiddenMovies limits the --verbose list, because every listed movie can cost an extra
// API request for its streaming availability.
const maxHiddenMovies = 20

// hideReason says why a movie was filtered out.
type hideReason int

const (
	tooFewVotes hideReason = iota
	ratingTooLow
	otherGenre
	notOnProviders
	availabilityUnknown
	ageTooHigh
	noAgeRating
)

// hiddenMovie is a movie that was filtered out. Without --verbose only the reasons that were
// found on the way are known; explain completes them.
type hiddenMovie struct {
	movie            models.Movie
	reasons          []hideReason
	providers        models.RegionProviders
	providersChecked bool
	ageChecked       bool
}

// movieFilter applies the filters of the search and actor commands and remembers which
// movies it hid and why.
type movieFilter struct {
	client           Client
	region           string
	minRating        float64
	minVotes         int
	desiredProviders map[string]bool
	genre            string
	genreMap         map[string]int
	age              *processor.AgeFilter

	hidden []*hiddenMovie
}

// allows reports whether the movie passes all filters and on which of the desired providers
// it is available. The filters that need an API request only run if all others passed.
func (f *movieFilter) allows(movie *models.Movie) (providers []string, ok bool) {
	h := &hiddenMovie{movie: *movie}

	if movie.VoteCount < f.minVotes {
		h.reasons = append(h.reasons, tooFewVotes)
	}
	if movie.VoteAverage < f.minRating {
		h.reasons = append(h.reasons, ratingTooLow)
	}
	if !filters.FilterByGenre(movie, f.genre, f.genreMap) {
		h.reasons = append(h.reasons, otherGenre)
	}

	if len(h.reasons) == 0 {
		providers = f.checkProviders(h)
	}
	if len(h.reasons) == 0 {
		f.checkAge(h)
	}

	if len(h.reasons) > 0 {
		f.hidden = append(f.hidden, h)
		return nil, false
	}
	return providers, true
}

// checkProviders looks up where the movie is available and returns the desired providers.
func (f *movieFilter) checkProviders(h *hiddenMovie) []string {
	h.providersChecked = true

	data, err := f.client.GetWatchProviders(h.movie.ID, f.region)
	if err != nil && !errors.Is(err, models.ErrNoProviderData) {
		h.reasons = append(h.reasons, availabilityUnknown)
		return nil
	}
	h.providers = data

	available, ok := filters.CheckAvailability(data, f.desiredProviders)
	if !ok {
		h.reasons = append(h.reasons, notOnProviders)
	}
	return available
}

func (f *movieFilter) checkAge(h *hiddenMovie) {
	h.ageChecked = true
	if f.age.Check(h.movie.ID) {
		return
	}
	if f.age.AgeLabel(h.movie.ID) != "" {
		h.reasons = append(h.reasons, ageTooHigh)
	} else {
		h.reasons = append(h.reasons, noAgeRating)
	}
}

// explain runs the checks that allows skipped, so that all reasons are known.
func (f *movieFilter) explain(h *hiddenMovie) {
	if !h.providersChecked {
		f.checkProviders(h)
	}
	if !h.ageChecked {
		f.checkAge(h)
	}
}

// printHidden prints how many movies were filtered out by which filter. With verbose it also
// lists the movies with the most votes, all reasons and where they are available.
func (f *movieFilter) printHidden(verbose bool) {
	if len(f.hidden) == 0 {
		return
	}

	counts := map[hideReason]int{}
	for _, h := range f.hidden {
		counts[h.reasons[0]]++ // every movie counts once, so the numbers add up
	}
	summary := make([]display.HiddenCount, 0, len(counts))
	for reason := tooFewVotes; reason <= noAgeRating; reason++ {
		if n := counts[reason]; n > 0 {
			summary = append(summary, display.HiddenCount{Count: n, Reason: f.summaryText(reason)})
		}
	}
	sort.SliceStable(summary, func(i, j int) bool { return summary[i].Count > summary[j].Count })
	display.PrintHiddenSummary(len(f.hidden), summary)

	if !verbose {
		fmt.Println("Add -v to list them.")
		return
	}

	listed := append([]*hiddenMovie(nil), f.hidden...)
	sort.SliceStable(listed, func(i, j int) bool { return listed[i].movie.VoteCount > listed[j].movie.VoteCount })
	if len(listed) > maxHiddenMovies {
		listed = listed[:maxHiddenMovies]
	}

	rows := make([]display.HiddenMovie, len(listed))
	for i, h := range listed {
		f.explain(h)
		nowhere := len(h.providers.Flatrate)+len(h.providers.Rent)+len(h.providers.Buy) == 0
		var reasons []string
		for _, reason := range h.reasons {
			if reason == notOnProviders && nowhere && len(h.reasons) > 1 {
				continue // the row already ends with "not available in ..."
			}
			reasons = append(reasons, f.rowText(reason, h.movie.ID))
		}
		rows[i] = display.HiddenMovie{
			Title:   strings.TrimSpace(h.movie.GetTitle() + " " + h.movie.GetYear()),
			Rating:  h.movie.VoteAverage,
			Votes:   h.movie.VoteCount,
			Reasons: reasons,
			Watch:   f.watchText(h),
		}
	}
	display.PrintHiddenMovies(rows, len(f.hidden)-len(rows))
}

// summaryText describes a reason in the summary, including the limit that applied.
func (f *movieFilter) summaryText(reason hideReason) string {
	switch reason {
	case tooFewVotes:
		return fmt.Sprintf("too few votes (min. %d)", f.minVotes)
	case ratingTooLow:
		return fmt.Sprintf("rating too low (min. %.1f)", f.minRating)
	case otherGenre:
		return fmt.Sprintf("other genre than %s", f.genre)
	case notOnProviders:
		return "not on your providers"
	case availabilityUnknown:
		return "availability unknown (request failed)"
	case ageTooHigh:
		return fmt.Sprintf("age rating too high (max. %d)", f.age.MaxAge)
	default:
		return "no age rating (use --include-unrated to show them)"
	}
}

// rowText describes a reason in the row of a single movie.
func (f *movieFilter) rowText(reason hideReason, movieID int) string {
	switch reason {
	case tooFewVotes:
		return "too few votes"
	case ratingTooLow:
		return "rating too low"
	case otherGenre:
		return "other genre"
	case notOnProviders:
		return "not on your providers"
	case availabilityUnknown:
		return "availability unknown"
	case ageTooHigh:
		return "age rating " + f.age.AgeLabel(movieID)
	default:
		return "no age rating"
	}
}

// watchText lists where a movie is available, e.g. "WOW · rent: Apple TV, Amazon Video +2".
func (f *movieFilter) watchText(h *hiddenMovie) string {
	for _, reason := range h.reasons {
		if reason == availabilityUnknown {
			return ""
		}
	}

	var parts []string
	if len(h.providers.Flatrate) > 0 {
		parts = append(parts, shortProviderList(h.providers.Flatrate))
	}
	if len(h.providers.Rent) > 0 {
		parts = append(parts, "rent: "+shortProviderList(h.providers.Rent))
	} else if len(h.providers.Buy) > 0 {
		parts = append(parts, "buy: "+shortProviderList(h.providers.Buy))
	}
	if len(parts) == 0 {
		return "not available in " + strings.ToUpper(f.region)
	}
	return strings.Join(parts, " · ")
}

// shortProviderList names the first two providers and the number of the others.
func shortProviderList(providers []models.Provider) string {
	const maxNames = 2
	names := make([]string, 0, maxNames)
	for i := 0; i < len(providers) && i < maxNames; i++ {
		names = append(names, providers[i].ProviderName)
	}
	list := strings.Join(names, ", ")
	if more := len(providers) - maxNames; more > 0 {
		list += fmt.Sprintf(" +%d", more)
	}
	return list
}
