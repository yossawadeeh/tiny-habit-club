package usecase_test

import (
	"context"
	"sort"
	"time"

	"tiny-habit-club/api/internal/repository"
	"tiny-habit-club/api/models"
	"tiny-habit-club/api/models/composeModel"
)

// fakeProgress reads the other fakes, like the real repository reads the tables.
type fakeProgress struct {
	clubs    *fakeClubs
	checkIns *fakeCheckIns
	users    *fakeUsers
}

func (f *fakeProgress) Goals(_ context.Context, clubIDs []uint) (map[uint][]models.ClubGoal, error) {
	f.clubs.mu.Lock()
	defer f.clubs.mu.Unlock()
	out := map[uint][]models.ClubGoal{}
	for _, id := range clubIDs {
		for _, g := range f.clubs.goals {
			if g.ClubID == id {
				out[id] = append(out[id], *g)
			}
		}
		sort.SliceStable(out[id], func(i, j int) bool { return out[id][i].EffectiveFrom.Before(out[id][j].EffectiveFrom) })
	}
	return out, nil
}

func (f *fakeProgress) ActiveMembers(_ context.Context, clubID uint) ([]composeModel.Member, error) {
	f.clubs.mu.Lock()
	defer f.clubs.mu.Unlock()
	var out []composeModel.Member
	for _, m := range f.clubs.members {
		if m.ClubID != clubID || m.LeftAt != nil {
			continue
		}
		u := f.users.byID[m.UserID]
		out = append(out, composeModel.Member{UserID: m.UserID, PublicID: u.PublicID, DisplayName: u.DisplayName,
			AvatarKey: u.AvatarKey, Role: m.Role, JoinedAt: m.JoinedAt})
	}
	return out, nil
}

func (f *fakeProgress) CheckIns(_ context.Context, clubIDs, userIDs []uint, since time.Time) ([]models.CheckIn, error) {
	f.checkIns.mu.Lock()
	defer f.checkIns.mu.Unlock()
	in := func(ids []uint, id uint) bool {
		for _, x := range ids {
			if x == id {
				return true
			}
		}
		return false
	}
	var out []models.CheckIn
	for _, c := range f.checkIns.rows {
		if in(clubIDs, c.ClubID) && in(userIDs, c.UserID) && c.CheckDate.Format("2006-01-02") >= since.Format("2006-01-02") {
			out = append(out, *c)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].CreatedAt.Before(out[j].CreatedAt) })
	return out, nil
}

func (f *fakeProgress) CheckedInCounts(ctx context.Context, clubIDs []uint, day time.Time) (map[uint]int, error) {
	out := map[uint]int{}
	for _, id := range clubIDs {
		members, _ := f.ActiveMembers(ctx, id)
		f.checkIns.mu.Lock()
		for _, m := range members {
			for _, c := range f.checkIns.rows {
				if c.ClubID == id && c.UserID == m.UserID && sameDay(c.CheckDate, day) {
					out[id]++
				}
			}
		}
		f.checkIns.mu.Unlock()
	}
	return out, nil
}

func (f *fakeProgress) Memberships(_ context.Context, clubID uint, userPublicID string) (*composeModel.MemberJoins, error) {
	var user *models.User
	for _, u := range f.users.byID {
		if u.PublicID == userPublicID {
			user = u
		}
	}
	if user == nil {
		return nil, repository.ErrNotFound
	}
	f.clubs.mu.Lock()
	defer f.clubs.mu.Unlock()
	out := &composeModel.MemberJoins{UserID: user.ID, PublicID: user.PublicID, DisplayName: user.DisplayName, AvatarKey: user.AvatarKey}
	for _, m := range f.clubs.members {
		if m.ClubID == clubID && m.UserID == user.ID {
			out.Joins = append(out.Joins, *m)
		}
	}
	if len(out.Joins) == 0 {
		return nil, repository.ErrNotFound
	}
	sort.SliceStable(out.Joins, func(i, j int) bool { return out.Joins[i].JoinedAt.Before(out.Joins[j].JoinedAt) })
	return out, nil
}
