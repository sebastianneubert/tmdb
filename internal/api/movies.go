package api

import (
	"fmt"
	"net/url"
	"strconv"

	"github.com/sebastianneubert/tmdb/internal/models"
)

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
