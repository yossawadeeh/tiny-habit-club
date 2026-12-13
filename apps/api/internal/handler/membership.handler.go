package handler

import (
	"tiny-habit-club/api/internal/domain/requestForm"
	"tiny-habit-club/api/internal/domain/responseForm"
	"tiny-habit-club/api/internal/engine"
	"tiny-habit-club/api/internal/usecase"
	"tiny-habit-club/api/shared/middlewares"
	"tiny-habit-club/api/shared/response"
)

// MembershipHandler serves F5: the member list, leaving, removing members and
// deleting the club.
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

func (h *MembershipHandler) List(c *engine.Context) {
	p, _ := middlewares.PrincipalFrom(c)
	list, err := h.uc.ListMembers(c.Request.Context(), p.UserID, c.Param("clubId"))
	if err != nil {
		response.Fail(c, err)
		return
	}
	out := make([]responseForm.ClubMemberResponse, 0, len(list))
	for _, v := range list {
		out = append(out, responseForm.ClubMemberResponse{
			MemberResponse: responseForm.MemberResponse{
				ID: v.Member.PublicID, DisplayName: v.Member.DisplayName, AvatarURL: v.AvatarURL, IsMe: v.IsMe,
			},
			Role: v.Member.Role, JoinedOn: v.JoinedOn.Format(dateLayout),
		})
	}
	response.List(c, out)
}

// Remove reads resetInvite from the query string ("true" resets; anything
// else keeps the link) so the DELETE needs no body.
func (h *MembershipHandler) Remove(c *engine.Context) {
	p, _ := middlewares.PrincipalFrom(c)
	club, err := h.uc.Remove(c.Request.Context(), p.UserID, c.Param("clubId"), c.Param("userId"), c.Query("resetInvite") == "true")
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, ToClubResponse(club))
}

func (h *MembershipHandler) Delete(c *engine.Context) {
	var req requestForm.DeleteClubRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, errBadJSON)
		return
	}
	p, _ := middlewares.PrincipalFrom(c)
	if err := h.uc.DeleteClub(c.Request.Context(), p.UserID, c.Param("clubId"), req.Name); err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, nil)
}
