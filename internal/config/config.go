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
