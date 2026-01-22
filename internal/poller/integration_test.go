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
