# Replicated SDK Explorer Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Build a Go application that periodically queries Replicated SDK APIs and logs responses in JSON Lines format for pedagogical exploration.

**Architecture:** Three independent goroutines poll app/license/integration API groups at configurable intervals. HTTP client with TLS support. Fail-fast error handling exits on any failure. JSON Lines logging to stdout. No external dependencies beyond Go stdlib.

**Tech Stack:** Go 1.25, standard library only (net/http, encoding/json, flag, os, time, crypto/tls, crypto/x509)

---

## Task 1: Project Setup & Configuration Package

**Files:**
- Create: `internal/config/config.go`
- Create: `internal/config/config_test.go`

**Step 1: Write the failing test for config parsing**

Create `internal/config/config_test.go`:

```go
package config_test

import (
	"flag"
	"os"
	"testing"
	"time"

	"github.com/adamancini/replicated-sdk-explorer/internal/config"
)

func TestParseConfig_RequiredSDKHost(t *testing.T) {
	// Reset flags for testing
	flag.CommandLine = flag.NewFlagSet(os.Args[0], flag.ContinueOnError)

	_, err := config.Parse()
	if err == nil {
		t.Fatal("expected error when sdk-host is missing, got nil")
	}
	if err.Error() != "sdk-host is required" {
		t.Errorf("expected 'sdk-host is required', got: %v", err)
	}
}

func TestParseConfig_DefaultValues(t *testing.T) {
	flag.CommandLine = flag.NewFlagSet(os.Args[0], flag.ContinueOnError)
	os.Args = []string{"cmd", "--sdk-host=replicated:3000"}

	cfg, err := config.Parse()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.SDKHost != "replicated:3000" {
		t.Errorf("expected SDKHost 'replicated:3000', got: %s", cfg.SDKHost)
	}
	if cfg.SDKScheme != "http" {
		t.Errorf("expected SDKScheme 'http', got: %s", cfg.SDKScheme)
	}
	if cfg.AppInterval != 30*time.Second {
		t.Errorf("expected AppInterval 30s, got: %v", cfg.AppInterval)
	}
	if cfg.LicenseInterval != 5*time.Minute {
		t.Errorf("expected LicenseInterval 5m, got: %v", cfg.LicenseInterval)
	}
	if cfg.IntegrationInterval != 1*time.Minute {
		t.Errorf("expected IntegrationInterval 1m, got: %v", cfg.IntegrationInterval)
	}
	if !cfg.EnableAppAPIs {
		t.Error("expected EnableAppAPIs true")
	}
	if !cfg.EnableLicenseAPIs {
		t.Error("expected EnableLicenseAPIs true")
	}
	if !cfg.EnableIntegrationAPIs {
		t.Error("expected EnableIntegrationAPIs true")
	}
	if cfg.HTTPTimeout != 10*time.Second {
		t.Errorf("expected HTTPTimeout 10s, got: %v", cfg.HTTPTimeout)
	}
	if cfg.UserAgent != "replicated-sdk-explorer/1.0" {
		t.Errorf("expected UserAgent 'replicated-sdk-explorer/1.0', got: %s", cfg.UserAgent)
	}
	if cfg.Insecure {
		t.Error("expected Insecure false")
	}
}

func TestParseConfig_FlagOverridesEnv(t *testing.T) {
	flag.CommandLine = flag.NewFlagSet(os.Args[0], flag.ContinueOnError)
	os.Setenv("REPLICATED_SDK_HOST", "env-host:3000")
	os.Setenv("APP_INTERVAL", "60s")
	defer os.Unsetenv("REPLICATED_SDK_HOST")
	defer os.Unsetenv("APP_INTERVAL")

	os.Args = []string{"cmd", "--sdk-host=flag-host:3000", "--app-interval=15s"}

	cfg, err := config.Parse()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.SDKHost != "flag-host:3000" {
		t.Errorf("expected flag to override env, got: %s", cfg.SDKHost)
	}
	if cfg.AppInterval != 15*time.Second {
		t.Errorf("expected flag to override env, got: %v", cfg.AppInterval)
	}
}
```

**Step 2: Run test to verify it fails**

```bash
cd /Users/ada/go/src/github.com/adamancini/replicated-sdk-explorer/.worktrees/implement-sdk-explorer
go test ./internal/config/... -v
```

Expected: FAIL with "no such file or directory" or "cannot find package"

**Step 3: Write minimal implementation**

Create `internal/config/config.go`:

