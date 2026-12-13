package routers

import (
	"net/http"

	"tiny-habit-club/api/internal/domain/requestForm"
	"tiny-habit-club/api/internal/domain/responseForm"
	"tiny-habit-club/api/internal/engine"
	"tiny-habit-club/api/internal/handler"
	"tiny-habit-club/api/shared/middlewares"
)

// RegisterCheckInRoutes mounts /api/clubs/{clubId}/check-ins (members only).
func RegisterCheckInRoutes(r *engine.Engine, h *handler.CheckInHandler, requireAuth middlewares.RequireAuth) {
	g := r.Group("/api/clubs/:clubId/check-ins", engine.HandlerFunc(requireAuth))
	g.GET("/today", h.Today).Doc(tag("check-ins"), sum("The server's today, my check-in on it, and yesterday"),
		desc("The check-in sheet calls this when it opens and sends today back as date (E19). yesterday drives "+
			"the backdate bar: canBackdate is false before the club's start or my latest join. BR-T, BR-C3, PRD 6.2"),
		item[responseForm.TodayCheckInResponse](http.StatusOK), errOf(http.StatusNotFound))
	g.POST("", h.Create).Doc(tag("check-ins"), sum("Check in, today or backdated to yesterday"),
		desc("date is today or yesterday (CHECKIN_DATE_INVALID otherwise); yesterday is marked isBackdated and "+
			"must not be before the club's start or my latest join (CHECKIN_BACKDATE_TOO_EARLY). "+
			"One per member per day: checking in again returns the same check-in with 200 and its photo "+
			"unchanged (US-6.1 AC2, E1). Message ≤ 500 characters. fileId must be my own unused check-in "+
			"photo (CHECKIN_FILE_INVALID). US-6.1, US-6.2, ADR 0004"),
		body[requestForm.CreateCheckInRequest](), item[responseForm.CheckInResponse](http.StatusCreated),
		item[responseForm.CheckInResponse](http.StatusOK), errOf(http.StatusBadRequest), errOf(http.StatusNotFound))
	g.GET("/:checkInId/photo", h.Photo).Doc(tag("check-ins"), sum("Open a check-in photo"),
		desc("Active members only, checked on every request (E20). Redirects (302) to a presigned URL that "+
			"expires after 60 seconds. AC1.6, ADR 0004"),
		engine.Out[struct{}](http.StatusFound), errOf(http.StatusNotFound))
	g.PATCH("/:checkInId", h.Edit).Doc(tag("check-ins"), sum("Edit or remove the message of my check-in"),
		desc("Marks it edited. The photo can't be changed. US-6.1 AC1.4"),
		body[requestForm.EditCheckInRequest](), item[responseForm.CheckInResponse](http.StatusOK),
		errOf(http.StatusBadRequest), errOf(http.StatusNotFound))
	g.DELETE("/:checkInId", h.Cancel).Doc(tag("check-ins"), sum("Cancel my check-in"),
		desc("Deletes it and its photo for good. Today's, or any of yesterday's until the end of today "+
			"(BR-C4, CHECKIN_CANCEL_CLOSED otherwise). US-6.3"),
		item[struct{}](http.StatusOK), errOf(http.StatusNotFound), errOf(http.StatusConflict))
}
