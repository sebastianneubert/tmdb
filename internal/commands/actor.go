package commands

import (
	"fmt"
	"sort"
	"strconv"

	"github.com/sebastianneubert/tmdb/internal/config"
	"github.com/sebastianneubert/tmdb/internal/display"
	"github.com/sebastianneubert/tmdb/internal/filters"
	"github.com/sebastianneubert/tmdb/internal/models"
	"github.com/sebastianneubert/tmdb/internal/processor"
	"github.com/spf13/cobra"
)

var (
	actorProviders      string
	actorRegion         string
	actorMinRating      float64
	actorMinVotes       int
	actorTimeout        int
	actorGenre          string
	actorList           bool
	actorMaxAge         int
	actorIncludeUnrated bool
	actorVerbose        bool
)

var actorCmd = &cobra.Command{
	Use:   "actor [name] [index]",
	Short: "Find an actor's filmography with streaming availability.",
	Args:  cobra.MaximumNArgs(2),
	RunE:  runActor,
	Long: `Search for an actor and display their movies with ratings and availability.
If no name is provided with --list flag, shows popular actors.
If search results have multiple matches, displays a list to choose from.
You can specify an index to select a specific actor from multiple results.
Movies are displayed with genres and filtered by region-specific titles.

Examples:
  tmdb actor
  tmdb actor "Leonardo DiCaprio"
  tmdb actor "Tom" 1
  tmdb actor "Megan Fox" 2
  tmdb actor "Tom Hanks" --genre Action
  tmdb actor "Tom Hanks" -v`,
}

func init() {
	actorCmd.Flags().StringVarP(&actorProviders, "providers", "p", config.DefaultProviders, "Comma-separated providers")
	actorCmd.Flags().StringVarP(&actorRegion, "region", "r", config.DefaultRegion, "Watch region")
	actorCmd.Flags().Float64Var(&actorMinRating, "min-rating", config.DefaultMinRating, "Minimum rating (inclusive, compared with one decimal)")
	actorCmd.Flags().IntVar(&actorMinVotes, "min-votes", config.DefaultMinVotes, "Minimum votes")
	actorCmd.Flags().IntVarP(&actorTimeout, "timeout", "T", config.DefaultTimeout, "Timeout in seconds")
	actorCmd.Flags().StringVar(&actorGenre, "genre", "", "Filter by genre (name in your language, English name or ID)")
	actorCmd.Flags().BoolVar(&actorList, "list", false, "List actors instead of fetching filmography")
	registerAgeFlags(actorCmd, &actorMaxAge, &actorIncludeUnrated)
	registerVerboseFlag(actorCmd, &actorVerbose)
}

