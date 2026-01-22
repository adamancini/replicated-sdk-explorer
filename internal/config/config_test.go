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
