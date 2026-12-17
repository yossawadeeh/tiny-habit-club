package handler

import (
	"tiny-habit-club/api/internal/domain/requestForm"
	"tiny-habit-club/api/internal/domain/responseForm"
	"tiny-habit-club/api/internal/engine"
	"tiny-habit-club/api/internal/usecase"
	"tiny-habit-club/api/shared/middlewares"
	"tiny-habit-club/api/shared/response"
)

// ReactionHandler serves reactions to check-ins (F8).
type ReactionHandler struct{ uc usecase.ReactionUsecase }

// NewReactionHandler returns the ReactionHandler.
func NewReactionHandler(uc usecase.ReactionUsecase) *ReactionHandler { return &ReactionHandler{uc: uc} }

func (h *ReactionHandler) Set(c *engine.Context) {
	var req requestForm.SetReactionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, errBadJSON)
		return
	}
	p, _ := middlewares.PrincipalFrom(c)
	s, err := h.uc.Set(c.Request.Context(), p.UserID, c.Param("clubId"), c.Param("checkInId"), req.Emoji)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, toReactionSummaryResponse(s))
}

func (h *ReactionHandler) Remove(c *engine.Context) {
	p, _ := middlewares.PrincipalFrom(c)
	s, err := h.uc.Remove(c.Request.Context(), p.UserID, c.Param("clubId"), c.Param("checkInId"))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, toReactionSummaryResponse(s))
}

func toReactionSummaryResponse(s *usecase.ReactionSummary) responseForm.ReactionSummaryResponse {
	out := responseForm.ReactionSummaryResponse{Reactions: toReactionGroups(s.Groups)}
	if s.Mine != "" {
		mine := s.Mine
		out.MyReaction = &mine
	}
	return out
}

func toReactionGroups(groups []usecase.ReactionGroup) []responseForm.ReactionGroupResponse {
	out := make([]responseForm.ReactionGroupResponse, 0, len(groups))
	for _, g := range groups {
		members := make([]responseForm.ReactionMemberResponse, 0, len(g.Members))
		for _, m := range g.Members {
			members = append(members, responseForm.ReactionMemberResponse{ID: m.PublicID, DisplayName: m.DisplayName, IsMe: m.IsMe})
		}
		out = append(out, responseForm.ReactionGroupResponse{Emoji: g.Emoji, Count: len(members), Members: members})
	}
	return out
}
