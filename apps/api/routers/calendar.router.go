package routers

import (
	"net/http"

	"tiny-habit-club/api/internal/domain/responseForm"
	"tiny-habit-club/api/internal/engine"
	"tiny-habit-club/api/internal/handler"
)

// RegisterCalendarRoutes mounts /api/today (public: it reveals nothing but the date).
func RegisterCalendarRoutes(r *engine.Engine, h *handler.CalendarHandler) {
	r.GET("/api/today", h.Today).Doc(tag("calendar"), sum("Today's date on the server"),
		desc("\"Today\" always comes from the server's timezone, never the device clock. BR-T"),
		item[responseForm.ServerTodayResponse](http.StatusOK))
}
