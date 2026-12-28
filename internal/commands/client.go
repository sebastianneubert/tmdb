package commands

import (
	"github.com/sebastianneubert/tmdb/internal/api"
	"github.com/sebastianneubert/tmdb/internal/config"
	"github.com/sebastianneubert/tmdb/internal/models"
)

// Client is the part of the TMDb API the commands use. *api.Client implements it;
// tests replace it with a fake via newClient. It is used by several goroutines.
type Client interface {
	GetGenres(language string) (*models.GenreListResponse, error)
	DiscoverMovies(page int, query models.DiscoverQuery) (*models.DiscoverResponse, error)
	SearchMovie(query, language, region string) (*models.DiscoverResponse, error)
	GetMovieBundle(movieID int, language string) (*models.MovieBundle, error)
	GetWatchProviderList(region string) (*models.ProviderListResponse, error)
	GetShowWatchProviderList(region string) (*models.ProviderListResponse, error)
	DiscoverShows(page int, query models.DiscoverQuery) (*models.ShowDiscoverResponse, error)
	GetShowBundle(showID int, language string) (*models.ShowBundle, error)
	SearchActor(name, language string) (*models.ActorSearchResponse, error)
	GetActorCredits(actorID int, language string) (*models.ActorCreditsResponse, error)
	GetTranslations() ([]string, error)
	GetLanguages() ([]models.Language, error)
	GetRegions() (*models.RegionListResponse, error)
	GetPopularActors(language string, page int) (*models.ActorSearchResponse, error)
}

var _ Client = (*api.Client)(nil)

// newClient creates the API client for a command run. It is a variable so tests can inject a fake.
var newClient = func(apiKey string, timeout int) (Client, error) {
	cacheDir, err := config.CacheDir()
	if err != nil {
		cacheDir = "" // works without a cache
	}
	c, err := api.NewClient(apiKey, timeout, api.WithCache(cacheDir, globalNoCache))
	if err != nil {
		return nil, err // do not wrap a nil *api.Client in a non-nil interface
	}
	return c, nil
}
