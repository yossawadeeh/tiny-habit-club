package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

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

// Check godoc
// @Summary      Health check
// @Description  Reports whether the API and its database are reachable.
// @Tags         health
// @Produce      json
// @Success      200  {object}  response.Envelope{data=responseForm.HealthResponse}
// @Failure      503  {object}  response.Envelope
// @Router       /health [get]
func (h *HealthHandler) Check(c *gin.Context) {
	status, err := h.uc.Check(c.Request.Context())
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Success(c, http.StatusOK, "", responseForm.HealthResponse{Status: "ok", Database: status.Database})
}
