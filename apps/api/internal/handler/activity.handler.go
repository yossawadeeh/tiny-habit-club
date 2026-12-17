package handler

import (
	"encoding/json"
	"strconv"
	"time"

	"tiny-habit-club/api/internal/domain/responseForm"
	"tiny-habit-club/api/internal/engine"
	"tiny-habit-club/api/internal/usecase"
	"tiny-habit-club/api/models"
	"tiny-habit-club/api/shared/middlewares"
	"tiny-habit-club/api/shared/response"
)

// ActivityHandler serves the club's activity feed (F9, US-9.1).
type ActivityHandler struct{ uc usecase.ActivityUsecase }

// NewActivityHandler returns the ActivityHandler.
func NewActivityHandler(uc usecase.ActivityUsecase) *ActivityHandler { return &ActivityHandler{uc: uc} }

func (h *ActivityHandler) List(c *engine.Context) {
	p, _ := middlewares.PrincipalFrom(c)
	page, err := h.uc.List(c.Request.Context(), p.UserID, c.Param("clubId"), c.Query("before"))
	if err != nil {
		response.Fail(c, err)
		return
	}
	out := responseForm.ActivityPageResponse{Items: make([]responseForm.ActivityResponse, 0, len(page.Items))}
	for i := range page.Items {
		out.Items = append(out.Items, toActivityResponse(&page.Items[i]))
	}
	if page.NextBefore != 0 {
		s := strconv.FormatUint(uint64(page.NextBefore), 10)
		out.NextBefore = &s
	}
	response.OK(c, out)
}

func (h *ActivityHandler) Get(c *engine.Context) {
	p, _ := middlewares.PrincipalFrom(c)
	v, err := h.uc.Get(c.Request.Context(), p.UserID, c.Param("clubId"), c.Param("activityId"))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, toActivityResponse(v))
}

func toActivityResponse(v *usecase.ActivityView) responseForm.ActivityResponse {
	a := v.Item.Activity
	out := responseForm.ActivityResponse{
		ID: strconv.FormatUint(uint64(a.ID), 10), Type: a.Type, CreatedAt: a.CreatedAt.Format(time.RFC3339),
		Actor: responseForm.ActivityActorResponse{
			MemberResponse: responseForm.MemberResponse{ID: v.Item.Actor.PublicID, DisplayName: v.Item.Actor.DisplayName,
				AvatarURL: v.AvatarURL, IsMe: v.IsMe},
			HasLeft: v.HasLeft,
		},
	}
	if v.Item.CheckIn != nil {
		ci := ToCheckInResponse(v.Item.CheckIn)
		out.CheckIn = &ci
	}
	out.Reactions = []responseForm.ReactionGroupResponse{}
	if v.Item.CheckIn != nil {
		sum := toReactionSummaryResponse(&v.Reactions)
		out.Reactions, out.MyReaction = sum.Reactions, sum.MyReaction
	}
	if r := v.Item.Reaction; r != nil {
		out.Reaction = &responseForm.ActivityReactionResponse{Emoji: r.Emoji, CheckInID: r.CheckInPublicID,
			Owner: responseForm.ReactionMemberResponse{ID: r.OwnerPublicID, DisplayName: r.OwnerName, IsMe: v.OwnerIsMe}}
	}
	out.ChangedFields = []string{}
	var d models.ActivityData
	if len(a.Data) > 0 && json.Unmarshal(a.Data, &d) == nil {
		if d.Fields != nil {
			out.ChangedFields = d.Fields
		}
		if d.GoalType != "" {
			g := responseForm.ActivityGoalResponse{Type: d.GoalType, Target: d.Target}
			if d.EffectiveFrom != "" {
				g.EffectiveFrom = &d.EffectiveFrom
			}
			out.Goal = &g
		}
	}
	return out
}
