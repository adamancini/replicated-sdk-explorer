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
func (lp *LicensePoller) PollOnce() error {
	if err := lp.FetchAPI("license/info", "license", "/api/v1/license/info"); err != nil {
		return err
	}
	if err := lp.FetchAPI("license/fields", "license", "/api/v1/license/fields"); err != nil {
		return err
	}
	return nil
}
