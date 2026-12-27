package api

import (
	"fmt"
	"net/url"
	"strconv"

	"github.com/sebastianneubert/tmdb/internal/models"
)

func (c *Client) GetTopRatedMovies(page int, language string) (*models.DiscoverResponse, error) {
	params := url.Values{}
	params.Set("page", strconv.Itoa(page))
	params.Set("language", language)

	req, err := c.createRequest("/movie/top_rated", params)
	if err != nil {
		return nil, err
	}

	var response models.DiscoverResponse
	if err := c.doRequest(req, &response); err != nil {
		return nil, err
	}

	return &response, nil
}

// GetTopRatedMoviesByYear returns the best-rated movies of a release year.
// /movie/top_rated has no year filter, so this uses /discover/movie instead.
func (c *Client) GetTopRatedMoviesByYear(page int, language string, year, minVotes int) (*models.DiscoverResponse, error) {
	params := url.Values{}
	params.Set("page", strconv.Itoa(page))
	params.Set("language", language)
	params.Set("sort_by", "vote_average.desc")
	params.Set("vote_count.gte", strconv.Itoa(minVotes))
	params.Set("primary_release_year", strconv.Itoa(year))

	req, err := c.createRequest("/discover/movie", params)
	if err != nil {
		return nil, err
	}

	var response models.DiscoverResponse
	if err := c.doRequest(req, &response); err != nil {
		return nil, err
	}

	return &response, nil
}

func (c *Client) GetPopularMovies(page int, language string) (*models.DiscoverResponse, error) {
	params := url.Values{}
	params.Set("page", strconv.Itoa(page))
	params.Set("language", language)

	req, err := c.createRequest("/movie/popular", params)
	if err != nil {
		return nil, err
	}

	var response models.DiscoverResponse
	if err := c.doRequest(req, &response); err != nil {
		return nil, err
	}

	return &response, nil
}

// GetMovieBundle returns the title of a movie in the given language together with its streaming
// providers, external IDs, age certifications and translations in a single request.
func (c *Client) GetMovieBundle(movieID int, language string) (*models.MovieBundle, error) {
	params := url.Values{}
	params.Set("language", language)
	params.Set("append_to_response", "watch/providers,external_ids,release_dates,translations")

	req, err := c.createRequest(fmt.Sprintf("/movie/%d", movieID), params)
	if err != nil {
		return nil, err
	}

	var response models.MovieBundle
	if err := c.doRequest(req, &response); err != nil {
		return nil, err
	}

	return &response, nil
}

func (c *Client) SearchMovie(query string, language string, region string) (*models.DiscoverResponse, error) {
	params := url.Values{}
	params.Set("query", query)
	params.Set("language", language)
	params.Set("include_adult", "true")
	params.Set("region", region)

	// initialize the response with the first page
	finalResponse := &models.DiscoverResponse{
		Page:         0,
		Results:      []models.Movie{},
		TotalPages:   0,
		TotalResults: 0,
	}

	req, err := c.createRequest("/search/movie", params)
	if err != nil {
		return nil, err
	}

	var response models.DiscoverResponse
	if err := c.doRequest(req, &response); err != nil {
		return nil, err
	}

	finalResponse.Results = append(finalResponse.Results, response.Results...)
	finalResponse.TotalPages = response.TotalPages
	finalResponse.TotalResults = response.TotalResults

	for page := 2; page <= finalResponse.TotalPages; page++ {
		if page > 20 {
			break
		}

		params.Set("page", strconv.Itoa(page))

		req, err := c.createRequest("/search/movie", params)
		if err != nil {
			return nil, err
		}

		var response models.DiscoverResponse
		if err := c.doRequest(req, &response); err != nil {
			return nil, err
		}

		finalResponse.Results = append(finalResponse.Results, response.Results...)
	}

	return finalResponse, nil
}

func (c *Client) GetGenres(language string) (*models.GenreListResponse, error) {
	params := url.Values{}
	params.Set("language", language)

	req, err := c.createRequest("/genre/movie/list", params)
	if err != nil {
		return nil, err
	}

	var response models.GenreListResponse
	if err := c.doRequest(req, &response); err != nil {
		return nil, err
	}

	return &response, nil
}

func (c *Client) GetMovieDetails(movieID int, language string) (*models.Movie, error) {
	apiPath := fmt.Sprintf("/movie/%d", movieID)
	params := url.Values{}
	params.Set("language", language)

	req, err := c.createRequest(apiPath, params)
	if err != nil {
		return nil, err
	}

	var movie models.Movie
	if err := c.doRequest(req, &movie); err != nil {
		return nil, err
	}

	return &movie, nil
}
