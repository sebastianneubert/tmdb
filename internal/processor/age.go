package processor

import (
	"fmt"
	"strings"

	"github.com/sebastianneubert/tmdb/internal/filters"
	"github.com/sebastianneubert/tmdb/internal/models"
)

// AgeFilter hides movies whose age recommendation in a region is above MaxAge.
// All methods are safe to call on a nil *AgeFilter, which means "no age filter".
type AgeFilter struct {
	MaxAge         int
	IncludeUnrated bool
	Region         string

	ages          map[int]int // ages found by Allows, used for display
	hiddenTooOld  int
	hiddenUnrated int
}

// NewAgeFilter creates an age filter for the certifications of a region.
// It returns nil if maxAge <= 0, i.e. if the filter is switched off.
func NewAgeFilter(region string, maxAge int, includeUnrated bool) *AgeFilter {
	if maxAge <= 0 {
		return nil
	}
	return &AgeFilter{MaxAge: maxAge, IncludeUnrated: includeUnrated, Region: region}
}

// Enabled reports whether the filter does anything.
func (f *AgeFilter) Enabled() bool {
	return f != nil && f.MaxAge > 0
}

// Allows reports whether the movie may be shown and counts hidden movies for Summary.
func (f *AgeFilter) Allows(movie *models.MovieBundle) bool {
	if f.Check(movie) {
		return true
	}

	if _, known := f.ages[movie.ID]; known {
		f.hiddenTooOld++
	} else {
		f.hiddenUnrated++
	}
	return false
}

// Check is Allows without counting the movie for Summary.
func (f *AgeFilter) Check(movie *models.MovieBundle) bool {
	if !f.Enabled() {
		return true
	}

	age, known := filters.CertificationAgeForRegion(&movie.ReleaseDates, f.Region)
	if known {
		if f.ages == nil {
			f.ages = make(map[int]int)
		}
		f.ages[movie.ID] = age
	}

	return filters.MeetsAgeLimit(age, known, f.MaxAge, f.IncludeUnrated)
}

// AgeLabel returns the age recommendation of a movie as shown in the output (e.g. "12+").
// It is "" if the filter is off or the age of the movie is not known, so callers can
// simply skip empty labels. Ages are only known for movies that went through Allows or Check.
func (f *AgeFilter) AgeLabel(movieID int) string {
	if f == nil {
		return ""
	}
	age, ok := f.ages[movieID]
	if !ok {
		return ""
	}
	return fmt.Sprintf("%d+", age)
}

// Summary describes how many movies the filter hid, or "" if it is off or hid none.
func (f *AgeFilter) Summary() string {
	if !f.Enabled() {
		return ""
	}

	var parts []string
	if f.hiddenTooOld > 0 {
		parts = append(parts, fmt.Sprintf("%d hidden as too old", f.hiddenTooOld))
	}
	if f.hiddenUnrated > 0 {
		parts = append(parts, fmt.Sprintf("%d hidden without age rating (add --include-unrated to show them)", f.hiddenUnrated))
	}
	return strings.Join(parts, " · ")
}
