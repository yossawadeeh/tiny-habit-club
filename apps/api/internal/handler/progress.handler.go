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
			Member: toMemberResponse(m), CheckIn: ToCheckInResponse(m.TodayCheckIn), OverGoal: m.TodayOverGoal,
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
	if l := cp.Longest; l != nil {
		out.LongestStreak = &responseForm.ClubLongestStreakResponse{
			Member: toMemberResponse(*l), Longest: l.Progress.Streak.Longest, GoalType: l.Progress.Streak.GoalType,
		}
	}
	response.OK(c, out)
}

// MemberHistory is a member's month in the history calendar (US-7.2 AC3–AC4).
func (h *ProgressHandler) MemberHistory(c *engine.Context) {
	p, _ := middlewares.PrincipalFrom(c)
	mh, err := h.uc.MemberHistory(c.Request.Context(), p.UserID, c.Param("clubId"), c.Param("userId"), c.Query("month"))
	if err != nil {
		response.Fail(c, err)
		return
	}
	out := responseForm.MemberHistoryResponse{
		Member: responseForm.MemberResponse{
			ID: mh.Member.PublicID, DisplayName: mh.Member.DisplayName, AvatarURL: mh.AvatarURL, IsMe: mh.IsMe,
		},
		Today: mh.Today.Format(dateLayout), Month: mh.Month.Format(monthLayout),
		FirstMonth: mh.History.FirstMonth.Format(monthLayout), LastMonth: mh.Today.Format(monthLayout),
		Days:    make([]responseForm.HistoryDayResponse, 0, len(mh.History.Days)),
		Periods: make([]responseForm.HistoryPeriodResponse, 0, len(mh.History.Periods)),
		Streak:  toStreak(mh.History.Streak),
	}
	for _, d := range mh.History.Days {
		day := responseForm.HistoryDayResponse{Date: d.Date.Format(dateLayout), State: string(d.State), OverGoal: d.OverGoal}
		if ci := mh.CheckIns[day.Date]; ci != nil {
			r := ToCheckInResponse(ci)
			day.CheckIn = &r
		}
		out.Days = append(out.Days, day)
	}
	for _, per := range mh.History.Periods {
		out.Periods = append(out.Periods, responseForm.HistoryPeriodResponse{
			GoalType: per.GoalType, Start: per.Start.Format(dateLayout), End: per.End.Format(dateLayout),
			Count: per.Count, Target: per.Target, Partial: per.Partial, Reached: per.Reached, Status: string(per.Status),
		})
	}
	response.OK(c, out)
}

const monthLayout = "2006-01"

func toStreak(s utils.Streak) responseForm.StreakResponse {
	return responseForm.StreakResponse{Current: s.Current, Longest: s.Longest, GoalType: s.GoalType}
}

func toMemberResponse(m usecase.MemberProgress) responseForm.MemberResponse {
	return responseForm.MemberResponse{
		ID: m.Member.PublicID, DisplayName: m.Member.DisplayName, AvatarURL: m.AvatarURL, IsMe: m.IsMe,
	}
}

func toPeriodProgress(p utils.Progress) responseForm.PeriodProgressResponse {
	out := responseForm.PeriodProgressResponse{
		Badge: string(p.Badge), DaysLeft: p.DaysLeft, Missing: p.Missing, CheckedInToday: p.CheckedInToday,
		Streak: toStreak(p.Streak),
	}
	if cur := p.Current; cur != nil {
		out.GoalType, out.Count, out.Target, out.Reached = cur.GoalType, cur.Count, cur.Target, cur.Reached
	}
	return out
}
