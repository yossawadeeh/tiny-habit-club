package routers

import (
	"github.com/gin-gonic/gin"

	"tiny-habit-club/api/internal/handler"
	"tiny-habit-club/api/shared/middlewares"
)

// RegisterAuthRoutes mounts /api/auth.
func RegisterAuthRoutes(r *gin.Engine, h *handler.AuthHandler, requireAuth middlewares.RequireAuth) {
	g := r.Group("/api/auth")
	g.POST("/register", h.Register)
	g.POST("/login", h.Login)
	g.POST("/refresh", h.Refresh)
	g.POST("/logout", h.Logout)
	g.GET("/me", gin.HandlerFunc(requireAuth), h.Me)
	g.PUT("/password", gin.HandlerFunc(requireAuth), h.ChangePassword)
}