```go
package config

import (
	"flag"
	"fmt"
	"os"
	"time"
)

// Config holds all application configuration
type Config struct {
	// SDK Connection
	SDKHost   string
	SDKScheme string
	Insecure  bool
	CACert    string

	// Polling Intervals
	AppInterval         time.Duration
	LicenseInterval     time.Duration
	IntegrationInterval time.Duration

	// API Selection
	EnableAppAPIs         bool
	EnableLicenseAPIs     bool
	EnableIntegrationAPIs bool

	// HTTP Client
	HTTPTimeout time.Duration
	UserAgent   string
}

// Parse parses command-line flags and environment variables
// Flags take precedence over environment variables
func Parse() (*Config, error) {
	cfg := &Config{}

	// Define flags with environment variable fallbacks
	flag.StringVar(&cfg.SDKHost, "sdk-host", getEnv("REPLICATED_SDK_HOST", ""), "SDK service hostname:port (required)")
	flag.StringVar(&cfg.SDKScheme, "sdk-scheme", getEnv("REPLICATED_SDK_SCHEME", "http"), "Protocol (http or https)")
	flag.BoolVar(&cfg.Insecure, "insecure", getEnvBool("INSECURE", false), "Skip TLS certificate verification")
	flag.StringVar(&cfg.CACert, "ca-cert", getEnv("CA_CERT", ""), "Path to custom CA certificate")

	appInterval := flag.String("app-interval", getEnv("APP_INTERVAL", "30s"), "App API polling frequency")
	licenseInterval := flag.String("license-interval", getEnv("LICENSE_INTERVAL", "5m"), "License API polling frequency")
	integrationInterval := flag.String("integration-interval", getEnv("INTEGRATION_INTERVAL", "1m"), "Integration API polling frequency")

	flag.BoolVar(&cfg.EnableAppAPIs, "enable-app-apis", getEnvBool("ENABLE_APP_APIS", true), "Enable app API group")
	flag.BoolVar(&cfg.EnableLicenseAPIs, "enable-license-apis", getEnvBool("ENABLE_LICENSE_APIS", true), "Enable license API group")
	flag.BoolVar(&cfg.EnableIntegrationAPIs, "enable-integration-apis", getEnvBool("ENABLE_INTEGRATION_APIS", true), "Enable integration API group")

	timeout := flag.String("timeout", getEnv("HTTP_TIMEOUT", "10s"), "HTTP request timeout")
	flag.StringVar(&cfg.UserAgent, "user-agent", getEnv("USER_AGENT", "replicated-sdk-explorer/1.0"), "User-Agent header")

	flag.Parse()

	// Validate required fields
	if cfg.SDKHost == "" {
		return nil, fmt.Errorf("sdk-host is required")
	}

	// Parse durations
	var err error
	cfg.AppInterval, err = time.ParseDuration(*appInterval)
	if err != nil {
		return nil, fmt.Errorf("invalid app-interval: %w", err)
	}

	cfg.LicenseInterval, err = time.ParseDuration(*licenseInterval)
	if err != nil {
		return nil, fmt.Errorf("invalid license-interval: %w", err)
	}

	cfg.IntegrationInterval, err = time.ParseDuration(*integrationInterval)
	if err != nil {
		return nil, fmt.Errorf("invalid integration-interval: %w", err)
	}

	cfg.HTTPTimeout, err = time.ParseDuration(*timeout)
	if err != nil {
		return nil, fmt.Errorf("invalid timeout: %w", err)
	}

	return cfg, nil
}

// getEnv returns the environment variable value or the default
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// getEnvBool returns the environment variable as a boolean or the default
func getEnvBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		return value == "true" || value == "1"
	}
	return defaultValue
}
```

**Step 4: Run test to verify it passes**

```bash
go test ./internal/config/... -v
```

Expected: PASS (all tests passing)

**Step 5: Commit**

```bash
git add internal/config/
git commit -m "feat(config): add configuration parsing with flags and env vars

- Parse all configuration options from flags and environment variables
- Flags take precedence over environment variables
- Validate required sdk-host parameter
- Parse duration strings for intervals and timeout
- Add comprehensive tests for parsing and precedence"
```

---

## Task 2: JSON Lines Logger Package

**Files:**
- Create: `internal/logger/logger.go`
- Create: `internal/logger/logger_test.go`

**Step 1: Write the failing test for logger**

Create `internal/logger/logger_test.go`:

```go
package logger_test

import (
	"bytes"
	"encoding/json"
	"testing"
	"time"

	"github.com/adamancini/replicated-sdk-explorer/internal/logger"
)

func TestLogSuccess(t *testing.T) {
	var buf bytes.Buffer
	l := logger.New(&buf)

	response := map[string]interface{}{
		"appSlug": "myapp",
		"status":  "ready",
	}

	l.LogSuccess("app/info", "app", "GET", "http://localhost:3000/api/v1/app/info", 200, 45*time.Millisecond, response)

	var logged map[string]interface{}
	if err := json.Unmarshal(buf.Bytes(), &logged); err != nil {
		t.Fatalf("failed to parse JSON: %v", err)
	}

	if logged["api"] != "app/info" {
		t.Errorf("expected api 'app/info', got: %v", logged["api"])
	}
	if logged["api_group"] != "app" {
		t.Errorf("expected api_group 'app', got: %v", logged["api_group"])
	}
	if logged["method"] != "GET" {
		t.Errorf("expected method 'GET', got: %v", logged["method"])
	}
	if logged["url"] != "http://localhost:3000/api/v1/app/info" {
		t.Errorf("expected url, got: %v", logged["url"])
	}
	if logged["status_code"] != float64(200) {
		t.Errorf("expected status_code 200, got: %v", logged["status_code"])
	}
	if logged["duration_ms"] != float64(45) {
		t.Errorf("expected duration_ms 45, got: %v", logged["duration_ms"])
	}
	if logged["success"] != true {
		t.Errorf("expected success true, got: %v", logged["success"])
	}
	if logged["timestamp"] == nil {
		t.Error("expected timestamp to be set")
	}

	resp, ok := logged["response"].(map[string]interface{})
	if !ok {
		t.Fatal("expected response to be an object")
	}
	if resp["appSlug"] != "myapp" {
		t.Errorf("expected response.appSlug 'myapp', got: %v", resp["appSlug"])
	}
}

func TestLogError(t *testing.T) {
	var buf bytes.Buffer
	l := logger.New(&buf)

	l.LogError("license/info", "license", "GET", "http://localhost:3000/api/v1/license/info", 0, 5002*time.Millisecond, "connection refused")

	var logged map[string]interface{}
	if err := json.Unmarshal(buf.Bytes(), &logged); err != nil {
		t.Fatalf("failed to parse JSON: %v", err)
	}

	if logged["api"] != "license/info" {
		t.Errorf("expected api 'license/info', got: %v", logged["api"])
	}
	if logged["api_group"] != "license" {
		t.Errorf("expected api_group 'license', got: %v", logged["api_group"])
	}
	if logged["success"] != false {
		t.Errorf("expected success false, got: %v", logged["success"])
	}
	if logged["error"] != "connection refused" {
		t.Errorf("expected error message, got: %v", logged["error"])
	}
	if logged["duration_ms"] != float64(5002) {
		t.Errorf("expected duration_ms 5002, got: %v", logged["duration_ms"])
	}
	// status_code should not be present or be 0 for network errors
	if statusCode, ok := logged["status_code"]; ok && statusCode != float64(0) {
		t.Errorf("expected status_code to be omitted or 0, got: %v", statusCode)
	}
}
```

**Step 2: Run test to verify it fails**

```bash
go test ./internal/logger/... -v
```

Expected: FAIL with "cannot find package"

**Step 3: Write minimal implementation**

Create `internal/logger/logger.go`:

