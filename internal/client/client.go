package client

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"net/http"
	"os"

	"github.com/adamancini/replicated-sdk-explorer/internal/config"
)

// Client wraps an HTTP client with SDK-specific configuration
type Client struct {
	http      *http.Client
	baseURL   string
	userAgent string
}

// New creates a new HTTP client configured for the Replicated SDK
func New(cfg *config.Config) (*Client, error) {
	transport := &http.Transport{}

	// Configure TLS if HTTPS
	if cfg.SDKScheme == "https" {
		tlsConfig := &tls.Config{
			InsecureSkipVerify: cfg.Insecure,
		}

		// Load custom CA certificate if provided
		if cfg.CACert != "" {
			caCert, err := os.ReadFile(cfg.CACert)
			if err != nil {
				return nil, fmt.Errorf("failed to read CA certificate: %w", err)
			}

			caCertPool := x509.NewCertPool()
			if !caCertPool.AppendCertsFromPEM(caCert) {
				return nil, fmt.Errorf("failed to parse CA certificate")
			}

			tlsConfig.RootCAs = caCertPool
		}

		transport.TLSClientConfig = tlsConfig
	}

	httpClient := &http.Client{
		Timeout:   cfg.HTTPTimeout,
		Transport: transport,
	}

	baseURL := fmt.Sprintf("%s://%s", cfg.SDKScheme, cfg.SDKHost)

	return &Client{
		http:      httpClient,
		baseURL:   baseURL,
		userAgent: cfg.UserAgent,
	}, nil
}

// BuildURL constructs a full URL for the given API path
func (c *Client) BuildURL(path string) string {
	return c.baseURL + path
}

// GetHTTPClient returns the underlying HTTP client
func (c *Client) GetHTTPClient() *http.Client {
	return c.http
}

// GetUserAgent returns the configured User-Agent string
func (c *Client) GetUserAgent() string {
	return c.userAgent
}
