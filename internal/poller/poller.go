package poller

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/adamancini/replicated-sdk-explorer/internal/client"
	"github.com/adamancini/replicated-sdk-explorer/internal/logger"
)

// Base provides common functionality for all pollers
type Base struct {
	client *client.Client
	logger *logger.Logger
}

// NewBase creates a new base poller
func NewBase(c *client.Client, l *logger.Logger) *Base {
	return &Base{
		client: c,
		logger: l,
	}
}

// FetchAPI fetches a single API endpoint and logs the result
// On error, logs the error and returns it for the caller to handle
func (b *Base) FetchAPI(api, apiGroup, path string) error {
	url := b.client.BuildURL(path)
	start := time.Now()

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		duration := time.Since(start)
		b.logger.LogError(api, apiGroup, "GET", url, 0, duration, err.Error())
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("User-Agent", b.client.GetUserAgent())

	resp, err := b.client.GetHTTPClient().Do(req)
	duration := time.Since(start)

	if err != nil {
		b.logger.LogError(api, apiGroup, "GET", url, 0, duration, err.Error())
		return fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		b.logger.LogError(api, apiGroup, "GET", url, resp.StatusCode, duration, fmt.Sprintf("failed to read response body: %v", err))
		return fmt.Errorf("failed to read response body: %w", err)
	}

	// Check for non-2xx status codes
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		errMsg := fmt.Sprintf("HTTP %d: %s", resp.StatusCode, string(body))
		b.logger.LogError(api, apiGroup, "GET", url, resp.StatusCode, duration, errMsg)
		return fmt.Errorf("%s", errMsg)
	}

	// Parse JSON response
	var responseData map[string]interface{}
	if err := json.Unmarshal(body, &responseData); err != nil {
		b.logger.LogError(api, apiGroup, "GET", url, resp.StatusCode, duration, fmt.Sprintf("failed to parse JSON: %v", err))
		return fmt.Errorf("failed to parse JSON: %w", err)
	}

	// Log success
	b.logger.LogSuccess(api, apiGroup, "GET", url, resp.StatusCode, duration, responseData)

	return nil
}
