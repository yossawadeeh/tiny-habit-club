package handler

import (
	"tiny-habit-club/api/internal/engine"
	"tiny-habit-club/api/internal/usecase"
	"tiny-habit-club/api/shared/middlewares"
	"tiny-habit-club/api/shared/response"
)

// MembershipHandler serves F5 (leave a club).
type MembershipHandler struct{ uc usecase.MembershipUsecase }

// NewMembershipHandler returns the MembershipHandler.
func NewMembershipHandler(uc usecase.MembershipUsecase) *MembershipHandler {
	return &MembershipHandler{uc: uc}
}

func (h *MembershipHandler) Leave(c *engine.Context) {
	p, _ := middlewares.PrincipalFrom(c)
	if err := h.uc.Leave(c.Request.Context(), p.UserID, c.Param("clubId")); err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, nil)
}