func runActor(cmd *cobra.Command, args []string) error {
	cfg := config.Get()
	var actorName string
	var actorIndex int = -1

	if len(args) > 0 {
		actorName = args[0]
	}

	// Check if second argument is provided (actor index)
	if len(args) > 1 {
		var err error
		actorIndex, err = strconv.Atoi(args[1])
		if err != nil || actorIndex < 1 {
			return fmt.Errorf("invalid actor index: %s. Please provide a positive number (1, 2, 3, ...)", args[1])
		}
		// Convert to 0-based index
		actorIndex--
	}

	finalRegion := cfg.Region
	if cmd.Flags().Changed("region") {
		finalRegion = actorRegion
	}
	finalRegion = normalizeRegion(finalRegion)

	finalProviders := cfg.Providers
	if cmd.Flags().Changed("providers") {
		finalProviders = actorProviders
	}

	finalMinRating := cfg.MinRating
	if cmd.Flags().Changed("min-rating") {
		finalMinRating = actorMinRating
	}

	finalMinVotes := cfg.MinVotes
	if cmd.Flags().Changed("min-votes") {
		finalMinVotes = actorMinVotes
	}

	finalTimeout := cfg.Timeout
	if cmd.Flags().Changed("timeout") {
		finalTimeout = actorTimeout
	}

	finalMaxAge, finalIncludeUnrated := resolveAgeFlags(cmd, cfg, actorMaxAge, actorIncludeUnrated)

	client, err := newClient(cfg.APIKey, finalTimeout)
	if err != nil {
		return err
	}

	desiredProviders := filters.ParseProviders(finalProviders)
	ageFilter := processor.NewAgeFilter(client, finalRegion, finalMaxAge, finalIncludeUnrated)

	// Fetch genres for filtering
	genreList, genreMap, err := loadGenres(client, config.LanguageForRegion(finalRegion), actorGenre)
	if err != nil {
		return err
	}

	// Without a name, show the popular actors
	if actorName == "" {
		return displayPopularActors(client, config.LanguageForRegion(finalRegion))
	}

	display.Status("Searching for %s…", actorName)

	actorResults, err := client.SearchActor(actorName, config.LanguageForRegion(finalRegion))
	if err != nil {
		return fmt.Errorf("searching: %w", err)
	}

	if len(actorResults.Results) == 0 {
		display.PrintNothingFound(fmt.Sprintf("No actors found matching %q", actorName))
		return nil
	}

	// Sort all results by popularity (descending) so index matches displayed order
	sort.Slice(actorResults.Results, func(i, j int) bool {
		return actorResults.Results[i].Popularity > actorResults.Results[j].Popularity
	})

	// If actor index is provided, use it to select from sorted results
	if actorIndex >= 0 {
		if actorIndex >= len(actorResults.Results) {
			displayActorMatches(actorName, actorResults.Results)
			return fmt.Errorf("invalid actor index: %d. Found only %d actors matching %q (use 1-%d)",
				actorIndex+1, len(actorResults.Results), actorName, len(actorResults.Results))
		}
		actor := actorResults.Results[actorIndex]
		return displayActorFilmography(client, actor, finalRegion, finalProviders, finalMinRating, finalMinVotes, desiredProviders, actorGenre, genreList, genreMap, ageFilter)
	}

	// With --list, show the matching actors instead of a filmography
	if actorList {
		displayActorMatches(actorName, actorResults.Results)
		return nil
	}

	// If multiple results and no --list flag, let the user choose
	if len(actorResults.Results) > 1 {
		displayActorMatches(actorName, actorResults.Results)
		display.PrintHint(fmt.Sprintf("Show a filmography with its number: tmdb actor %q 1", actorName))
		return nil
	}

	// Proceed with single match
	actor := actorResults.Results[0]
	return displayActorFilmography(client, actor, finalRegion, finalProviders, finalMinRating, finalMinVotes, desiredProviders, actorGenre, genreList, genreMap, ageFilter)
}

// maxListedActors limits the lists of actors.
const maxListedActors = 15

// displayActorMatches lists the actors found for a name. They must be sorted by popularity.
func displayActorMatches(name string, actors []models.Actor) {
	description := fmt.Sprintf("%d actors found", len(actors))
	if len(actors) == 1 {
		description = "1 actor found"
	} else if len(actors) > maxListedActors {
		description += fmt.Sprintf(", the %d most popular", maxListedActors)
	}
	display.PrintListHeader("🎭", name, description)
	printActors(actors)
}

// printActors prints the first actors of the list, followed by an empty line.
func printActors(actors []models.Actor) {
	if len(actors) > maxListedActors {
		actors = actors[:maxListedActors]
	}
	rows := make([]display.ActorRow, len(actors))
	for i, a := range actors {
		rows[i] = display.ActorRow{Name: a.Name, Popularity: a.Popularity, TmdbID: a.ID}
		for _, movie := range a.KnownFor {
			if title := movie.GetTitle(); title != "" {
				rows[i].KnownFor = append(rows[i].KnownFor, title)
			}
		}
	}
	display.PrintActors(rows)
	display.Println()
}

