package api

import (
	"net/url"
	"strconv"
	"strings"

	"github.com/sebastianneubert/tmdb/internal/models"
)

// DiscoverMovies returns a page of the movies that match the query.
func (c *Client) DiscoverMovies(page int, query models.DiscoverQuery) (*models.DiscoverResponse, error) {
	params := discoverParams(page, query)
	if query.Year > 0 {
		params.Set("primary_release_year", strconv.Itoa(query.Year))
	}
	if len(query.Certifications) > 0 {
		params.Set("certification_country", query.Region)
		params.Set("certification", strings.Join(query.Certifications, "|"))
	}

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

// DiscoverShows returns a page of the TV shows that match the query.
func (c *Client) DiscoverShows(page int, query models.DiscoverQuery) (*models.ShowDiscoverResponse, error) {
	req, err := c.createRequest("/discover/tv", discoverParams(page, query))
	if err != nil {
		return nil, err
	}

	var response models.ShowDiscoverResponse
	if err := c.doRequest(req, &response); err != nil {
		return nil, err
	}

	return &response, nil
}

func discoverParams(page int, query models.DiscoverQuery) url.Values {
	ids := make([]string, len(query.ProviderIDs))
	for i, id := range query.ProviderIDs {
		ids[i] = strconv.Itoa(id)
	}

	params := url.Values{}
	params.Set("page", strconv.Itoa(page))
	params.Set("language", query.Language)
	params.Set("sort_by", string(query.SortBy))
	params.Set("watch_region", query.Region)
	params.Set("with_watch_providers", strings.Join(ids, "|")) // | = or
	params.Set("with_watch_monetization_types", "flatrate")
	if query.MinRating > 0 {
		params.Set("vote_average.gte", strconv.FormatFloat(query.MinRating, 'f', 3, 64))
	}
	if query.MinVotes > 0 {
		params.Set("vote_count.gte", strconv.Itoa(query.MinVotes))
	}
	if query.GenreID > 0 {
		params.Set("with_genres", strconv.Itoa(query.GenreID))
	}
	return params
}
