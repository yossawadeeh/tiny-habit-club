package handler

import (
	"net/http"
	"time"

	"tiny-habit-club/api/internal/domain/requestForm"
	"tiny-habit-club/api/internal/domain/responseForm"
	"tiny-habit-club/api/internal/engine"
	"tiny-habit-club/api/internal/usecase"
	"tiny-habit-club/api/models"
	"tiny-habit-club/api/shared/middlewares"
	"tiny-habit-club/api/shared/response"
)

// CheckInHandler serves check-ins (F6).
type CheckInHandler struct{ uc usecase.CheckInUsecase }

// NewCheckInHandler returns the CheckInHandler.
func NewCheckInHandler(uc usecase.CheckInUsecase) *CheckInHandler { return &CheckInHandler{uc: uc} }

func (h *CheckInHandler) Today(c *engine.Context) {
	p, _ := middlewares.PrincipalFrom(c)
	t, err := h.uc.Today(c.Request.Context(), p.UserID, c.Param("clubId"))
	if err != nil {
		response.Fail(c, err)
		return
	}
	out := responseForm.TodayCheckInResponse{
		Today: t.Today.Format(dateLayout), CheckIn: optionalCheckIn(t.CheckIn),
		Yesterday: responseForm.YesterdayResponse{
			Date: t.Yesterday.Format(dateLayout), CanBackdate: t.CanBackdate, CheckIn: optionalCheckIn(t.YesterdayCheckIn),
		},
	}
	response.OK(c, out)
}

func optionalCheckIn(ci *models.CheckIn) *responseForm.CheckInResponse {
	if ci == nil {
		return nil
	}
	r := ToCheckInResponse(ci)
	return &r
}

// Create answers 201 for a new check-in and 200 with the same check-in when
// one already exists that day (US-6.1 AC2).
func (h *CheckInHandler) Create(c *engine.Context) {
	var req requestForm.CreateCheckInRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, errBadJSON)
		return
	}
	p, _ := middlewares.PrincipalFrom(c)
	ci, created, err := h.uc.Create(c.Request.Context(), p.UserID, c.Param("clubId"),
		usecase.CreateCheckInInput{Date: req.Date, Message: req.Message, FileID: req.FileID})
	if err != nil {
		response.Fail(c, err)
		return
	}
	if created {
		response.Created(c, ToCheckInResponse(ci))
		return
	}
	response.OK(c, ToCheckInResponse(ci))
}

func (h *CheckInHandler) Edit(c *engine.Context) {
	var req requestForm.EditCheckInRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, errBadJSON)
		return
	}
	p, _ := middlewares.PrincipalFrom(c)
	ci, err := h.uc.EditMessage(c.Request.Context(), p.UserID, c.Param("clubId"), c.Param("checkInId"), req.Message)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, ToCheckInResponse(ci))
}

func (h *CheckInHandler) Cancel(c *engine.Context) {
	p, _ := middlewares.PrincipalFrom(c)
	if err := h.uc.Cancel(c.Request.Context(), p.UserID, c.Param("clubId"), c.Param("checkInId")); err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, nil)
}

// Photo checks membership on every request and redirects to a presigned URL
// that expires a minute later (AC1.6, E20, ADR 0004). no-store keeps the
// redirect itself out of caches.
func (h *CheckInHandler) Photo(c *engine.Context) {
	p, _ := middlewares.PrincipalFrom(c)
	url, err := h.uc.PhotoURL(c.Request.Context(), p.UserID, c.Param("clubId"), c.Param("checkInId"))
	if err != nil {
		response.Fail(c, err)
		return
	}
	c.Header("Cache-Control", "no-store")
	c.Redirect(http.StatusFound, url)
}

// ToCheckInResponse maps a check-in to its public shape.
func ToCheckInResponse(ci *models.CheckIn) responseForm.CheckInResponse {
	out := responseForm.CheckInResponse{
		ID: ci.PublicID, Date: ci.CheckDate.Format(dateLayout), Message: ci.Message,
		IsBackdated: ci.IsBackdated, HasPhoto: ci.FileID != nil, CreatedAt: ci.CreatedAt.Format(time.RFC3339),
	}
	if ci.EditedAt != nil {
		s := ci.EditedAt.Format(time.RFC3339)
		out.EditedAt = &s
	}
	return out
}
