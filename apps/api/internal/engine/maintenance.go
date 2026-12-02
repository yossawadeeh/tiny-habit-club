package engine

import (
	"net/http"
	"strings"
)

// MaintenanceModes are MODE values that mean "in maintenance".
var MaintenanceModes = []string{"MA", "MAINTENANCE"}

// IsMaintenanceMode reports whether mode (e.g. the MODE env var) is a
// maintenance mode. Case-insensitive.
func IsMaintenanceMode(mode string) bool {
	for _, m := range MaintenanceModes {
		if strings.EqualFold(mode, m) {
			return true
		}
	}
	return false
}

// Maintenance aborts every request with 503 SERVICE_UNAVAILABLE while
// enabled() returns true. enabled is called per request, so the flag can be
// toggled at runtime.
//
//	r.Use(engine.Maintenance(func() bool { return engine.IsMaintenanceMode(cfg.Mode) }))
func Maintenance(enabled func() bool) HandlerFunc {
	return func(c *Context) {
		if enabled() {
			c.Fail(http.StatusServiceUnavailable, ErrServiceUnavailable, "")
			return
		}
		c.Next()
	}
}
