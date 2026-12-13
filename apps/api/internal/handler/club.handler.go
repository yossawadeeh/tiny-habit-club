package handler

import (
	"tiny-habit-club/api/internal/engine"

	"tiny-habit-club/api/internal/domain/requestForm"
	"tiny-habit-club/api/internal/domain/responseForm"
	"tiny-habit-club/api/internal/usecase"
	"tiny-habit-club/api/models"
	"tiny-habit-club/api/models/composeModel"
	"tiny-habit-club/api/shared/constants"
	"tiny-habit-club/api/shared/middlewares"
	"tiny-habit-club/api/shared/response"
)

const dateLayout = "2006-01-02"

// ClubHandler serves clubs (F3).
type ClubHandler struct {
	uc       usecase.ClubUsecase
	progress usecase.ProgressUsecase
}

// NewClubHandler returns the ClubHandler.
func NewClubHandler(uc usecase.ClubUsecase, progress usecase.ProgressUsecase) *ClubHandler {
	return &ClubHandler{uc: uc, progress: progress}
}

func (h *ClubHandler) Create(c *engine.Context) {
	var req requestForm.CreateClubRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, errBadJSON)
		return
	}
	p, _ := middlewares.PrincipalFrom(c)
	club, err := h.uc.Create(c.Request.Context(), p.UserID, usecase.CreateClubInput{
		Name: req.Name, Description: req.Description, Emoji: req.Emoji, GoalType: req.GoalType, GoalTarget: req.GoalTarget,
	})
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Created(c, ToClubResponse(club))
}

func (h *ClubHandler) List(c *engine.Context) {
	p, _ := middlewares.PrincipalFrom(c)
	list, err := h.progress.Home(c.Request.Context(), p.UserID)
	if err != nil {
		response.Fail(c, err)
		return
	}
	out := make([]responseForm.ClubResponse, 0, len(list))
	for i := range list {
		r := ToClubResponse(&list[i].Club)
		mine := toPeriodProgress(list[i].Mine)
		r.MyProgress, r.CheckedInCount = &mine, &list[i].CheckedInCount
		out = append(out, r)
	}
	response.List(c, out)
}

func (h *ClubHandler) Get(c *engine.Context) {
	p, _ := middlewares.PrincipalFrom(c)
	club, err := h.uc.Get(c.Request.Context(), p.UserID, c.Param("clubId"))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, ToClubResponse(club))
}

func (h *ClubHandler) Update(c *engine.Context) {
	var req requestForm.UpdateClubRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, errBadJSON)
		return
	}
	p, _ := middlewares.PrincipalFrom(c)
	club, err := h.uc.UpdateInfo(c.Request.Context(), p.UserID, c.Param("clubId"),
		usecase.UpdateClubInput{Name: req.Name, Description: req.Description, Emoji: req.Emoji})
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, ToClubResponse(club))
}

func (h *ClubHandler) ChangeGoal(c *engine.Context) {
	var req requestForm.ChangeGoalRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, errBadJSON)
		return
	}
	p, _ := middlewares.PrincipalFrom(c)
	club, err := h.uc.ChangeGoal(c.Request.Context(), p.UserID, c.Param("clubId"), req.GoalType, req.GoalTarget)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, ToClubResponse(club))
}

func (h *ClubHandler) ResetInvite(c *engine.Context) {
	p, _ := middlewares.PrincipalFrom(c)
	club, err := h.uc.ResetInvite(c.Request.Context(), p.UserID, c.Param("clubId"))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, ToClubResponse(club))
}

func (h *ClubHandler) PreviewInvite(c *engine.Context) {
	var userID uint
	if p, ok := middlewares.PrincipalFrom(c); ok {
		userID = p.UserID
	}
	prev, err := h.uc.PreviewInvite(c.Request.Context(), c.Param("token"), userID)
	if err != nil {
		response.Fail(c, err)
		return
	}
	s := prev.Club
	out := responseForm.InvitePreviewResponse{
		Name: s.Club.Name, Emoji: s.Club.Emoji, Goal: toGoalResponse(s.Goal),
		MemberCount: s.MemberCount, MaxMembers: constants.MaxMembersPerClub,
		IsFull: s.MemberCount >= constants.MaxMembersPerClub, IsMember: prev.IsMember,
	}
	if prev.IsMember {
		id := s.Club.PublicID
		out.ClubID = &id
	}
	response.OK(c, out)
}

func (h *ClubHandler) Join(c *engine.Context) {
	p, _ := middlewares.PrincipalFrom(c)
	club, err := h.uc.Join(c.Request.Context(), p.UserID, c.Param("token"))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, ToClubResponse(club))
}

// ToClubResponse maps a club summary to its public shape.
func ToClubResponse(s *composeModel.ClubSummary) responseForm.ClubResponse {
	out := responseForm.ClubResponse{
		ID: s.Club.PublicID, Name: s.Club.Name, Description: s.Club.Description, Emoji: s.Club.Emoji,
		Role: s.Role, MemberCount: s.MemberCount, MaxMembers: constants.MaxMembersPerClub,
		StartDate: s.Club.StartDate.Format(dateLayout), Goal: toGoalResponse(s.Goal),
		InviteToken: s.Club.InviteToken, Today: s.Today.Format(dateLayout),
	}
	if s.MyCheckIn != nil {
		ci := ToCheckInResponse(s.MyCheckIn)
		out.MyCheckIn = &ci
	}
	if s.PendingGoal != nil {
		g := toGoalResponse(*s.PendingGoal)
		out.PendingGoal = &g
	}
	return out
}

func toGoalResponse(g models.ClubGoal) responseForm.GoalResponse {
	return responseForm.GoalResponse{Type: g.GoalType, Target: g.Target, EffectiveFrom: g.EffectiveFrom.Format(dateLayout)}
}
