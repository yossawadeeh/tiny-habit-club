package routers

import (
	"net/http"

	"tiny-habit-club/api/internal/domain/requestForm"
	"tiny-habit-club/api/internal/domain/responseForm"
	"tiny-habit-club/api/internal/engine"
	"tiny-habit-club/api/internal/handler"
	"tiny-habit-club/api/shared/middlewares"
)

// RegisterClubSocketRoutes mounts GET /api/clubs/{clubId}/ws (members only).
func RegisterClubSocketRoutes(r *engine.Engine, h *handler.ClubSocketHandler, requireAuth middlewares.RequireAuth) {
	g := r.Group("/api/clubs/:clubId/ws", engine.HandlerFunc(requireAuth))
	g.GET("", h.Connect).Doc(tag("websocket"), sum("The club's WebSocket (chat and presence)"),
		desc("Upgrades to a WebSocket (ADR 0005). Checked before the upgrade, with an ordinary JSON error: "+
			"the session cookie (401; 403 PASSWORD_CHANGE_REQUIRED), the Origin (403 ORIGIN_NOT_ALLOWED unless "+
			"same-origin or in CORS_ORIGINS) and active membership (404 CLUB_NOT_FOUND, the same as a missing "+
			"club, E12, RT-W1). A plain GET that passes gets 426: browsers can't read why an upgrade failed, so "+
			"the web client asks this way. Messages are JSON text {type, id, payload}, see ClubSocketMessage. "+
			"The server pings every 20 s and drops a connection that hasn't answered for 30 s; the client "+
			"sends ping messages to check the server (RT-W7). The session and membership are checked again at "+
			"every ping. Close codes: 4401 session no longer valid (logout, password change, admin reset, "+
			"access token expired: refresh it and reconnect, else log in, RT-W10, E7), 4403 a new password is "+
			"required, 4404 not a member any more or the club was deleted, after access.revoked or club.deleted "+
			"when known (don't reconnect, RT-W9), 1001 server stopping and 1011 check failed (reconnect later)."),
		body[requestForm.ClubSocketRequest](), engine.Out[responseForm.ClubSocketMessage](http.StatusSwitchingProtocols),
		errOf(http.StatusUnauthorized), errOf(http.StatusForbidden), errOf(http.StatusNotFound),
		errOf(http.StatusUpgradeRequired))
}
