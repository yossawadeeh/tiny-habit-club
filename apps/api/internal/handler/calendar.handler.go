package handler

import (
	"tiny-habit-club/api/internal/domain/responseForm"
	"tiny-habit-club/api/internal/engine"
	"tiny-habit-club/api/internal/usecase"
	"tiny-habit-club/api/shared/response"
)

// CalendarHandler serves the server's date.
type CalendarHandler struct{ uc usecase.CalendarUsecase }

// NewCalendarHandler returns the CalendarHandler.
func NewCalendarHandler(uc usecase.CalendarUsecase) *CalendarHandler { return &CalendarHandler{uc: uc} }

func (h *CalendarHandler) Today(c *engine.Context) {
	response.OK(c, responseForm.ServerTodayResponse{Today: h.uc.Today().Format(dateLayout)})
}