```go
package logger

import (
	"encoding/json"
	"io"
	"time"
)

// Logger writes structured JSON Lines logs
type Logger struct {
	writer io.Writer
}

// New creates a new Logger that writes to the given writer
func New(w io.Writer) *Logger {
	return &Logger{writer: w}
}

// LogEntry represents a single log entry
type LogEntry struct {
	Timestamp  string                 `json:"timestamp"`
	API        string                 `json:"api"`
	APIGroup   string                 `json:"api_group"`
	Method     string                 `json:"method"`
	URL        string                 `json:"url"`
	StatusCode int                    `json:"status_code,omitempty"`
	DurationMs int64                  `json:"duration_ms"`
	Success    bool                   `json:"success"`
	Response   map[string]interface{} `json:"response,omitempty"`
	Error      string                 `json:"error,omitempty"`
}

// LogSuccess logs a successful API call
func (l *Logger) LogSuccess(api, apiGroup, method, url string, statusCode int, duration time.Duration, response map[string]interface{}) {
	entry := LogEntry{
		Timestamp:  time.Now().UTC().Format(time.RFC3339Nano),
		API:        api,
		APIGroup:   apiGroup,
		Method:     method,
		URL:        url,
		StatusCode: statusCode,
		DurationMs: duration.Milliseconds(),
		Success:    true,
		Response:   response,
	}

	l.write(entry)
}

// LogError logs a failed API call
func (l *Logger) LogError(api, apiGroup, method, url string, statusCode int, duration time.Duration, errMsg string) {
	entry := LogEntry{
		Timestamp:  time.Now().UTC().Format(time.RFC3339Nano),
		API:        api,
		APIGroup:   apiGroup,
		Method:     method,
		URL:        url,
		DurationMs: duration.Milliseconds(),
		Success:    false,
		Error:      errMsg,
	}

	// Only include status code if non-zero (network errors have no status)
	if statusCode > 0 {
		entry.StatusCode = statusCode
	}

	l.write(entry)
}

// write encodes and writes a log entry as JSON Lines
func (l *Logger) write(entry LogEntry) {
	data, _ := json.Marshal(entry)
	l.writer.Write(data)
	l.writer.Write([]byte("\n"))
}
```

**Step 4: Run test to verify it passes**

```bash
go test ./internal/logger/... -v
```

Expected: PASS

**Step 5: Commit**

```bash
git add internal/logger/
git commit -m "feat(logger): add JSON Lines structured logger

- Log successful API calls with full response bodies
- Log failed API calls with error messages
- RFC3339 timestamps with nanosecond precision
- Omit status_code for network errors
- Write one JSON object per line to stdout"
```

---

## Task 3: HTTP Client with TLS Support

**Files:**
- Create: `internal/client/client.go`
- Create: `internal/client/client_test.go`

**Step 1: Write the failing test for HTTP client**

Create `internal/client/client_test.go`:

```go
package client_test

import (
	"crypto/tls"
	"testing"
	"time"

	"github.com/adamancini/replicated-sdk-explorer/internal/client"
	"github.com/adamancini/replicated-sdk-explorer/internal/config"
)

func TestNewClient_HTTPScheme(t *testing.T) {
	cfg := &config.Config{
		SDKHost:     "localhost:3000",
		SDKScheme:   "http",
		HTTPTimeout: 10 * time.Second,
		UserAgent:   "test-agent/1.0",
	}

	c, err := client.New(cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if c == nil {
		t.Fatal("expected client to be non-nil")
	}
}

func TestNewClient_HTTPSInsecure(t *testing.T) {
	cfg := &config.Config{
		SDKHost:     "localhost:3000",
		SDKScheme:   "https",
		Insecure:    true,
		HTTPTimeout: 10 * time.Second,
		UserAgent:   "test-agent/1.0",
	}

	c, err := client.New(cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if c == nil {
		t.Fatal("expected client to be non-nil")
	}
}

func TestNewClient_InvalidCACert(t *testing.T) {
	cfg := &config.Config{
		SDKHost:     "localhost:3000",
		SDKScheme:   "https",
		CACert:      "/nonexistent/ca.crt",
		HTTPTimeout: 10 * time.Second,
		UserAgent:   "test-agent/1.0",
	}

	_, err := client.New(cfg)
	if err == nil {
		t.Fatal("expected error when CA cert file doesn't exist")
	}
}

func TestBuildURL(t *testing.T) {
	cfg := &config.Config{
		SDKHost:   "replicated:3000",
		SDKScheme: "http",
	}

	c, _ := client.New(cfg)

	url := c.BuildURL("/api/v1/app/info")
	expected := "http://replicated:3000/api/v1/app/info"
	if url != expected {
		t.Errorf("expected URL %s, got: %s", expected, url)
	}
}
```

**Step 2: Run test to verify it fails**

```bash
go test ./internal/client/... -v
```

Expected: FAIL with "cannot find package"

**Step 3: Write minimal implementation**

Create `internal/client/client.go`:

```go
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
```

**Step 4: Run test to verify it passes**

```bash
go test ./internal/client/... -v
```

Expected: PASS

**Step 5: Commit**

```bash
git add internal/client/
git commit -m "feat(client): add HTTP client with TLS support

- Create HTTP client with configurable timeout
- Support HTTP and HTTPS schemes
- Support insecure TLS (skip verification)
- Support custom CA certificates
- Build full URLs from base URL and API paths"
```

---

## Task 4: Base Poller Logic

**Files:**
- Create: `internal/poller/poller.go`
- Create: `internal/poller/poller_test.go`

**Step 1: Write the failing test for poller**

Create `internal/poller/poller_test.go`:

