package commands

import (
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/sebastianneubert/tmdb/internal/config"
	"github.com/sebastianneubert/tmdb/internal/display"
	"github.com/sebastianneubert/tmdb/internal/filters"
	"github.com/sebastianneubert/tmdb/internal/models"
	"github.com/sebastianneubert/tmdb/internal/processor"
	"github.com/spf13/cobra"
)

// sortNames describes the sort orders in the header. The ratings are those of TMDb, its API
// has no IMDb ratings.
var sortNames = map[models.SortOrder]string{
	models.SortByRating:     "TMDb rating",
	models.SortByPopularity: "TMDb popularity",
}

// ratingMargin is subtracted from the minimum rating of a request, because 7.46 is shown as
// 7.5 and passes a minimum of 7.5. The exact check is filters.MeetsMinRating.
const ratingMargin = 0.05

// movieList describes a command that lists the movies of the user's streaming providers.
type movieList struct {
	icon   string
	title  string
	sortBy models.SortOrder
	year   int // 0 = all
}

// runMovieList runs the commands top and popular. TMDb applies all filters except the age
// limit: it accepts a movie if any of its age ratings is low enough, tmdb uses the strictest.
func runMovieList(cmd *cobra.Command, flags *MovieCommandFlags, list movieList) error {
	cfg := config.Get()
	region, providers, minRating, minVotes, timeout, genre := flags.Resolve(cmd, cfg)
	maxAge, includeUnrated := flags.ResolveAge(cmd, cfg)
	language := config.LanguageForRegion(region)

	client, err := newClient(cfg.APIKey, timeout)
	if err != nil {
		return err
	}

	genreList, genreMap, err := loadGenres(client, language, genre)
	if err != nil {
		return err
	}
	desiredProviders := filters.ParseProviders(providers)
	providerIDs, unknown, err := lookUpProviders(client.GetWatchProviderList, region, desiredProviders)
	if err != nil {
		return err
	}

	display.PrintHeader(display.SearchInfo{
		Icon:           list.icon,
		Title:          list.title,
		MinRating:      minRating,
		MinVotes:       minVotes,
		Region:         region,
		Providers:      providers,
		Genre:          genre,
		SortedBy:       sortNames[list.sortBy],
		MaxAge:         maxAge,
		IncludeUnrated: includeUnrated,
	})
	printUnknownProviders(region, unknown)

	ageFilter := processor.NewAgeFilter(region, maxAge, includeUnrated)
	movies := processor.NewMovieProcessor(client, processor.FilterConfig{
		MinRating:        minRating,
		MinVotes:         minVotes,
		Region:           region,
		GenreFilter:      genre,
		DesiredProviders: desiredProviders,
		GenreList:        genreList,
		GenreMap:         genreMap,
		AgeFilter:        ageFilter,
	})

	query := models.DiscoverQuery{
		Language:    language,
		Region:      region,
		ProviderIDs: providerIDs,
		SortBy:      list.sortBy,
		MinRating:   minRating - ratingMargin,
		MinVotes:    minVotes,
		GenreID:     genreID(genre, genreMap),
		Year:        list.year,
	}
	fetch := func(page int) (*models.DiscoverResponse, error) { return client.DiscoverMovies(page, query) }
	if list.sortBy == models.SortByRating {
		fetch = func(int) (*models.DiscoverResponse, error) {
			sorted, err := loadByRating(func(page int) ([]models.Movie, int, error) {
				resp, err := client.DiscoverMovies(page, query)
				if err != nil {
					return nil, 0, err
				}
				return resp.Results, resp.TotalPages, nil
			}, func(m models.Movie) float64 { return m.VoteAverage })
			return &models.DiscoverResponse{Page: 1, Results: sorted, TotalPages: 1}, err
		}
	}
	resultsFound := 0

	err = movies.Process(
		fetch,
		func(movie *models.Movie, details *models.MovieBundle, providers []string, genres []string) error {
			resultsFound++
			movieDisplay := display.NewMovieDisplay(resultsFound, movie, details, providers, genres)
			movieDisplay.AgeRating = ageFilter.AgeLabel(movie.ID)
			display.DisplayMovie(movieDisplay)
			return nil
		},
	)
	if err != nil {
		return fmt.Errorf("processing movies: %w", err)
	}

	display.PrintResult(resultsFound, 0, "movies")
	if skipped, reason := movies.Skipped(); skipped > 0 {
		display.PrintSkipped(skipped, "movies", reason)
	}
	if summary := ageFilter.Summary(); summary != "" {
		display.PrintHint(summary)
	}
	return nil
}

// loadByRating loads all pages that are searched and returns their titles sorted by rating, best
// first. TMDb sorts by a rating that can be slightly older than the one it returns, so a title
// can be on a later page than a worse one. Therefore nothing can be shown before all pages are
// loaded. It is an error if the first page fails, later ones only cause a warning.
func loadByRating[T any](fetch func(page int) (titles []T, totalPages int, err error), rating func(T) float64) ([]T, error) {
	var all []T
	totalPages := 1
	for page := 1; page <= min(totalPages, config.MaxPagesToSearch); page++ {
		display.Status("Fetching page %d…", page)
		titles, total, err := fetch(page)
		if err != nil {
			if page == 1 {
				return nil, err
			}
			display.Printf("Warning: Failed to fetch page %d: %v\n", page, err)
			continue
		}
		all = append(all, titles...)
		totalPages = total
	}

	sort.SliceStable(all, func(i, j int) bool { return rating(all[i]) > rating(all[j]) })
	return all, nil
}

// genreID returns the TMDb ID of a --genre value that loadGenres accepted, 0 = no filter.
func genreID(genre string, genreMap map[string]int) int {
	name := strings.ToLower(strings.TrimSpace(genre))
	if id, known := genreMap[name]; known {
		return id
	}
	id, _ := strconv.Atoi(name)
	return id
}

// lookUpProviders returns the TMDb IDs of the desired providers in a region and the names that
// match no provider there. One name can stand for several IDs. It is an error if no name
// matches, because no title could ever be found.
func lookUpProviders(fetch func(region string) (*models.ProviderListResponse, error), region string, desired map[string]bool) (ids []int, unknown []string, err error) {
	resp, err := fetch(region)
	if err != nil {
		return nil, nil, fmt.Errorf("fetching providers: %w", err)
	}

	for _, p := range resp.Results {
		if matchesProvider(p.Name, desired) {
			ids = append(ids, p.ID)
		}
	}
	unknown = unknownProviders(resp.Results, desired)

	if len(ids) == 0 {
		if len(unknown) == 0 {
			return nil, nil, errors.New("no streaming providers set, use --providers or run `tmdb init`")
		}
		return nil, nil, fmt.Errorf("none of your providers is known in %s: %s, run `tmdb providers --region %s` to list all",
			region, strings.Join(unknown, ", "), region)
	}
	return ids, unknown, nil
}

func printUnknownProviders(region string, unknown []string) {
	if len(unknown) > 0 {
		display.PrintWarning("Not known in " + region + ", ignored: " + strings.Join(unknown, ", "))
		display.Println()
	}
}
