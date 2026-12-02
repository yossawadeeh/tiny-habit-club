package handler

import (
	"tiny-habit-club/api/internal/engine"

	"tiny-habit-club/api/internal/domain/responseForm"
	"tiny-habit-club/api/internal/usecase"
	"tiny-habit-club/api/shared/response"
)

// HealthHandler serves the health endpoint.
type HealthHandler struct{ uc usecase.HealthUsecase }

// NewHealthHandler returns the HealthHandler.
func NewHealthHandler(uc usecase.HealthUsecase) *HealthHandler {
	return &HealthHandler{uc: uc}
}

func (h *HealthHandler) Check(c *engine.Context) {
	status, err := h.uc.Check(c.Request.Context())
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, responseForm.HealthResponse{Status: "ok", Database: status.Database})
}
