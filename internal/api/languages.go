package api

import (
	"net/url"

	"github.com/sebastianneubert/tmdb/internal/models"
)

// GetTranslations returns the identifiers of all languages TMDb has texts for, e.g. "de-DE".
func (c *Client) GetTranslations() ([]string, error) {
	req, err := c.createRequest("/configuration/primary_translations", url.Values{})
	if err != nil {
		return nil, err
	}

	var response []string
	if err := c.doRequest(req, &response); err != nil {
		return nil, err
	}

	return response, nil
}

// GetLanguages returns the names of all languages TMDb knows.
func (c *Client) GetLanguages() ([]models.Language, error) {
	req, err := c.createRequest("/configuration/languages", url.Values{})
	if err != nil {
		return nil, err
	}

	var response []models.Language
	if err := c.doRequest(req, &response); err != nil {
		return nil, err
	}

	return response, nil
}