func displayPopularActors(client Client, language string) error {
	display.Status("Fetching popular actors…")

	results, err := client.GetPopularActors(language, 1)
	if err != nil {
		return fmt.Errorf("fetching popular actors: %w", err)
	}

	if len(results.Results) == 0 {
		display.PrintNothingFound("No popular actors found")
		return nil
	}

	actors := results.Results
	sort.Slice(actors, func(i, j int) bool {
		return actors[i].Popularity > actors[j].Popularity
	})

	display.PrintListHeader("🎭", "Popular Actors", fmt.Sprintf("the %d most popular on TMDb", min(len(actors), maxListedActors)))
	printActors(actors)
	display.PrintHint(fmt.Sprintf("Show a filmography: tmdb actor %q", actors[0].Name))
	return nil
}

func displayActorFilmography(client Client, actor models.Actor, finalRegion, finalProviders string, finalMinRating float64, finalMinVotes int, desiredProviders map[string]bool, genreFilter string, genreList []models.Genre, genreMap map[string]int, ageFilter *processor.AgeFilter) error {
	info := display.SearchInfo{
		Icon:      "🎬",
		Title:     actor.Name,
		MinRating: finalMinRating,
		MinVotes:  finalMinVotes,
		Region:    finalRegion,
		Providers: finalProviders,
		Genre:     genreFilter,
	}
	if ageFilter != nil {
		info.MaxAge = ageFilter.MaxAge
		info.IncludeUnrated = ageFilter.IncludeUnrated
	}
	display.PrintHeader(info)
	display.Status("Fetching filmography…")

	credits, err := client.GetActorCredits(actor.ID, config.LanguageForRegion(finalRegion))
	if err != nil {
		return fmt.Errorf("fetching filmography: %w", err)
	}

	if len(credits.Cast) == 0 {
		display.PrintNothingFound("No movie credits found")
		return nil
	}

	resultsFound := 0
	filter := &movieFilter{
		client:           client,
		region:           finalRegion,
		minRating:        finalMinRating,
		minVotes:         finalMinVotes,
		desiredProviders: desiredProviders,
		genre:            genreFilter,
		genreMap:         genreMap,
		age:              ageFilter,
	}

	for i, movie := range credits.Cast {
		display.Status("Filtering %d/%d…", i+1, len(credits.Cast))
		availableProviders, ok := filter.allows(&movie)
		if !ok {
			continue
		}

		resultsFound++
		externalIDs, _ := client.GetExternalIDs(movie.ID)
		englishTitle, _ := client.GetEnglishTitle(movie.ID)
		if englishTitle == "" {
			englishTitle = movie.OriginalTitle
		}

		// Get region-specific title (e.g., DE -> de-DE)
		languageCode := config.LanguageForRegion(finalRegion)
		regionalTitle, _ := client.GetRegionalTitle(movie.ID, languageCode)
		if regionalTitle == "" {
			regionalTitle = movie.Title
		}

		genreNames := filters.GetGenreNames(movie.GenreIDs, genreList)

		display.DisplayMovie(display.MovieDisplay{
			Number:       resultsFound,
			Title:        regionalTitle,
			EnglishTitle: englishTitle,
			Year:         movie.GetYear(),
			Rating:       movie.VoteAverage,
			Votes:        movie.VoteCount,
			Providers:    availableProviders,
			TmdbID:       movie.ID,
			ImdbID:       externalIDs.ImdbID,
			Overview:     movie.Overview,
			Character:    movie.Character,
			Genres:       genreNames,
			AgeRating:    ageFilter.AgeLabel(movie.ID),
		})

		if resultsFound >= config.MaxResultsToDisplay {
			break
		}
	}

	display.PrintResult(resultsFound, filter.checked(resultsFound), "movies")
	filter.printNotChecked(resultsFound, len(credits.Cast))
	filter.printHidden(actorVerbose)
	return nil
}
