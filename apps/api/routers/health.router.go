package routers

import (
	"net/http"

	"tiny-habit-club/api/internal/domain/responseForm"
	"tiny-habit-club/api/internal/engine"
	"tiny-habit-club/api/internal/handler"
)

// RegisterHealthRoutes mounts the health endpoint.
func RegisterHealthRoutes(r *engine.Engine, h *handler.HealthHandler) {
	r.GET("/health", h.Check).Doc(tag("health"), sum("Health check"),
		desc("Reports whether the API and its database are reachable."),
		item[responseForm.HealthResponse](http.StatusOK), errOf(http.StatusServiceUnavailable))
}
