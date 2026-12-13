package usecase

import (
	"context"
	"errors"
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
