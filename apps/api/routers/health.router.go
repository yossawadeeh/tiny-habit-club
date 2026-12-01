package routers

import (
	"github.com/gin-gonic/gin"

	"tiny-habit-club/api/internal/handler"
)

// RegisterHealthRoutes mounts the health endpoint.
func RegisterHealthRoutes(r *gin.Engine, h *handler.HealthHandler) {
	r.GET("/health", h.Check)
}
