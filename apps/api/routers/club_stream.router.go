package routers

import (
	"net/http"

	"tiny-habit-club/api/internal/domain/requestForm"
	"tiny-habit-club/api/internal/domain/responseForm"
	"tiny-habit-club/api/internal/engine"
	"tiny-habit-club/api/internal/handler"
	"tiny-habit-club/api/shared/middlewares"
)

// RegisterClubStreamRoutes mounts GET /api/clubs/{clubId}/stream (members only).
func RegisterClubStreamRoutes(r *engine.Engine, h *handler.ClubStreamHandler, requireAuth middlewares.RequireAuth) {
	g := r.Group("/api/clubs/:clubId/stream", engine.HandlerFunc(requireAuth))
	g.GET("", h.Stream).Doc(tag("stream"), sum("The club's real-time stream (SSE)"),
		desc("text/event-stream. Active members only, checked before the first byte: anyone else gets the "+
			"same 404 as a missing club (E12, US-9.1 AC7). Every event has id = the club's sequence number. "+
			"Send Last-Event-ID (or ?lastEventId=) to get the events missed since, in order, before live ones; "+
			"more than 100 missed, the first missed older than 10 minutes, or older than kept (24 hours) gets "+
			"a reset event instead: reload everything (US-9.1 AC5, RT-S4). ready follows once the stream is live. "+
			"A heartbeat comment comes every 25 seconds (RT-S6), and the session is checked again each time: "+
			"logout, password change or an admin reset end the stream (US-1.2 AC4); so does an expired access "+
			"token: refresh it and reconnect with Last-Event-ID (RT-S7). Events only say what changed: "+
			"refetch the data from the API. member.left / member.removed tell the others someone is gone. "+
			"Losing access ends the stream at once with a last event, not logged: access.revoked "+
			"(reason left|removed) to every stream of a member who leaves or is removed, club.deleted to "+
			"every stream of a deleted club; reconnecting then gets 404 (US-5.1 AC3, US-5.2 AC2, US-5.3 AC3, RT-S5)."),
		body[requestForm.ClubStreamRequest](), engine.Out[responseForm.ClubStreamEventData](http.StatusOK),
		errOf(http.StatusUnauthorized), errOf(http.StatusForbidden), errOf(http.StatusNotFound))
}
