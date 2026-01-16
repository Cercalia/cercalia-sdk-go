// Package cercalia provides a Go client for the Cercalia geolocation API.
package cercalia

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"time"
)

// DefaultBaseURL is the default base URL for the Cercalia API.
const DefaultBaseURL = "https://lb.cercalia.com/services/v2/json"

// DefaultTimeout is the default timeout for HTTP requests.
const DefaultTimeout = 30 * time.Second

// DefaultMaxRetries is the default maximum number of retries for failed requests.
const DefaultMaxRetries = 3

// Config holds the configuration for the Cercalia API client.
type Config struct {
	// APIKey is the Cercalia API key.
	// If empty, the client will attempt to load it from the CERCALIA_API_KEY environment variable.
	APIKey string
	// BaseURL is the base URL for the Cercalia API.
	// Defaults to DefaultBaseURL if empty.
	BaseURL string
	// Timeout is the timeout for HTTP requests.
	// Defaults to DefaultTimeout if zero.
	Timeout time.Duration
	// MaxRetries is the maximum number of retries for failed requests.
	// Defaults to DefaultMaxRetries if zero.
	MaxRetries int
}

// Client is the Cercalia API client.
type Client struct {
	config     Config
	httpClient *http.Client
}

// NewClient creates a new Cercalia API client with the given configuration.
func NewClient(config Config) *Client {
	if config.APIKey == "" {
		config.APIKey = os.Getenv("CERCALIA_API_KEY")
	}
	if config.BaseURL == "" {
		config.BaseURL = DefaultBaseURL
	}
	if config.Timeout == 0 {
		config.Timeout = DefaultTimeout
	}
	if config.MaxRetries == 0 {
		config.MaxRetries = DefaultMaxRetries
	}

	return &Client{
		config: config,
		httpClient: &http.Client{
			Timeout: config.Timeout,
		},
	}
}

// GetConfig returns the client configuration.
func (c *Client) GetConfig() Config {
	return c.config
}

// APIKey returns the API key from the client configuration.
func (c *Client) APIKey() string {
	return c.config.APIKey
}

// BaseURL returns the base URL from the client configuration.
func (c *Client) BaseURL() string {
	return c.config.BaseURL
}

// cercaliaErrorEnvelope is used to check for API-level errors in responses.
type cercaliaErrorEnvelope struct {
	Cercalia struct {
		Error *CercaliaError `json:"error,omitempty"`
	} `json:"cercalia"`
}

// Request performs a GET request to the Cercalia API.
// It automatically adds the API key, handles retries with exponential backoff,
// and checks for API-level errors.
// T is the type of the expected response data (the content inside the "cercalia" object).
func Request[T any](ctx context.Context, c *Client, params url.Values, target *T) error {
	params.Set("key", c.config.APIKey)
	reqURL := fmt.Sprintf("%s?%s", c.config.BaseURL, params.Encode())

	var lastErr error
	for attempt := 0; attempt <= c.config.MaxRetries; attempt++ {
		if attempt > 0 {
			// Exponential backoff: 200ms, 400ms, 800ms, etc.
			backoff := time.Duration(1<<attempt) * 200 * time.Millisecond
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(backoff):
			}
		}

		req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
		if err != nil {
			return fmt.Errorf("failed to create request: %w", err)
		}

		resp, err := c.httpClient.Do(req)
		if err != nil {
			lastErr = fmt.Errorf("request failed: %w", err)
			continue
		}

		bodyBytes, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			lastErr = fmt.Errorf("failed to read body: %w", err)
			continue
		}

		if resp.StatusCode != http.StatusOK {
			lastErr = fmt.Errorf("HTTP error %d: %s", resp.StatusCode, string(bodyBytes))
			continue
		}

		// Check for API-level errors first
		var errorEnvelope cercaliaErrorEnvelope
		if err := json.Unmarshal(bodyBytes, &errorEnvelope); err == nil {
			if errorEnvelope.Cercalia.Error != nil {
				return errorEnvelope.Cercalia.Error
			}
		}

		// Unmarshal the inner "cercalia" object into the target T.
		// The JSON structure is: { "cercalia": { ... T's fields ... } }
		wrapper := struct {
			Cercalia *T `json:"cercalia"`
		}{
			Cercalia: target,
		}

		if err := json.Unmarshal(bodyBytes, &wrapper); err != nil {
			lastErr = fmt.Errorf("failed to parse response: %w", err)
			continue
		}

		return nil
	}

	return lastErr
}
