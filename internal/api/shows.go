package api

import (
	"fmt"
	"net/url"
	"strconv"

	"github.com/sebastianneubert/tmdb/internal/models"
)

func (c *Client) GetTopRatedShows(page int, language string) (*models.ShowDiscoverResponse, error) {
	params := url.Values{}
	params.Set("page", strconv.Itoa(page))
	params.Set("language", language)

	req, err := c.createRequest("/tv/top_rated", params)
	if err != nil {
		return nil, err
	}

	var response models.ShowDiscoverResponse
	if err := c.doRequest(req, &response); err != nil {
		return nil, err
	}

	return &response, nil
}

// GetShowBundle returns the name of a show in the given language together with its streaming
// providers, external IDs and translations in a single request.
func (c *Client) GetShowBundle(showID int, language string) (*models.ShowBundle, error) {
	params := url.Values{}
	params.Set("language", language)
	params.Set("append_to_response", "watch/providers,external_ids,translations")

	req, err := c.createRequest(fmt.Sprintf("/tv/%d", showID), params)
	if err != nil {
		return nil, err
	}

	var response models.ShowBundle
	if err := c.doRequest(req, &response); err != nil {
		return nil, err
	}

	return &response, nil
}
