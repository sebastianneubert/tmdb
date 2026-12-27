package filters

import (
	"strconv"
	"strings"

	"github.com/sebastianneubert/tmdb/internal/models"
)

func MeetsRatingCriteria(voteAverage float64, voteCount int, minRating float64, minVotes int) bool {
	return MeetsMinRating(voteAverage, minRating) && voteCount >= minVotes
}

// MeetsMinRating reports whether a rating reaches the minimum. Ratings are shown with one
// decimal, so 7.46 counts as 7.5: a movie shown as 7.5 passes a minimum of 7.5.
func MeetsMinRating(voteAverage, minRating float64) bool {
	if voteAverage >= minRating {
		return true
	}
	// Format it like the output does, because math.Round treats some values differently.
	shown, err := strconv.ParseFloat(strconv.FormatFloat(voteAverage, 'f', 1, 64), 64)
	return err == nil && shown >= minRating
}

func ParseProviders(input string) map[string]bool {
	parts := strings.Split(input, ",")
	providerMap := make(map[string]bool)
	for _, part := range parts {
		key := strings.ToLower(strings.TrimSpace(part))
		providerMap[key] = true
	}
	return providerMap
}

func CheckAvailability(providerData models.RegionProviders, desiredProviders map[string]bool) ([]string, bool) {
	available := []string{}

	for _, p := range providerData.Flatrate {
		if isProviderMatched(p.ProviderName, desiredProviders) {
			available = append(available, p.ProviderName)
		}
	}

	return available, len(available) > 0
}

// normalizeProvider makes different spellings of a provider comparable: "Disney Plus",
// "DisneyPlus" and "Disney+" are all "disneyplus".
func normalizeProvider(name string) string {
	return strings.NewReplacer(" ", "", "+", "plus").Replace(strings.ToLower(name))
}

func isProviderMatched(providerName string, desiredProviders map[string]bool) bool {
	provider := normalizeProvider(providerName)

	for name := range desiredProviders {
		desired := normalizeProvider(name)
		if desired == "amazon" || desired == "amazonprime" {
			if strings.Contains(provider, "amazonprimevideo") {
				return true
			}
		} else if desired == provider {
			return true
		}
	}

	return false
}

func FilterByGenre(movie *models.Movie, desiredGenre string, genreMap map[string]int) bool {
	if desiredGenre == "" {
		return true // No filter
	}

	desiredGenreLower := strings.ToLower(strings.TrimSpace(desiredGenre))

	// Check if it's a genre ID (numeric)
	if genreID, err := strconv.Atoi(desiredGenreLower); err == nil {
		// Check by ID in GenreIDs array
		for _, id := range movie.GenreIDs {
			if id == genreID {
				return true
			}
		}
		// Check by ID in Genres array
		for _, genre := range movie.Genres {
			if genre.ID == genreID {
				return true
			}
		}
		return false
	}

	// Check by name in Genres array
	for _, genre := range movie.Genres {
		if strings.ToLower(genre.Name) == desiredGenreLower {
			return true
		}
	}

	// Check by name using genre map and GenreIDs
	if genreID, exists := genreMap[desiredGenreLower]; exists {
		for _, id := range movie.GenreIDs {
			if id == genreID {
				return true
			}
		}
	}

	return false
}

// BuildGenreMap creates a map of genre names to IDs for quick lookup
func BuildGenreMap(genres []models.Genre) map[string]int {
	genreMap := make(map[string]int)
	for _, genre := range genres {
		genreMap[strings.ToLower(genre.Name)] = genre.ID
	}
	return genreMap
}

// GetGenreNames converts genre IDs to names using a genre map
func GetGenreNames(genreIDs []int, genres []models.Genre) []string {
	idToName := make(map[int]string)
	for _, genre := range genres {
		idToName[genre.ID] = genre.Name
	}

	names := make([]string, 0, len(genreIDs))
	for _, id := range genreIDs {
		if name, exists := idToName[id]; exists {
			names = append(names, name)
		}
	}
	return names
}
