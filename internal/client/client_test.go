package client_test

import (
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
