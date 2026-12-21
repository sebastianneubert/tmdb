package commands

import (
	"github.com/sebastianneubert/tmdb/internal/api"
	"github.com/sebastianneubert/tmdb/internal/models"
)

// Client is the part of the TMDb API the commands use. *api.Client implements it;
// tests replace it with a fake via newClient.
type Client interface {
	GetGenres(language string) (*models.GenreListResponse, error)
	GetTopRatedMovies(page int, language string) (*models.DiscoverResponse, error)
	GetTopRatedMoviesByYear(page int, language string, year, minVotes int) (*models.DiscoverResponse, error)
	GetPopularMovies(page int, language string) (*models.DiscoverResponse, error)
	SearchMovie(query, language, region string) (*models.DiscoverResponse, error)
	GetWatchProviders(movieID int, region string) (models.RegionProviders, error)
	GetReleaseDates(movieID int) (*models.ReleaseDatesResponse, error)
	GetExternalIDs(movieID int) (models.ExternalIDs, error)
	GetEnglishTitle(movieID int) (string, error)
	GetRegionalTitle(movieID int, language string) (string, error)
	GetWatchProviderList(region string) (*models.ProviderListResponse, error)
	GetTopRatedShows(page int, language string) (*models.ShowDiscoverResponse, error)
	GetShowWatchProviders(showID int, region string) (models.RegionProviders, error)
	GetShowExternalIDs(showID int) (models.ShowExternalIDs, error)
	GetShowEnglishTitle(showID int) (string, error)
	SearchActor(name, language string) (*models.ActorSearchResponse, error)
	GetActorCredits(actorID int, language string) (*models.ActorCreditsResponse, error)
	GetPopularActors(language string, page int) (*models.ActorSearchResponse, error)
}

var _ Client = (*api.Client)(nil)

// newClient creates the API client for a command run. It is a variable so tests can inject a fake.
var newClient = func(apiKey string, timeout int) (Client, error) {
	c, err := api.NewClient(apiKey, timeout)
	if err != nil {
		return nil, err // do not wrap a nil *api.Client in a non-nil interface
	}
	return c, nil
}
