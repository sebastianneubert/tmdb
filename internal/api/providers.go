package api

import (
	"net/url"

	"github.com/sebastianneubert/tmdb/internal/models"
)

// GetWatchProviderList returns all movie streaming providers TMDb knows for a region.
func (c *Client) GetWatchProviderList(region string) (*models.ProviderListResponse, error) {
	return c.providerList("/watch/providers/movie", region)
}

// GetShowWatchProviderList is GetWatchProviderList for TV shows.
func (c *Client) GetShowWatchProviderList(region string) (*models.ProviderListResponse, error) {
	return c.providerList("/watch/providers/tv", region)
}

func (c *Client) providerList(apiPath, region string) (*models.ProviderListResponse, error) {
	params := url.Values{}
	params.Set("watch_region", region)

	req, err := c.createRequest(apiPath, params)
	if err != nil {
		return nil, err
	}

	var response models.ProviderListResponse
	if err := c.doRequest(req, &response); err != nil {
		return nil, err
	}

	return &response, nil
}

// GetRegions returns all regions TMDb has streaming providers for.
func (c *Client) GetRegions() (*models.RegionListResponse, error) {
	req, err := c.createRequest("/watch/providers/regions", url.Values{})
	if err != nil {
		return nil, err
	}

	var response models.RegionListResponse
	if err := c.doRequest(req, &response); err != nil {
		return nil, err
	}

	return &response, nil
}