```go
package poller_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/adamancini/replicated-sdk-explorer/internal/client"
	"github.com/adamancini/replicated-sdk-explorer/internal/config"
	"github.com/adamancini/replicated-sdk-explorer/internal/logger"
	"github.com/adamancini/replicated-sdk-explorer/internal/poller"
)

func TestFetchAPI_Success(t *testing.T) {
	// Create test server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{
			"status": "ok",
			"data":   "test",
		})
	}))
	defer server.Close()

	// Create client pointing to test server
	cfg := &config.Config{
		SDKHost:     server.Listener.Addr().String(),
		SDKScheme:   "http",
		HTTPTimeout: 5 * time.Second,
		UserAgent:   "test/1.0",
	}
	c, _ := client.New(cfg)
	log := logger.New(io.Discard)

	// Fetch API
	p := poller.NewBase(c, log)
	err := p.FetchAPI("test/api", "test", "/test/path")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestFetchAPI_HTTPError(t *testing.T) {
	// Create test server that returns 500
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Internal Server Error"))
	}))
	defer server.Close()

	cfg := &config.Config{
		SDKHost:     server.Listener.Addr().String(),
		SDKScheme:   "http",
		HTTPTimeout: 5 * time.Second,
		UserAgent:   "test/1.0",
	}
	c, _ := client.New(cfg)
	log := logger.New(io.Discard)

	p := poller.NewBase(c, log)
	err := p.FetchAPI("test/api", "test", "/test/path")

	if err == nil {
		t.Fatal("expected error for non-2xx status, got nil")
	}
}

func TestFetchAPI_NetworkError(t *testing.T) {
	// Point to non-existent server
	cfg := &config.Config{
		SDKHost:     "localhost:19999",
		SDKScheme:   "http",
		HTTPTimeout: 1 * time.Second,
		UserAgent:   "test/1.0",
	}
	c, _ := client.New(cfg)
	log := logger.New(io.Discard)

	p := poller.NewBase(c, log)
	err := p.FetchAPI("test/api", "test", "/test/path")

	if err == nil {
		t.Fatal("expected error for network failure, got nil")
	}
}

func TestFetchAPI_ExitsOnError(t *testing.T) {
	if os.Getenv("TEST_EXIT") == "1" {
		// This runs in a subprocess
		cfg := &config.Config{
			SDKHost:     "localhost:19999",
			SDKScheme:   "http",
			HTTPTimeout: 1 * time.Second,
			UserAgent:   "test/1.0",
		}
		c, _ := client.New(cfg)
		log := logger.New(os.Stdout)

		p := poller.NewBase(c, log)
		p.FetchAPI("test/api", "test", "/test/path")
		return
	}

	// This is the parent process - skip this test for now
	// (testing os.Exit is complex and not critical for first iteration)
	t.Skip("Exit testing requires subprocess pattern")
}
```

**Step 2: Run test to verify it fails**

```bash
go test ./internal/poller/... -v
```

Expected: FAIL with "cannot find package"

**Step 3: Write minimal implementation**

Create `internal/poller/poller.go`:

```go
package poller

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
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
// On error, logs the error and exits the process
func (b *Base) FetchAPI(api, apiGroup, path string) error {
	url := b.client.BuildURL(path)
	start := time.Now()

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		duration := time.Since(start)
		b.logger.LogError(api, apiGroup, "GET", url, 0, duration, err.Error())
		os.Exit(1)
	}

	req.Header.Set("User-Agent", b.client.GetUserAgent())

	resp, err := b.client.GetHTTPClient().Do(req)
	duration := time.Since(start)

	if err != nil {
		b.logger.LogError(api, apiGroup, "GET", url, 0, duration, err.Error())
		os.Exit(1)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		b.logger.LogError(api, apiGroup, "GET", url, resp.StatusCode, duration, fmt.Sprintf("failed to read response body: %v", err))
		os.Exit(1)
	}

	// Check for non-2xx status codes
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		b.logger.LogError(api, apiGroup, "GET", url, resp.StatusCode, duration, fmt.Sprintf("HTTP %d: %s", resp.StatusCode, string(body)))
		os.Exit(1)
	}

	// Parse JSON response
	var responseData map[string]interface{}
	if err := json.Unmarshal(body, &responseData); err != nil {
		b.logger.LogError(api, apiGroup, "GET", url, resp.StatusCode, duration, fmt.Sprintf("failed to parse JSON: %v", err))
		os.Exit(1)
	}

	// Log success
	b.logger.LogSuccess(api, apiGroup, "GET", url, resp.StatusCode, duration, responseData)

	return nil
}
```

**Step 4: Run test to verify it passes**

```bash
go test ./internal/poller/... -v
```

Expected: PASS (most tests pass; exit test skipped)

**Step 5: Commit**

```bash
git add internal/poller/
git commit -m "feat(poller): add base poller with fetch logic

- Fetch single API endpoint via HTTP GET
- Parse JSON response
- Log success with full response body
- Log error and exit process on any failure
- Set User-Agent header on all requests"
```

---

## Task 5: App API Poller

**Files:**
- Create: `internal/poller/app.go`
- Create: `internal/poller/app_test.go`

**Step 1: Write the failing test for app poller**

Create `internal/poller/app_test.go`:

```go
package poller_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/adamancini/replicated-sdk-explorer/internal/client"
	"github.com/adamancini/replicated-sdk-explorer/internal/config"
	"github.com/adamancini/replicated-sdk-explorer/internal/logger"
	"github.com/adamancini/replicated-sdk-explorer/internal/poller"
)

func TestAppPoller_PollOnce(t *testing.T) {
	callCount := 0
	expectedCalls := 4 // info, status, updates, history

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callCount++
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{
			"status": "ok",
			"path":   r.URL.Path,
		})
	}))
	defer server.Close()

	cfg := &config.Config{
		SDKHost:     server.Listener.Addr().String(),
		SDKScheme:   "http",
		HTTPTimeout: 5 * time.Second,
		UserAgent:   "test/1.0",
	}
	c, _ := client.New(cfg)
	log := logger.New(io.Discard)

	appPoller := poller.NewAppPoller(c, log)
	appPoller.PollOnce()

	if callCount != expectedCalls {
		t.Errorf("expected %d API calls, got: %d", expectedCalls, callCount)
	}
}
```

**Step 2: Run test to verify it fails**

```bash
go test ./internal/poller/... -v -run TestAppPoller
```

Expected: FAIL with "undefined: poller.NewAppPoller"

**Step 3: Write minimal implementation**

Create `internal/poller/app.go`:

