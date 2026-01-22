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
func (ip *IntegrationPoller) PollOnce() error {
	if err := ip.FetchAPI("integration/status", "integration", "/api/v1/integration/status"); err != nil {
		return err
	}
	if err := ip.FetchAPI("integration/mock-data", "integration", "/api/v1/integration/mock-data"); err != nil {
		return err
	}
	return nil
}
