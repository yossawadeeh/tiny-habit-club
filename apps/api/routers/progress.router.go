package routers

import (
	"net/http"

	"tiny-habit-club/api/internal/domain/responseForm"
	"tiny-habit-club/api/internal/engine"
	"tiny-habit-club/api/internal/handler"
	"tiny-habit-club/api/shared/middlewares"
)

// RegisterProgressRoutes mounts /api/clubs/{clubId}/progress (members only).
func RegisterProgressRoutes(r *engine.Engine, h *handler.ProgressHandler, requireAuth middlewares.RequireAuth) {
	g := r.Group("/api/clubs/:clubId", engine.HandlerFunc(requireAuth))
	g.GET("/progress", h.ClubToday).Doc(tag("progress"), sum("Today's card and this period's goal box"),
		desc("Who checked in today (in check-in order, with today's check-in) and who hasn't (by name), "+
			"plus one row per active member: progress in the current period, streak and badge (BR-G4). "+
			"Rows: most check-ins still missing first, then by name ([C #33]). Members who left are not "+
			"counted. A fixed number of queries for up to 30 members. US-7.1"),
		item[responseForm.ClubProgressResponse](http.StatusOK), errOf(http.StatusNotFound))
}
