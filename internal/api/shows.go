package api

import (
	"fmt"
	"net/url"

	"github.com/sebastianneubert/tmdb/internal/models"
)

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