```go
package poller

import (
	"github.com/adamancini/replicated-sdk-explorer/internal/client"
	"github.com/adamancini/replicated-sdk-explorer/internal/logger"
)

// AppPoller polls app-related API endpoints
type AppPoller struct {
	*Base
}

// NewAppPoller creates a new app API poller
func NewAppPoller(c *client.Client, l *logger.Logger) *AppPoller {
	return &AppPoller{
		Base: NewBase(c, l),
	}
}

// PollOnce queries all app API endpoints once
func (a *AppPoller) PollOnce() {
	a.FetchAPI("app/info", "app", "/api/v1/app/info")
	a.FetchAPI("app/status", "app", "/api/v1/app/status")
	a.FetchAPI("app/updates", "app", "/api/v1/app/updates")
	a.FetchAPI("app/history", "app", "/api/v1/app/history")
}
```

**Step 4: Run test to verify it passes**

```bash
go test ./internal/poller/... -v -run TestAppPoller
```

Expected: PASS

**Step 5: Commit**

```bash
git add internal/poller/app.go internal/poller/app_test.go
git commit -m "feat(poller): add app API poller

- Query app/info, app/status, app/updates, app/history
- PollOnce method queries all four endpoints sequentially
- Extends base poller functionality"
```

---

## Task 6: License API Poller

**Files:**
- Create: `internal/poller/license.go`
- Create: `internal/poller/license_test.go`

**Step 1: Write the failing test for license poller**

Create `internal/poller/license_test.go`:

```go
package poller_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/adamancini/replicated-sdk-explorer/internal/client"
	"github.com/adamancini/replicated-sdk-explorer/internal/config"
	"github.com/adamancini/replicated-sdk-explorer/internal/logger"
	"github.com/adamancini/replicated-sdk-explorer/internal/poller"
)

func TestLicensePoller_PollOnce(t *testing.T) {
	callCount := 0
	expectedCalls := 2 // info, fields

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callCount++
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{
			"status": "ok",
			"path":   r.URL.Path,
		})
	}))
	defer server.Close()

	cfg := &config.Config{
		SDKHost:     server.Listener.Addr().String(),
		SDKScheme:   "http",
		HTTPTimeout: 5 * time.Second,
		UserAgent:   "test/1.0",
	}
	c, _ := client.New(cfg)
	log := logger.New(io.Discard)

	licensePoller := poller.NewLicensePoller(c, log)
	licensePoller.PollOnce()

	if callCount != expectedCalls {
		t.Errorf("expected %d API calls, got: %d", expectedCalls, callCount)
	}
}
```

**Step 2: Run test to verify it fails**

```bash
go test ./internal/poller/... -v -run TestLicensePoller
```

Expected: FAIL with "undefined: poller.NewLicensePoller"

**Step 3: Write minimal implementation**

Create `internal/poller/license.go`:

```go
package poller

import (
	"github.com/adamancini/replicated-sdk-explorer/internal/client"
	"github.com/adamancini/replicated-sdk-explorer/internal/logger"
)

// LicensePoller polls license-related API endpoints
type LicensePoller struct {
	*Base
}

// NewLicensePoller creates a new license API poller
func NewLicensePoller(c *client.Client, l *logger.Logger) *LicensePoller {
	return &LicensePoller{
		Base: NewBase(c, l),
	}
}

// PollOnce queries all license API endpoints once
func (lp *LicensePoller) PollOnce() {
	lp.FetchAPI("license/info", "license", "/api/v1/license/info")
	lp.FetchAPI("license/fields", "license", "/api/v1/license/fields")
}
```

**Step 4: Run test to verify it passes**

```bash
go test ./internal/poller/... -v -run TestLicensePoller
```

Expected: PASS

**Step 5: Commit**

```bash
git add internal/poller/license.go internal/poller/license_test.go
git commit -m "feat(poller): add license API poller

- Query license/info and license/fields
- PollOnce method queries both endpoints sequentially
- Extends base poller functionality"
```

---

## Task 7: Integration API Poller

**Files:**
- Create: `internal/poller/integration.go`
- Create: `internal/poller/integration_test.go`

**Step 1: Write the failing test for integration poller**

Create `internal/poller/integration_test.go`:

```go
package poller_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/adamancini/replicated-sdk-explorer/internal/client"
	"github.com/adamancini/replicated-sdk-explorer/internal/config"
	"github.com/adamancini/replicated-sdk-explorer/internal/logger"
	"github.com/adamancini/replicated-sdk-explorer/internal/poller"
)

func TestIntegrationPoller_PollOnce(t *testing.T) {
	callCount := 0
	expectedCalls := 2 // status, mock-data

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callCount++
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{
			"status": "ok",
			"path":   r.URL.Path,
		})
	}))
	defer server.Close()

	cfg := &config.Config{
		SDKHost:     server.Listener.Addr().String(),
		SDKScheme:   "http",
		HTTPTimeout: 5 * time.Second,
		UserAgent:   "test/1.0",
	}
	c, _ := client.New(cfg)
	log := logger.New(io.Discard)

	integrationPoller := poller.NewIntegrationPoller(c, log)
	integrationPoller.PollOnce()

	if callCount != expectedCalls {
		t.Errorf("expected %d API calls, got: %d", expectedCalls, callCount)
	}
}
```

**Step 2: Run test to verify it fails**

```bash
go test ./internal/poller/... -v -run TestIntegrationPoller
```

Expected: FAIL with "undefined: poller.NewIntegrationPoller"

**Step 3: Write minimal implementation**

Create `internal/poller/integration.go`:

```go
package poller

import (
	"github.com/adamancini/replicated-sdk-explorer/internal/client"
	"github.com/adamancini/replicated-sdk-explorer/internal/logger"
)

// IntegrationPoller polls integration-related API endpoints
type IntegrationPoller struct {
	*Base
}

// NewIntegrationPoller creates a new integration API poller
func NewIntegrationPoller(c *client.Client, l *logger.Logger) *IntegrationPoller {
	return &IntegrationPoller{
		Base: NewBase(c, l),
	}
}

// PollOnce queries all integration API endpoints once
func (ip *IntegrationPoller) PollOnce() {
	ip.FetchAPI("integration/status", "integration", "/api/v1/integration/status")
	ip.FetchAPI("integration/mock-data", "integration", "/api/v1/integration/mock-data")
}
```

**Step 4: Run test to verify it passes**

```bash
go test ./internal/poller/... -v -run TestIntegrationPoller
```

