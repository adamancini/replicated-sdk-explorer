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
	if err := p.PollOnce(); err != nil {
		os.Exit(1)
	}

	// Then poll on interval
	for range ticker.C {
		if err := p.PollOnce(); err != nil {
			os.Exit(1)
		}
	}
}

func pollLicense(c *client.Client, l *logger.Logger, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	p := poller.NewLicensePoller(c, l)

	// Poll immediately on startup
	if err := p.PollOnce(); err != nil {
		os.Exit(1)
	}

	// Then poll on interval
	for range ticker.C {
		if err := p.PollOnce(); err != nil {
			os.Exit(1)
		}
	}
}

func pollIntegration(c *client.Client, l *logger.Logger, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	p := poller.NewIntegrationPoller(c, l)

	// Poll immediately on startup
	if err := p.PollOnce(); err != nil {
		os.Exit(1)
	}

	// Then poll on interval
	for range ticker.C {
		if err := p.PollOnce(); err != nil {
			os.Exit(1)
		}
	}
}
