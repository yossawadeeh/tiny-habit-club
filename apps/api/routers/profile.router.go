package routers

import (
	"github.com/gin-gonic/gin"

	"tiny-habit-club/api/internal/handler"
	"tiny-habit-club/api/shared/middlewares"
)

// RegisterProfileRoutes mounts /api/profile (signed-in only).
func RegisterProfileRoutes(r *gin.Engine, h *handler.ProfileHandler, requireAuth middlewares.RequireAuth) {
	g := r.Group("/api/profile", gin.HandlerFunc(requireAuth))
	g.PATCH("", h.UpdateName)
	g.PUT("/avatar", h.UploadAvatar)
	g.DELETE("/avatar", h.RemoveAvatar)
}
