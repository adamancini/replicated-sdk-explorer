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
func (a *AppPoller) PollOnce() error {
	if err := a.FetchAPI("app/info", "app", "/api/v1/app/info"); err != nil {
		return err
	}
	if err := a.FetchAPI("app/status", "app", "/api/v1/app/status"); err != nil {
		return err
	}
	if err := a.FetchAPI("app/updates", "app", "/api/v1/app/updates"); err != nil {
		return err
	}
	if err := a.FetchAPI("app/history", "app", "/api/v1/app/history"); err != nil {
		return err
	}
	return nil
}
