package handler

import (
	"tiny-habit-club/api/internal/domain/responseForm"
	"tiny-habit-club/api/internal/engine"
	"tiny-habit-club/api/internal/usecase"
	"tiny-habit-club/api/shared/middlewares"
	"tiny-habit-club/api/shared/response"
	"tiny-habit-club/api/shared/utils"
)

// ProgressHandler serves F7 for the club page.
type ProgressHandler struct{ uc usecase.ProgressUsecase }

// NewProgressHandler returns the ProgressHandler.
func NewProgressHandler(uc usecase.ProgressUsecase) *ProgressHandler {
	return &ProgressHandler{uc: uc}
}

// ClubToday is the "วันนี้ของ Club" card and the "🎯 เป้าของรอบนี้" box.
func (h *ProgressHandler) ClubToday(c *engine.Context) {
	p, _ := middlewares.PrincipalFrom(c)
	cp, err := h.uc.ClubToday(c.Request.Context(), p.UserID, c.Param("clubId"))
	if err != nil {
		response.Fail(c, err)
		return
	}
	out := responseForm.ClubProgressResponse{
		Today: cp.Today.Format(dateLayout), Goal: toGoalResponse(cp.Club.Goal),
		PeriodEnd: cp.PeriodEnd.Format(dateLayout), DaysLeft: cp.DaysLeft,
		MemberCount: len(cp.Members), ReachedCount: cp.ReachedCount,
		CheckedIn:    make([]responseForm.CheckedInMemberResponse, 0, len(cp.CheckedIn)),
		NotCheckedIn: make([]responseForm.MemberResponse, 0, len(cp.NotCheckedIn)),
		Members:      make([]responseForm.MemberProgressResponse, 0, len(cp.Members)),
	}
	for _, m := range cp.CheckedIn {
		out.CheckedIn = append(out.CheckedIn, responseForm.CheckedInMemberResponse{
			Member: toMemberResponse(m), CheckIn: ToCheckInResponse(m.TodayCheckIn),
		})
	}
	for _, m := range cp.NotCheckedIn {
		out.NotCheckedIn = append(out.NotCheckedIn, toMemberResponse(m))
	}
	for _, m := range cp.Members {
		out.Members = append(out.Members, responseForm.MemberProgressResponse{
			Member: toMemberResponse(m), Progress: toPeriodProgress(m.Progress),
		})
	}
	response.OK(c, out)
}

func toMemberResponse(m usecase.MemberProgress) responseForm.MemberResponse {
	return responseForm.MemberResponse{
		ID: m.Member.PublicID, DisplayName: m.Member.DisplayName, AvatarURL: m.AvatarURL, IsMe: m.IsMe,
	}
}

func toPeriodProgress(p utils.Progress) responseForm.PeriodProgressResponse {
	out := responseForm.PeriodProgressResponse{
		Badge: string(p.Badge), DaysLeft: p.DaysLeft, Missing: p.Missing, CheckedInToday: p.CheckedInToday,
		Streak: responseForm.StreakResponse{Current: p.Streak.Current, GoalType: p.Streak.GoalType},
	}
	if cur := p.Current; cur != nil {
		out.GoalType, out.Count, out.Target, out.Reached = cur.GoalType, cur.Count, cur.Target, cur.Reached
	}
	return out
}