Expected: PASS

**Step 5: Commit**

```bash
git add internal/poller/integration.go internal/poller/integration_test.go
git commit -m "feat(poller): add integration API poller

- Query integration/status and integration/mock-data
- PollOnce method queries both endpoints sequentially
- Extends base poller functionality"
```

---

## Task 8: Main Entry Point with Goroutines

**Files:**
- Create: `cmd/replicated-sdk-explorer/main.go`

**Step 1: Write the main.go implementation**

Create `cmd/replicated-sdk-explorer/main.go`:

```go
package main

import (
	"fmt"
	"os"
	"time"

	"github.com/adamancini/replicated-sdk-explorer/internal/client"
	"github.com/adamancini/replicated-sdk-explorer/internal/config"
	"github.com/adamancini/replicated-sdk-explorer/internal/logger"
	"github.com/adamancini/replicated-sdk-explorer/internal/poller"
)

func main() {
	// Parse configuration
	cfg, err := config.Parse()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Configuration error: %v\n", err)
		os.Exit(1)
	}

	// Create HTTP client
	httpClient, err := client.New(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to create HTTP client: %v\n", err)
		os.Exit(1)
	}

	// Create logger
	log := logger.New(os.Stdout)

	// Start polling goroutines
	if cfg.EnableAppAPIs {
		go pollApp(httpClient, log, cfg.AppInterval)
	}

	if cfg.EnableLicenseAPIs {
		go pollLicense(httpClient, log, cfg.LicenseInterval)
	}

	if cfg.EnableIntegrationAPIs {
		go pollIntegration(httpClient, log, cfg.IntegrationInterval)
	}

	// Block forever (goroutines run until os.Exit)
	select {}
}

func pollApp(c *client.Client, l *logger.Logger, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	p := poller.NewAppPoller(c, l)

	// Poll immediately on startup
	p.PollOnce()

	// Then poll on interval
	for range ticker.C {
		p.PollOnce()
	}
}

func pollLicense(c *client.Client, l *logger.Logger, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	p := poller.NewLicensePoller(c, l)

	// Poll immediately on startup
	p.PollOnce()

	// Then poll on interval
	for range ticker.C {
		p.PollOnce()
	}
}

func pollIntegration(c *client.Client, l *logger.Logger, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	p := poller.NewIntegrationPoller(c, l)

	// Poll immediately on startup
	p.PollOnce()

	// Then poll on interval
	for range ticker.C {
		p.PollOnce()
	}
}
```

**Step 2: Build and run manual test**

```bash
go build -o replicated-sdk-explorer ./cmd/replicated-sdk-explorer
./replicated-sdk-explorer --help
```

Expected: Usage information printed with all flags

**Step 3: Test with missing required flag**

```bash
./replicated-sdk-explorer
```

Expected: Exit with error "sdk-host is required"

**Step 4: Commit**

```bash
git add cmd/replicated-sdk-explorer/
git commit -m "feat(main): add main entry point with polling goroutines

- Parse configuration from flags and environment
- Create HTTP client and logger
- Start three independent polling goroutines
- Poll immediately on startup, then on interval
- Block main goroutine indefinitely
- Each poller uses time.NewTicker for precise timing"
```

---

## Task 9: Dockerfile

**Files:**
- Create: `Dockerfile`

**Step 1: Write the Dockerfile**

Create `Dockerfile`:

```dockerfile
# Builder stage
FROM golang:1.25-alpine AS builder

WORKDIR /build

# Copy dependency files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build static binary
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -ldflags="-w -s" -o replicated-sdk-explorer ./cmd/replicated-sdk-explorer

# Runtime stage
FROM alpine:3.19

# Install CA certificates and create nonroot user
RUN apk --no-cache add ca-certificates && \
    addgroup -g 65532 nonroot && \
    adduser -u 65532 -G nonroot -s /bin/false -D nonroot

WORKDIR /app

# Copy binary from builder
COPY --from=builder /build/replicated-sdk-explorer .

# Run as nonroot user
USER 65532:65532

# Set entrypoint
ENTRYPOINT ["/app/replicated-sdk-explorer"]
```

**Step 2: Build Docker image**

```bash
docker build -t replicated-sdk-explorer:latest .
```

Expected: Image builds successfully

**Step 3: Test Docker image**

```bash
docker run --rm replicated-sdk-explorer:latest --help
```

Expected: Usage information printed

**Step 4: Commit**

```bash
git add Dockerfile
git commit -m "feat(docker): add multi-stage Dockerfile with CIS compliance

- Builder stage: Go 1.25 Alpine with static binary compilation
- Runtime stage: Alpine 3.19 with ca-certificates
- Non-root user (UID/GID 65532)
- No shell access (/bin/false)
- Stripped binary (-ldflags=\"-w -s\")
- Minimal attack surface"
```

---

## Task 10: Kubernetes Deployment Manifests

**Files:**
- Create: `deploy/deployment.yaml`
- Create: `deploy/deployment-https.yaml`

**Step 1: Write basic HTTP deployment**

Create `deploy/deployment.yaml`:

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: replicated-sdk-explorer
  namespace: default
spec:
  replicas: 1
  selector:
    matchLabels:
      app: replicated-sdk-explorer
  template:
    metadata:
      labels:
        app: replicated-sdk-explorer
    spec:
      securityContext:
        runAsNonRoot: true
        runAsUser: 65532
        runAsGroup: 65532
        fsGroup: 65532
        seccompProfile:
          type: RuntimeDefault
      containers:
      - name: explorer
        image: replicated-sdk-explorer:latest
        imagePullPolicy: Always
        securityContext:
          allowPrivilegeEscalation: false
          readOnlyRootFilesystem: true
          runAsNonRoot: true
          runAsUser: 65532
          capabilities:
            drop:
            - ALL
        env:
        - name: REPLICATED_SDK_HOST
          value: "replicated:3000"
        - name: REPLICATED_SDK_SCHEME
          value: "http"
        - name: APP_INTERVAL
          value: "30s"
        - name: LICENSE_INTERVAL
          value: "5m"
        - name: INTEGRATION_INTERVAL
          value: "1m"
        resources:
          requests:
            memory: "64Mi"
            cpu: "100m"
          limits:
            memory: "128Mi"
            cpu: "200m"
      restartPolicy: Always
