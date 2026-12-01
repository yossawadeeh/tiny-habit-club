package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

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
type ClubHandler struct{ uc usecase.ClubUsecase }

// NewClubHandler returns the ClubHandler.
func NewClubHandler(uc usecase.ClubUsecase) *ClubHandler { return &ClubHandler{uc: uc} }

// Create godoc
// @Summary      Create a club
// @Description  Creator becomes owner and first member. Max 20 clubs per user, 10 creations per day. US-3.1
// @Tags         clubs
// @Accept       json
// @Produce      json
// @Param        body  body      requestForm.CreateClubRequest  true  "club"
// @Success      201   {object}  response.Envelope{data=responseForm.ClubResponse}
// @Failure      400   {object}  response.Envelope  "CLUB_NAME_LENGTH / CLUB_DESCRIPTION_LENGTH / CLUB_EMOJI_INVALID / GOAL_INVALID"
// @Failure      409   {object}  response.Envelope  "CLUB_LIMIT"
// @Failure      429   {object}  response.Envelope  "CLUB_CREATE_LIMIT"
// @Router       /api/clubs [post]
func (h *ClubHandler) Create(c *gin.Context) {
	var req requestForm.CreateClubRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, errBadJSON)
		return
	}
	p, _ := middlewares.PrincipalFrom(c)
	club, err := h.uc.Create(c.Request.Context(), p.UserID, usecase.CreateClubInput{
		Name: req.Name, Description: req.Description, Emoji: req.Emoji, GoalType: req.GoalType, GoalTarget: req.GoalTarget,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Success(c, http.StatusCreated, "สร้าง Club แล้ว", ToClubResponse(club))
}

// List godoc
// @Summary      My clubs
// @Tags         clubs
// @Produce      json
// @Success      200  {object}  response.Envelope{data=responseForm.ClubListResponse}
// @Router       /api/clubs [get]
func (h *ClubHandler) List(c *gin.Context) {
	p, _ := middlewares.PrincipalFrom(c)
	list, err := h.uc.ListMine(c.Request.Context(), p.UserID)
	if err != nil {
		response.Error(c, err)
		return
	}
	out := responseForm.ClubListResponse{Clubs: make([]responseForm.ClubResponse, 0, len(list)), MaxClubs: constants.MaxClubsPerUser}
	for i := range list {
		out.Clubs = append(out.Clubs, ToClubResponse(&list[i]))
	}
	response.Success(c, http.StatusOK, "", out)
}

// Get godoc
// @Summary      One club (members only)
// @Tags         clubs
// @Produce      json
// @Param        clubId  path      string  true  "club public ID"
// @Success      200     {object}  response.Envelope{data=responseForm.ClubResponse}
// @Failure      404     {object}  response.Envelope  "CLUB_NOT_FOUND (also for non-members)"
// @Router       /api/clubs/{clubId} [get]
func (h *ClubHandler) Get(c *gin.Context) {
	p, _ := middlewares.PrincipalFrom(c)
	club, err := h.uc.Get(c.Request.Context(), p.UserID, c.Param("clubId"))
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Success(c, http.StatusOK, "", ToClubResponse(club))
}

// Update godoc
// @Summary      Edit club name, description and emoji (owner only)
// @Description  Applies immediately. US-3.2 AC1
// @Tags         clubs
// @Accept       json
// @Produce      json
// @Param        clubId  path      string                         true  "club public ID"
// @Param        body    body      requestForm.UpdateClubRequest  true  "club info"
// @Success      200     {object}  response.Envelope{data=responseForm.ClubResponse}
// @Failure      403     {object}  response.Envelope  "CLUB_OWNER_ONLY"
// @Failure      404     {object}  response.Envelope  "CLUB_NOT_FOUND"
// @Router       /api/clubs/{clubId} [patch]
func (h *ClubHandler) Update(c *gin.Context) {
	var req requestForm.UpdateClubRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, errBadJSON)
		return
	}
	p, _ := middlewares.PrincipalFrom(c)
	club, err := h.uc.UpdateInfo(c.Request.Context(), p.UserID, c.Param("clubId"),
		usecase.UpdateClubInput{Name: req.Name, Description: req.Description, Emoji: req.Emoji})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Success(c, http.StatusOK, "บันทึกแล้ว", ToClubResponse(club))
}

