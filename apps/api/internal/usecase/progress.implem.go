package usecase

import (
	"context"
	"errors"
	"regexp"
	"sort"
	"time"

	"golang.org/x/text/collate"
	"golang.org/x/text/language"

	"tiny-habit-club/api/infrastructure/config"
	"tiny-habit-club/api/internal/repository"
	"tiny-habit-club/api/models"
	apperror "tiny-habit-club/api/shared/error"
	"tiny-habit-club/api/shared/utils"
	"tiny-habit-club/api/third-party/storage"
)

var (
	ErrHistoryMonthInvalid = apperror.BadRequest("HISTORY_MONTH_INVALID", "ดูประวัติของเดือนนี้ไม่ได้")
	// ErrHistoryMemberNotFound has the same code as membership's
	// ErrMemberNotFound (task 025): the member isn't (or no longer) in the club.
	ErrHistoryMemberNotFound = apperror.NotFound("MEMBER_NOT_FOUND", "ไม่พบสมาชิกคนนี้ใน Club")
)

var monthPattern = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}$`)

type progressUsecase struct {
	cfg      *config.Config
	clubs    repository.ClubRepository
	progress repository.ProgressRepository
	storage  storage.Storage
	clock    utils.Clock
}

// NewProgressUsecase returns the ProgressUsecase.
func NewProgressUsecase(cfg *config.Config, clubs repository.ClubRepository, progress repository.ProgressRepository,
	st storage.Storage, clock utils.Clock) ProgressUsecase {
	return &progressUsecase{cfg: cfg, clubs: clubs, progress: progress, storage: st, clock: clock}
}

func (u *progressUsecase) ClubToday(ctx context.Context, userID uint, clubPublicID string) (*ClubProgress, error) {
	today := utils.Today(u.clock, u.cfg.Location)
	club, err := u.clubs.FindForMember(ctx, clubPublicID, userID, today)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, ErrClubNotFound
	}
	if err != nil {
		return nil, apperror.Internal(err)
	}
	ids := []uint{club.Club.ID}
	goals, err := u.progress.Goals(ctx, ids)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	members, err := u.progress.ActiveMembers(ctx, club.Club.ID)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	userIDs := make([]uint, len(members))
	since := today
	for i, m := range members {
		userIDs[i] = m.UserID
		if d := utils.DateIn(m.JoinedAt, u.cfg.Location); d.Before(since) {
			since = d
		}
	}
	checkIns, err := u.progress.CheckIns(ctx, ids, userIDs, since)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	byUser := map[uint][]models.CheckIn{}
	for _, c := range checkIns {
		byUser[c.UserID] = append(byUser[c.UserID], c)
	}

	out := &ClubProgress{Club: club, Today: today}
	changes := goalChanges(goals[club.Club.ID])
	for _, m := range members {
		mp := MemberProgress{Member: m, IsMe: m.UserID == userID}
		mp.Progress = u.compute(changes, m.JoinedAt, byUser[m.UserID], today)
		for i, c := range byUser[m.UserID] {
			if c.CheckDate.Format(dateLayout) == today.Format(dateLayout) {
				mp.TodayCheckIn = &byUser[m.UserID][i]
			}
		}
		if m.AvatarKey != nil {
			url, err := u.storage.PresignGet(ctx, *m.AvatarKey, AvatarURLTTL)
			if err != nil {
				return nil, apperror.Internal(err)
			}
			mp.AvatarURL = &url
		}
		if cur := mp.Progress.Current; cur != nil {
			for _, day := range cur.OverGoal {
				mp.TodayOverGoal = mp.TodayOverGoal || day.Equal(today)
			}
			if cur.Reached {
				out.ReachedCount++
			}
			if mp.IsMe || out.PeriodEnd.IsZero() {
				out.PeriodEnd, out.DaysLeft = cur.End, mp.Progress.DaysLeft
			}
		}
		out.Members = append(out.Members, mp)
		if mp.TodayCheckIn != nil {
			out.CheckedIn = append(out.CheckedIn, mp)
		} else {
			out.NotCheckedIn = append(out.NotCheckedIn, mp)
		}
	}

	byName := collate.New(language.Thai)
	nameLess := func(a, b MemberProgress) bool {
		return byName.CompareString(a.Member.DisplayName, b.Member.DisplayName) < 0
	}
	sort.SliceStable(out.Members, func(i, j int) bool {
		a, b := out.Members[i], out.Members[j]
		if a.Progress.Missing != b.Progress.Missing {
			return a.Progress.Missing > b.Progress.Missing
		}
		return nameLess(a, b)
	})
	sort.SliceStable(out.CheckedIn, func(i, j int) bool {
		return out.CheckedIn[i].TodayCheckIn.CreatedAt.Before(out.CheckedIn[j].TodayCheckIn.CreatedAt)
	})
	sort.SliceStable(out.NotCheckedIn, func(i, j int) bool { return nameLess(out.NotCheckedIn[i], out.NotCheckedIn[j]) })
	out.Longest = longestStreak(out.Members, nameLess)
	return out, nil
}

// longestStreak is US-7.2 AC5 among the members given (active ones only):
// the highest longest streak, on a tie whoever reached it first, then by
// name. Nil when nobody has one ([C #34]).
func longestStreak(members []MemberProgress, nameLess func(a, b MemberProgress) bool) *MemberProgress {
	var best *MemberProgress
	for i := range members {
		m := &members[i]
		s := m.Progress.Streak
		if s.Longest == 0 {
			continue
		}
		if best == nil {
			best = m
			continue
		}
		b := best.Progress.Streak
		switch {
		case s.Longest != b.Longest:
			if s.Longest > b.Longest {
				best = m
			}
		case s.LongestReachedOn != nil && b.LongestReachedOn != nil && !s.LongestReachedOn.Equal(*b.LongestReachedOn):
			if s.LongestReachedOn.Before(*b.LongestReachedOn) {
				best = m
			}
		case nameLess(*m, *best):
			best = m
		}
	}
	if best == nil {
		return nil
	}
	cp := *best
	return &cp
}

func (u *progressUsecase) MemberHistory(ctx context.Context, userID uint, clubPublicID, memberPublicID, month string) (*MemberHistory, error) {
	loc := u.cfg.Location
	today := utils.Today(u.clock, loc)
	club, err := u.clubs.FindForMember(ctx, clubPublicID, userID, today)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, ErrClubNotFound
	}
	if err != nil {
		return nil, apperror.Internal(err)
	}
	thisMonth := time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, loc)
	monthStart := thisMonth
	if month != "" {
		if !monthPattern.MatchString(month) {
			return nil, ErrHistoryMonthInvalid
		}
		if monthStart, err = time.ParseInLocation("2006-01", month, loc); err != nil {
			return nil, ErrHistoryMonthInvalid
		}
	}
	if monthStart.After(thisMonth) {
		return nil, ErrHistoryMonthInvalid
	}

	member, err := u.progress.Memberships(ctx, club.Club.ID, memberPublicID)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, ErrHistoryMemberNotFound
	}
	if err != nil {
		return nil, apperror.Internal(err)
	}
	if member.Active() == nil {
		return nil, ErrHistoryMemberNotFound
	}
	ids := []uint{club.Club.ID}
	goals, err := u.progress.Goals(ctx, ids)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	// Every check-in since the first join: the streak needs the latest join
	// onward, the calendar keeps the days before a rejoin (E13).
	since := utils.DateIn(member.Joins[0].JoinedAt, loc)
	checkIns, err := u.progress.CheckIns(ctx, ids, []uint{member.UserID}, since)
	if err != nil {
		return nil, apperror.Internal(err)
	}

	in := utils.HistoryInput{
		Goals: goalChanges(goals[club.Club.ID]), Month: monthStart, Today: today, Location: loc,
		CheckIns: make([]utils.HistoryCheckIn, len(checkIns)),
	}
	for _, j := range member.Joins {
		in.Memberships = append(in.Memberships, utils.Membership{JoinedAt: j.JoinedAt, LeftAt: j.LeftAt})
	}
	out := &MemberHistory{
		Member: *member, IsMe: member.UserID == userID, Today: today, Month: monthStart,
		CheckIns: map[string]*models.CheckIn{},
	}
	nextMonth := monthStart.AddDate(0, 1, 0).Format(dateLayout)
	for i, c := range checkIns {
		in.CheckIns[i] = utils.HistoryCheckIn{Day: c.CheckDate, Backdated: c.IsBackdated}
		if day := c.CheckDate.Format(dateLayout); day >= monthStart.Format(dateLayout) && day < nextMonth {
			out.CheckIns[day] = &checkIns[i]
		}
	}
	out.History = utils.MonthHistory(in)
	if monthStart.Before(out.History.FirstMonth) {
		return nil, ErrHistoryMonthInvalid
	}
	if member.AvatarKey != nil {
		url, err := u.storage.PresignGet(ctx, *member.AvatarKey, AvatarURLTTL)
		if err != nil {
			return nil, apperror.Internal(err)
		}
		out.AvatarURL = &url
	}
	return out, nil
}

func (u *progressUsecase) Home(ctx context.Context, userID uint) ([]HomeClub, error) {
	today := utils.Today(u.clock, u.cfg.Location)
	list, err := u.clubs.ListForUser(ctx, userID, today)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	ids := make([]uint, len(list))
	since := today
	for i, s := range list {
		ids[i] = s.Club.ID
		if d := utils.DateIn(s.JoinedAt, u.cfg.Location); d.Before(since) {
			since = d
		}
	}
	goals, err := u.progress.Goals(ctx, ids)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	mine, err := u.progress.CheckIns(ctx, ids, []uint{userID}, since)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	counts, err := u.progress.CheckedInCounts(ctx, ids, today)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	byClub := map[uint][]models.CheckIn{}
	for _, c := range mine {
		byClub[c.ClubID] = append(byClub[c.ClubID], c)
	}
	out := make([]HomeClub, len(list))
	for i, s := range list {
		out[i] = HomeClub{
			Club:           s,
			Mine:           u.compute(goalChanges(goals[s.Club.ID]), s.JoinedAt, byClub[s.Club.ID], today),
			CheckedInCount: counts[s.Club.ID],
		}
	}
	// US-3.3 AC3: at risk, then not checked in today, then the rest.
	group := func(h HomeClub) int {
		switch {
		case h.Mine.Badge == utils.BadgeAtRisk:
			return 0
		case !h.Mine.CheckedInToday:
			return 1
		default:
			return 2
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return group(out[i]) < group(out[j]) })
	return out, nil
}

func (u *progressUsecase) compute(goals []utils.GoalChange, since time.Time, checkIns []models.CheckIn, today time.Time) utils.Progress {
	days := make([]time.Time, len(checkIns))
	for i, c := range checkIns {
		days[i] = c.CheckDate
	}
	return utils.ComputeProgress(utils.ProgressInput{
		Goals: goals, MemberSince: since, CheckIns: days, Today: today, Location: u.cfg.Location,
	})
}

func goalChanges(goals []models.ClubGoal) []utils.GoalChange {
	out := make([]utils.GoalChange, len(goals))
	for i, g := range goals {
		out[i] = utils.GoalChange{GoalType: g.GoalType, Target: g.Target, EffectiveFrom: g.EffectiveFrom}
	}
	return out
}
