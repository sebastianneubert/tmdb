package commands

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/sebastianneubert/tmdb/internal/filters"
	"github.com/sebastianneubert/tmdb/internal/models"
)

// englishLanguage is requested in addition to the user's language when --genre is used, so
// that the filter accepts the English genre names (Crime) as well as the local ones (Krimi).
const englishLanguage = "en"

// fetchGenres fetches the genre list in the given language. TMDb returns empty names for some
// languages (no), the English names are used for those. This costs one more request, its
// result is returned as well, so that it can be reused. It is nil if it was not needed.
func fetchGenres(client Client, language string) (genres []models.Genre, english *models.GenreListResponse, err error) {
	resp, err := client.GetGenres(language)
	if err != nil {
		return nil, nil, err
	}
	hasNoName := func(g models.Genre) bool { return g.Name == "" }
	if !slices.ContainsFunc(resp.Genres, hasNoName) {
		return resp.Genres, nil, nil
	}

	english, err = client.GetGenres(englishLanguage)
	if err != nil {
		return nil, nil, err
	}
	for i, genre := range resp.Genres {
		if genre.Name != "" {
			continue
		}
		if names := filters.GetGenreNames([]int{genre.ID}, english.Genres); len(names) > 0 {
			resp.Genres[i].Name = names[0]
		}
	}
	return slices.DeleteFunc(resp.Genres, hasNoName), english, nil
}

// loadGenres fetches the genre list from the TMDb API in the given language. It returns the
// list (for display) and a map from lower-case genre name to ID (for --genre).
//
// Without a genre filter a failed request is ignored: the movies are just shown without genres.
// With a filter the map also holds the English names, which costs one more request. IDs are the
// same in every language. An error is returned if the filter is a name that is not known,
// because no movie could ever match it.
func loadGenres(client Client, language, genreFilter string) ([]models.Genre, map[string]int, error) {
	genreMap := map[string]int{}

	genres, english, err := fetchGenres(client, language)
	if err == nil {
		genreMap = filters.BuildGenreMap(genres)
	}

	wanted := strings.ToLower(strings.TrimSpace(genreFilter))
	if wanted == "" {
		return genres, genreMap, nil
	}

	if !strings.EqualFold(language, englishLanguage) {
		var englishErr error
		if english == nil {
			english, englishErr = client.GetGenres(englishLanguage)
		}
		if englishErr == nil {
			for name, id := range filters.BuildGenreMap(english.Genres) {
				if _, taken := genreMap[name]; !taken {
					genreMap[name] = id
				}
			}
		} else if err == nil {
			err = englishErr
		}
	}

	if _, known := genreMap[wanted]; known {
		return genres, genreMap, nil
	}
	if _, numErr := strconv.Atoi(wanted); numErr == nil {
		return genres, genreMap, nil // IDs work without the map
	}
	if err != nil {
		return nil, nil, fmt.Errorf("cannot look up genre %q: %w", genreFilter, err)
	}
	return nil, nil, fmt.Errorf("unknown genre %q, run `tmdb config genres` to list all genres", genreFilter)
}