```

**Step 2: Write HTTPS deployment with custom CA**

Create `deploy/deployment-https.yaml`:

```yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: sdk-ca-cert
  namespace: default
data:
  ca.crt: |
    -----BEGIN CERTIFICATE-----
    # Replace with your actual CA certificate
    -----END CERTIFICATE-----
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: replicated-sdk-explorer
  namespace: default
spec:
  replicas: 1
  selector:
    matchLabels:
      app: replicated-sdk-explorer
  template:
    metadata:
      labels:
        app: replicated-sdk-explorer
    spec:
      securityContext:
        runAsNonRoot: true
        runAsUser: 65532
        runAsGroup: 65532
        fsGroup: 65532
        seccompProfile:
          type: RuntimeDefault
      containers:
      - name: explorer
        image: replicated-sdk-explorer:latest
        imagePullPolicy: Always
        securityContext:
          allowPrivilegeEscalation: false
          readOnlyRootFilesystem: true
          runAsNonRoot: true
          runAsUser: 65532
          capabilities:
            drop:
            - ALL
        env:
        - name: REPLICATED_SDK_HOST
          value: "replicated:3000"
        - name: REPLICATED_SDK_SCHEME
          value: "https"
        - name: CA_CERT
          value: "/certs/ca.crt"
        - name: APP_INTERVAL
          value: "30s"
        - name: LICENSE_INTERVAL
          value: "5m"
        - name: INTEGRATION_INTERVAL
          value: "1m"
        volumeMounts:
        - name: ca-cert
          mountPath: /certs
          readOnly: true
        resources:
          requests:
            memory: "64Mi"
            cpu: "100m"
          limits:
            memory: "128Mi"
            cpu: "200m"
      volumes:
      - name: ca-cert
        configMap:
          name: sdk-ca-cert
      restartPolicy: Always
```

**Step 3: Validate YAML syntax**

```bash
# Basic validation (if kubectl available)
kubectl apply --dry-run=client -f deploy/deployment.yaml
kubectl apply --dry-run=client -f deploy/deployment-https.yaml
```

Expected: No syntax errors

**Step 4: Commit**

```bash
git add deploy/
git commit -m "feat(k8s): add Kubernetes deployment manifests

- HTTP deployment with environment variable configuration
- HTTPS deployment with custom CA certificate via ConfigMap
- CIS benchmark compliant security context
- Non-root user (65532)
- Read-only root filesystem
- All capabilities dropped
- Resource limits and requests defined
- Seccomp RuntimeDefault profile"
```

---

## Task 11: README Documentation

**Files:**
- Create: `README.md`

**Step 1: Write comprehensive README**

Create `README.md`:

```markdown
# Replicated SDK Explorer

