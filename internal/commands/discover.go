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
	"github.com/sebastianneubert/tmdb/internal/parallel"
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

// runMovieList runs the commands top and popular. TMDb applies all filters, the age limit only
// roughly: it accepts a movie if any of its age ratings is low enough, tmdb uses the strictest.
func runMovieList(cmd *cobra.Command, flags *MovieCommandFlags, list movieList) error {
	cfg := commandConfig(cmd)
	providers, minRating, minVotes, timeout, genre := flags.Resolve(cmd, cfg)
	maxAge, includeUnrated := flags.ResolveAge(cmd, cfg)
	region, locale := cfg.Region, cfg.Locale()

	client, err := newClient(cfg.APIKey, timeout)
	if err != nil {
		return err
	}

	genreList, genreMap, err := loadGenres(client, locale.Language, genre)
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
		Language:         locale.Language,
		GenreFilter:      genre,
		DesiredProviders: desiredProviders,
		GenreList:        genreList,
		GenreMap:         genreMap,
		AgeFilter:        ageFilter,
	})

	query := models.DiscoverQuery{
		Language:    locale.Language,
		Region:      region,
		ProviderIDs: providerIDs,
		SortBy:      list.sortBy,
		MinRating:   minRating - ratingMargin,
		MinVotes:    minVotes,
		GenreID:     genreID(genre, genreMap),
		Year:        list.year,
	}
	if maxAge > 0 && !includeUnrated { // TMDb would leave out the unrated movies
		query.Certifications = filters.CertificationsUpToAge(maxAge)
	}

	loaded, total := 0, 0 // movies that match the query
	// Other pages than the first one can be requested at the same time, so they must not change
	// any variables here.
	fetch := func(page int) (*models.DiscoverResponse, error) {
		resp, err := client.DiscoverMovies(page, query)
		if err == nil && page == 1 && len(resp.Results) == 0 && len(query.Certifications) > 0 {
			// TMDb may know no age ratings of this region. Without them the age filter can
			// at least tell how many movies it hides and why.
			query.Certifications = nil
			resp, err = client.DiscoverMovies(page, query)
		}
		if err == nil && page == 1 {
			total = resp.TotalResults
		}
		return resp, err
	}
	if list.sortBy == models.SortByRating {
		fetchPage := fetch
		fetch = func(int) (*models.DiscoverResponse, error) {
			sorted, err := loadByRating(func(page int) ([]models.Movie, int, error) {
				resp, err := fetchPage(page)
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
		func(page int) (*models.DiscoverResponse, error) {
			resp, err := fetch(page)
			if err == nil {
				loaded += len(resp.Results)
			}
			return resp, err
		},
		func(movie *models.Movie, details *models.MovieBundle, providers []string, genres []string) error {
			resultsFound++
			movieDisplay := display.NewMovieDisplay(resultsFound, movie, details, locale, providers, genres)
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
	if len(query.Certifications) > 0 {
		// TMDb already left out most of the movies, so their number is not known.
		display.PrintHint("Movies without age rating are hidden, add --include-unrated to show them.")
	} else if summary := ageFilter.Summary(); summary != "" {
		display.PrintHint(summary)
	}
	if rest := total - loaded; rest > 0 && resultsFound < config.MaxResultsToDisplay {
		display.PrintHint(fmt.Sprintf("Stopped after %d movies, %d more not checked.", loaded, rest))
	}
	return nil
}

// loadByRating loads all pages that are searched and returns their titles sorted by rating, best
// first. TMDb sorts by a rating that can be slightly older than the one it returns, so a title
// can be on a later page than a worse one. Therefore nothing can be shown before all pages are
// loaded. It is an error if the first page fails, later ones only cause a warning. They are
// requested at the same time.
func loadByRating[T any](fetch func(page int) (titles []T, totalPages int, err error), rating func(T) float64) ([]T, error) {
	display.Status("Fetching page 1…")
	all, totalPages, err := fetch(1)
	if err != nil {
		return nil, err
	}

	var numbers []int
	for page := 2; page <= min(totalPages, config.MaxPagesToSearch); page++ {
		numbers = append(numbers, page)
	}
	pages := parallel.NewAhead(numbers, func(page int) ([]T, error) {
		titles, _, err := fetch(page)
		return titles, err
	})
	for i, page := range numbers {
		display.Status("Fetching page %d…", page)
		titles, err := pages.Next(len(numbers) - i)
		if err != nil {
			display.Printf("Warning: Failed to fetch page %d: %v\n", page, err)
			continue
		}
		all = append(all, titles...)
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
			return nil, nil, errors.New("no streaming providers set, use --providers or run `tmdb config set providers`")
		}
		return nil, nil, fmt.Errorf("none of your providers is known in %s: %s, run `tmdb config providers --region %s` to list all",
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
