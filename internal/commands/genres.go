package commands

import (
	"strings"

	"github.com/sebastianneubert/tmdb/internal/filters"
	"github.com/sebastianneubert/tmdb/internal/models"
)

// englishLanguage is requested in addition to the user's language when --genre is used, so
// that the filter accepts the English genre names (Crime) as well as the local ones (Krimi).
const englishLanguage = "en-US"

// LoadGenres fetches the genre list from the TMDb API in the given language. It returns the
// list (for display) and a map from lower-case genre name to ID (for --genre). The map holds
// the names in the given language and, if withEnglishNames is set, the English names (which
// costs one more request, so only ask for them when a genre filter is used). IDs are the same
// in every language. It returns empty values if the API call fails (no crash, the genre
// functions are just skipped).
func LoadGenres(client Client, language string, withEnglishNames bool) ([]models.Genre, map[string]int) {
	genreResp, err := client.GetGenres(language)
	if err != nil {
		return []models.Genre{}, map[string]int{}
	}
	genreMap := filters.BuildGenreMap(genreResp.Genres)

	if withEnglishNames && !strings.EqualFold(language, englishLanguage) {
		if english, err := client.GetGenres(englishLanguage); err == nil {
			for name, id := range filters.BuildGenreMap(english.Genres) {
				if _, taken := genreMap[name]; !taken {
					genreMap[name] = id
				}
			}
		}
	}
	return genreResp.Genres, genreMap
}
