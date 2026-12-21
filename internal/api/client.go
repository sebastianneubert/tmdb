package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"time"

	"github.com/sebastianneubert/tmdb/internal/config"
)

const baseURL = "https://api.themoviedb.org/3"

type Client struct {
	apiKey     string
	httpClient *http.Client
	timeout    time.Duration
}

func NewClient(apiKey string, timeout int) (*Client, error) {
	if apiKey == "" {
		return nil, fmt.Errorf("TMDB_API_KEY is required")
	}

	return &Client{
		apiKey:     apiKey,
		httpClient: &http.Client{Timeout: time.Duration(timeout) * time.Second},
		timeout:    time.Duration(timeout) * time.Second,
	}, nil
}

func (c *Client) createRequest(apiPath string, params url.Values) (*http.Request, error) {
	params.Set("api_key", c.apiKey)
	fullURL := fmt.Sprintf("%s%s?%s", baseURL, apiPath, params.Encode())

	req, err := http.NewRequest("GET", fullURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Add("Accept", "application/json")
	return req, nil
}

func (c *Client) doRequest(req *http.Request, target interface{}) error {
	cfg := config.Get()

	resp, err := c.httpClient.Do(req)
	if err != nil {
		// url.Error contains the full URL including the api_key query parameter.
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			err = urlErr.Err
		}
		return fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response body: %w", err)
	}

	if cfg.DEBUG {
		debugDump(bodyBytes)
	}

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("API returned status %d: %s", resp.StatusCode, string(bodyBytes))
	}

	if err := json.Unmarshal(bodyBytes, target); err != nil {
		return fmt.Errorf("failed to decode response: %w", err)
	}

	return nil
}

// debugDump prints the raw response to stderr so it does not pollute piped stdout.
func debugDump(body []byte) {
	var raw interface{}
	if err := json.Unmarshal(body, &raw); err == nil {
		if pretty, err := json.MarshalIndent(raw, "", "  "); err == nil {
			body = pretty
		}
	}
	fmt.Fprintf(os.Stderr, "--- API Response Body ---\n%s\n-------------------------\n", body)
}
