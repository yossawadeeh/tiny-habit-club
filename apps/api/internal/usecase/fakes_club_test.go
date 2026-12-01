package usecase_test

import (
	"context"
	"sort"
	"sync"
	"time"

	"tiny-habit-club/api/internal/repository"
	"tiny-habit-club/api/models"
	"tiny-habit-club/api/models/composeModel"
)

// fakeClubs is an in-memory ClubRepository.
type fakeClubs struct {
	mu      sync.Mutex
	nextID  uint
	clubs   map[uint]*models.Club
	members []*models.ClubMember
	goals   []*models.ClubGoal
}

func newFakeClubs() *fakeClubs { return &fakeClubs{clubs: map[uint]*models.Club{}} }

func (f *fakeClubs) activeCount(userID uint) int {
	n := 0
	for _, m := range f.members {
		if m.UserID == userID && m.LeftAt == nil {
			n++
		}
	}
	return n
}

func (f *fakeClubs) CreateForOwner(_ context.Context, c *models.Club, g *models.ClubGoal, joinedAt time.Time, maxClubs int) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.activeCount(c.OwnerID) >= maxClubs {
		return repository.ErrMembershipLimit
	}
	f.nextID++
	c.ID = f.nextID
	cp := *c
	f.clubs[c.ID] = &cp
	g.ClubID = c.ID
	gc := *g
	f.goals = append(f.goals, &gc)
	f.members = append(f.members, &models.ClubMember{ClubID: c.ID, UserID: c.OwnerID, Role: models.RoleOwner, JoinedAt: joinedAt})
	return nil
}

func (f *fakeClubs) summary(c *models.Club, m *models.ClubMember, today time.Time) composeModel.ClubSummary {
	s := composeModel.ClubSummary{Club: *c, Role: m.Role}
	for _, x := range f.members {
		if x.ClubID == c.ID && x.LeftAt == nil {
			s.MemberCount++
		}
	}
	var gs []*models.ClubGoal
	for _, g := range f.goals {
		if g.ClubID == c.ID {
			gs = append(gs, g)
		}
	}
	sort.Slice(gs, func(i, j int) bool { return gs[i].EffectiveFrom.Before(gs[j].EffectiveFrom) })
	for _, g := range gs {
		if !g.EffectiveFrom.After(today) {
			s.Goal = *g
		} else {
			cp := *g
			s.PendingGoal = &cp
		}
	}
	return s
}

func (f *fakeClubs) ListForUser(_ context.Context, userID uint, today time.Time) ([]composeModel.ClubSummary, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []composeModel.ClubSummary
	for _, m := range f.members {
		if m.UserID == userID && m.LeftAt == nil {
			out = append(out, f.summary(f.clubs[m.ClubID], m, today))
		}
	}
	return out, nil
}

func (f *fakeClubs) FindForMember(_ context.Context, publicID string, userID uint, today time.Time) (*composeModel.ClubSummary, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, m := range f.members {
		c := f.clubs[m.ClubID]
		if c.PublicID == publicID && m.UserID == userID && m.LeftAt == nil {
			s := f.summary(c, m, today)
			return &s, nil
		}
	}
	return nil, repository.ErrNotFound
}
