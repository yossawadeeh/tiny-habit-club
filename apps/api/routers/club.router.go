package routers

import (
	"github.com/gin-gonic/gin"

	"tiny-habit-club/api/internal/handler"
	"tiny-habit-club/api/shared/middlewares"
)

// RegisterClubRoutes mounts /api/clubs (signed-in only) and /api/invites.
func RegisterClubRoutes(r *gin.Engine, h *handler.ClubHandler, requireAuth middlewares.RequireAuth, optionalAuth middlewares.OptionalAuth) {
	inv := r.Group("/api/invites")
	inv.GET("/:token", gin.HandlerFunc(optionalAuth), h.PreviewInvite)
	inv.POST("/:token/join", gin.HandlerFunc(requireAuth), h.Join)

	g := r.Group("/api/clubs", gin.HandlerFunc(requireAuth))
	g.POST("", h.Create)
	g.GET("", h.List)
	g.GET("/:clubId", h.Get)
	g.PATCH("/:clubId", h.Update)
	g.PUT("/:clubId/goal", h.ChangeGoal)
	g.POST("/:clubId/invite/reset", h.ResetInvite)
}
