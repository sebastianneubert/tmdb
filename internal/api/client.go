package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/sebastianneubert/tmdb/internal/config"
	"github.com/sebastianneubert/tmdb/internal/parallel"
)

type Client struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
	timeout    time.Duration
	cache      *cache // nil = no cache
	pacer      pacer
}

// Option customizes a Client.
type Option func(*Client)

// WithBaseURL overrides the API base URL. An empty value keeps the default.
func WithBaseURL(u string) Option {
	return func(c *Client) {
		if u = strings.TrimRight(strings.TrimSpace(u), "/"); u != "" {
			c.baseURL = u
		}
	}
}

// NewClient creates a client. The base URL comes from the config (API_BASE_URL)
// and defaults to config.DefaultAPIBaseURL; options are applied last.
func NewClient(apiKey string, timeout int, opts ...Option) (*Client, error) {
	if apiKey == "" {
		return nil, fmt.Errorf("TMDB_API_KEY is required")
	}

	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.MaxIdleConnsPerHost = parallel.Limit // without HTTP/2 every request needs a connection

	c := &Client{
		baseURL:    config.DefaultAPIBaseURL,
		apiKey:     apiKey,
		httpClient: &http.Client{Timeout: time.Duration(timeout) * time.Second, Transport: transport},
		timeout:    time.Duration(timeout) * time.Second,
	}
	WithBaseURL(config.Get().BaseURL)(c)
	for _, o := range opts {
		o(c)
	}
	return c, nil
}

func (c *Client) createRequest(apiPath string, params url.Values) (*http.Request, error) {
	params.Set("api_key", c.apiKey)
	fullURL := fmt.Sprintf("%s%s?%s", c.baseURL, apiPath, params.Encode())

	req, err := http.NewRequest("GET", fullURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Add("Accept", "application/json")
	return req, nil
}

func (c *Client) doRequest(req *http.Request, target interface{}) error {
	debug := config.Get().DEBUG
	address := req.URL.String()

	if body, ok := c.cache.load(address); ok && json.Unmarshal(body, target) == nil {
		if debug {
			debugDump("Saved API Response Body", body)
		}
		return nil
	}

	resp, err := c.send(req)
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

	if debug {
		debugDump("API Response Body", bodyBytes)
	}

	if resp.StatusCode != http.StatusOK {
		return statusError(resp.StatusCode, bodyBytes)
	}

	if err := json.Unmarshal(bodyBytes, target); err != nil {
		return fmt.Errorf("failed to decode response: %w", err)
	}
	c.cache.save(address, bodyBytes, resp.Header)

	return nil
}

// statusError describes a failed request with TMDb's explanation, or with the name of the status
// if the body has none (e.g. the HTML page of a proxy). DEBUG shows the complete body.
func statusError(status int, body []byte) error {
	var response struct {
		StatusMessage string `json:"status_message"`
	}
	message := http.StatusText(status)
	if err := json.Unmarshal(body, &response); err == nil && response.StatusMessage != "" {
		message = response.StatusMessage
	}
	if message == "" { // not a standard status, e.g. 520 to 527 of Cloudflare
		return fmt.Errorf("API returned status %d", status)
	}
	return fmt.Errorf("API returned status %d: %s", status, message)
}

// debugDump prints the raw response to stderr so it does not pollute piped stdout.
func debugDump(title string, body []byte) {
	var raw interface{}
	if err := json.Unmarshal(body, &raw); err == nil {
		if pretty, err := json.MarshalIndent(raw, "", "  "); err == nil {
			body = pretty
		}
	}
	fmt.Fprintf(os.Stderr, "--- %s ---\n%s\n-------------------------\n", title, body)
}
