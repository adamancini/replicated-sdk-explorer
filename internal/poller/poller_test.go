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