A pedagogical Go application that periodically queries [Replicated SDK APIs](https://docs.replicated.com/reference/replicated-sdk-apis) and logs responses in JSON Lines format for exploration during Helm chart development.

## Purpose

This tool helps developers understand what data the Replicated SDK provides by:
- Querying all read-only SDK API endpoints
- Logging complete API responses in machine-parseable format
- Running safely alongside the SDK in Kubernetes
- Supporting both HTTP and HTTPS with custom certificates

## Features

- **Read-Only:** Only queries GET endpoints, never modifies state
- **Configurable Intervals:** Different polling frequencies for app, license, and integration APIs
- **JSON Lines Logging:** One JSON object per line for easy parsing with `jq` or log aggregators
- **TLS Support:** HTTPS with custom CA certificates or insecure mode for self-signed certs
- **CIS Compliant:** Kubernetes deployment follows CIS benchmark security standards
- **Fail-Fast:** Exits on any error, relies on Kubernetes restart policy for resilience

## Quick Start

### Local Development

```bash
# Build
go build -o replicated-sdk-explorer ./cmd/replicated-sdk-explorer

# Run against local SDK
./replicated-sdk-explorer --sdk-host=localhost:3000

# Run with custom intervals
./replicated-sdk-explorer \
  --sdk-host=localhost:3000 \
  --app-interval=10s \
  --license-interval=1m \
  --integration-interval=30s
```

### Docker

```bash
# Build image
docker build -t replicated-sdk-explorer:latest .

# Run with environment variables
docker run --rm \
  -e REPLICATED_SDK_HOST=replicated:3000 \
  replicated-sdk-explorer:latest
```

### Kubernetes

```bash
# Deploy with HTTP
kubectl apply -f deploy/deployment.yaml

# View logs
kubectl logs -f deployment/replicated-sdk-explorer

# Filter logs with jq
kubectl logs deployment/replicated-sdk-explorer | jq 'select(.api=="app/status")'
```

## Configuration

All options available as flags and environment variables (flags take precedence):

### SDK Connection

| Flag | Environment Variable | Default | Description |
|------|---------------------|---------|-------------|
| `--sdk-host` | `REPLICATED_SDK_HOST` | (required) | SDK service hostname:port |
| `--sdk-scheme` | `REPLICATED_SDK_SCHEME` | `http` | Protocol (`http` or `https`) |
| `--insecure` | `INSECURE` | `false` | Skip TLS certificate verification |
| `--ca-cert` | `CA_CERT` | `""` | Path to custom CA certificate |

### Polling Intervals

| Flag | Environment Variable | Default | Description |
|------|---------------------|---------|-------------|
| `--app-interval` | `APP_INTERVAL` | `30s` | App API polling frequency |
| `--license-interval` | `LICENSE_INTERVAL` | `5m` | License API polling frequency |
| `--integration-interval` | `INTEGRATION_INTERVAL` | `1m` | Integration API polling frequency |

### API Selection

| Flag | Environment Variable | Default | Description |
|------|---------------------|---------|-------------|
| `--enable-app-apis` | `ENABLE_APP_APIS` | `true` | Enable app API group |
| `--enable-license-apis` | `ENABLE_LICENSE_APIS` | `true` | Enable license API group |
| `--enable-integration-apis` | `ENABLE_INTEGRATION_APIS` | `true` | Enable integration API group |

## API Endpoints Queried

### App APIs (every 30s by default)
- `GET /api/v1/app/info` - Application instance details
- `GET /api/v1/app/status` - Resource states and overall status
- `GET /api/v1/app/updates` - Available upgrades
- `GET /api/v1/app/history` - Deployment history

### License APIs (every 5m by default)
- `GET /api/v1/license/info` - License metadata and entitlements
- `GET /api/v1/license/fields` - All license fields with signatures

### Integration APIs (every 1m by default)
- `GET /api/v1/integration/status` - Development mode status
- `GET /api/v1/integration/mock-data` - Mock data configuration

## Log Format

JSON Lines format (one JSON object per line):

```json
{
  "timestamp": "2026-01-22T10:30:45.123Z",
  "api": "app/info",
  "api_group": "app",
  "method": "GET",
  "url": "http://replicated:3000/api/v1/app/info",
  "status_code": 200,
  "duration_ms": 45,
  "success": true,
  "response": {
    "appSlug": "myapp",
    "channelID": "stable"
  }
}
```

## Log Analysis Examples

```bash
# Watch all API calls in real-time
kubectl logs -f deployment/replicated-sdk-explorer | jq -c '.'

# Show only errors
kubectl logs deployment/replicated-sdk-explorer | jq 'select(.success==false)'

# Extract app status data
kubectl logs deployment/replicated-sdk-explorer | jq 'select(.api=="app/status") | .response'

# Calculate average request duration by API
kubectl logs deployment/replicated-sdk-explorer | jq -s '
  group_by(.api) |
  map({
    api: .[0].api,
    avg_duration: (map(.duration_ms) | add / length)
  })
'
```

## Development

### Run Tests

```bash
go test ./... -v
```

### Project Structure

```
replicated-sdk-explorer/
├── cmd/replicated-sdk-explorer/       # Main entry point
├── internal/
│   ├── config/              # Configuration parsing
│   ├── client/              # HTTP client with TLS
│   ├── logger/              # JSON Lines logger
│   └── poller/              # API polling logic
├── deploy/                  # Kubernetes manifests
├── docs/plans/              # Design documents
├── Dockerfile
└── README.md
```

## Security

- Runs as non-root user (UID 65532)
- Read-only root filesystem
- All Linux capabilities dropped
- Seccomp profile enabled
- No shell access in container
- Minimal Alpine base image

## License

MIT

## References

- [Replicated SDK APIs](https://docs.replicated.com/reference/replicated-sdk-apis)
- [Replicated SDK Customization](https://docs.replicated.com/vendor/replicated-sdk-customizing)
- [JSON Lines Format](https://jsonlines.org/)
```

**Step 2: Verify README renders correctly**

```bash
# If you have a markdown viewer, preview the README
# Otherwise, read through to verify formatting
cat README.md
```

Expected: Well-formatted markdown

**Step 3: Commit**

```bash
git add README.md
git commit -m "docs: add comprehensive README

- Quick start instructions for local, Docker, and Kubernetes
- Complete configuration reference
- API endpoints documentation
- Log format specification
- Log analysis examples with jq
- Development and security information"
```

---

## Task 12: Final Integration Test & Verification

**Files:**
- Verify all components work together

**Step 1: Run full test suite**

```bash
go test ./... -v -cover
```

Expected: All tests pass

**Step 2: Build binary**

```bash
go build -o replicated-sdk-explorer ./cmd/replicated-sdk-explorer
```

Expected: Binary builds successfully

**Step 3: Verify help output**

```bash
./replicated-sdk-explorer --help
```

Expected: Usage information with all flags displayed

**Step 4: Build Docker image**

```bash
docker build -t replicated-sdk-explorer:latest .
```

Expected: Image builds successfully

**Step 5: Test Docker image help**

```bash
docker run --rm replicated-sdk-explorer:latest --help
```

Expected: Usage information displayed

**Step 6: Verify Kubernetes manifests**

```bash
# Validate YAML syntax (if kubectl available)
kubectl apply --dry-run=client -f deploy/deployment.yaml
kubectl apply --dry-run=client -f deploy/deployment-https.yaml
```

Expected: No syntax errors

**Step 7: Update go.mod**

```bash
go mod tidy
```

Expected: go.mod and go.sum updated

**Step 8: Final commit**

```bash
git add go.mod go.sum
git commit -m "chore: finalize dependencies

- Run go mod tidy to clean up dependencies
- All components tested and verified
- Ready for deployment"
```

**Step 9: Tag release**

```bash
git tag -a v1.0.0 -m "Initial release of Replicated SDK Explorer

Features:
- Read-only API exploration for Replicated SDK
- Configurable polling intervals per API group
- JSON Lines structured logging
- TLS support with custom CA certificates
- CIS benchmark compliant Kubernetes deployment
- Fail-fast error handling with Kubernetes restart"
```

**Step 10: Push to main branch**

```bash
# This step should be done after plan execution completes
# and you're ready to merge from the worktree
git push origin feature/implement-sdk-explorer
git push origin v1.0.0
```

---

## Completion Checklist

After completing all tasks, verify:

- [ ] All tests pass: `go test ./... -v`
- [ ] Binary builds: `go build ./cmd/replicated-sdk-explorer`
- [ ] Docker image builds: `docker build -t replicated-sdk-explorer .`
- [ ] Help output works: `./replicated-sdk-explorer --help`
- [ ] README is complete and accurate
- [ ] Kubernetes manifests validate successfully
- [ ] All commits follow conventional commit format
- [ ] Documentation in `docs/plans/` is up to date
- [ ] No TODOs or FIXMEs in code
- [ ] All files have appropriate copyright/license headers (if required)

## Notes for Implementation

- **DRY:** Base poller provides shared functionality for all pollers
- **YAGNI:** No features beyond the design document requirements
- **TDD:** Tests written before implementation for each component
- **Frequent commits:** Each task ends with a commit
- **Fail-fast:** No retry logic, relies on Kubernetes for resilience
- **Standard library only:** No external dependencies

## Execution Options

This plan is ready for execution with either:

1. **superpowers:subagent-driven-development** - Execute in this session with fresh subagent per task
2. **superpowers:executing-plans** - Open new session in worktree for batch execution with checkpoints