// ChangeGoal godoc
// @Summary      Change the goal from the next period (owner only)
// @Description  The new goal starts when the current period ends; the response's pendingGoal shows when. Changing back to the current goal cancels the pending one. US-3.2 AC2
// @Tags         clubs
// @Accept       json
// @Produce      json
// @Param        clubId  path      string                         true  "club public ID"
// @Param        body    body      requestForm.ChangeGoalRequest  true  "new goal"
// @Success      200     {object}  response.Envelope{data=responseForm.ClubResponse}
// @Failure      400     {object}  response.Envelope  "GOAL_INVALID"
// @Failure      403     {object}  response.Envelope  "CLUB_OWNER_ONLY"
// @Router       /api/clubs/{clubId}/goal [put]
func (h *ClubHandler) ChangeGoal(c *gin.Context) {
	var req requestForm.ChangeGoalRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, errBadJSON)
		return
	}
	p, _ := middlewares.PrincipalFrom(c)
	club, err := h.uc.ChangeGoal(c.Request.Context(), p.UserID, c.Param("clubId"), req.GoalType, req.GoalTarget)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Success(c, http.StatusOK, "บันทึกเป้าใหม่แล้ว", ToClubResponse(club))
}

// ResetInvite godoc
// @Summary      Reset the invite link (owner only)
// @Description  The old link stops working at once; members already in are not affected. US-4.2
// @Tags         invites
// @Produce      json
// @Param        clubId  path      string  true  "club public ID"
// @Success      200     {object}  response.Envelope{data=responseForm.ClubResponse}
// @Failure      403     {object}  response.Envelope  "CLUB_OWNER_ONLY"
// @Router       /api/clubs/{clubId}/invite/reset [post]
func (h *ClubHandler) ResetInvite(c *gin.Context) {
	p, _ := middlewares.PrincipalFrom(c)
	club, err := h.uc.ResetInvite(c.Request.Context(), p.UserID, c.Param("clubId"))
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Success(c, http.StatusOK, "รีเซ็ตลิงก์แล้ว", ToClubResponse(club))
}

// PreviewInvite godoc
// @Summary      Preview a club from an invite link (no login needed)
// @Description  Shows emoji, name, goal and member count only. Reset, unknown and deleted-club links all return INVITE_INVALID. US-4.3 AC1, AC6
// @Tags         invites
// @Produce      json
// @Param        token  path      string  true  "invite token"
// @Success      200    {object}  response.Envelope{data=responseForm.InvitePreviewResponse}
// @Failure      404    {object}  response.Envelope  "INVITE_INVALID"
// @Router       /api/invites/{token} [get]
func (h *ClubHandler) PreviewInvite(c *gin.Context) {
	var userID uint
	if p, ok := middlewares.PrincipalFrom(c); ok {
		userID = p.UserID
	}
	prev, err := h.uc.PreviewInvite(c.Request.Context(), c.Param("token"), userID)
	if err != nil {
		response.Error(c, err)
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
	response.Success(c, http.StatusOK, "", out)
}

// Join godoc
// @Summary      Join a club with an invite link
// @Description  Joins right away (no approval). Already a member → returns the club. US-4.3
// @Tags         invites
// @Produce      json
// @Param        token  path      string  true  "invite token"
// @Success      200    {object}  response.Envelope{data=responseForm.ClubResponse}
// @Failure      404    {object}  response.Envelope  "INVITE_INVALID"
// @Failure      409    {object}  response.Envelope  "CLUB_FULL / CLUB_LIMIT"
// @Router       /api/invites/{token}/join [post]
func (h *ClubHandler) Join(c *gin.Context) {
	p, _ := middlewares.PrincipalFrom(c)
	club, err := h.uc.Join(c.Request.Context(), p.UserID, c.Param("token"))
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Success(c, http.StatusOK, "เข้าร่วม Club แล้ว", ToClubResponse(club))
}

// ToClubResponse maps a club summary to its public shape.
func ToClubResponse(s *composeModel.ClubSummary) responseForm.ClubResponse {
	out := responseForm.ClubResponse{
		ID: s.Club.PublicID, Name: s.Club.Name, Description: s.Club.Description, Emoji: s.Club.Emoji,
		Role: s.Role, MemberCount: s.MemberCount, MaxMembers: constants.MaxMembersPerClub,
		StartDate: s.Club.StartDate.Format(dateLayout), Goal: toGoalResponse(s.Goal),
		InviteToken: s.Club.InviteToken,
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
