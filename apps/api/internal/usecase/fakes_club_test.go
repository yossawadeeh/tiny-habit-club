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
	// afterInviteLookup, when set, runs once FindByInviteToken has returned a
	// club, to let a test change the club before the usecase calls Join.
	afterInviteLookup func()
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
	s := composeModel.ClubSummary{Club: *c, Role: m.Role, JoinedAt: m.JoinedAt, Today: today}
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

func (f *fakeClubs) UpdateInfo(_ context.Context, clubID uint, name string, description *string, emoji string, at time.Time) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	c := f.clubs[clubID]
	c.Name, c.Description, c.Emoji, c.UpdatedAt = name, description, emoji, at
	return nil
}

func (f *fakeClubs) ReplacePendingGoal(_ context.Context, clubID uint, today time.Time, g *models.ClubGoal) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	kept := f.goals[:0]
	for _, x := range f.goals {
		if x.ClubID == clubID && x.EffectiveFrom.After(today) {
			continue
		}
		kept = append(kept, x)
	}
	f.goals = kept
	if g != nil {
		g.ClubID = clubID
		cp := *g
		f.goals = append(f.goals, &cp)
	}
	return nil
}

// addMember makes userID an active member (for owner-only tests).
func (f *fakeClubs) addMember(clubID, userID uint) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.members = append(f.members, &models.ClubMember{ClubID: clubID, UserID: userID, Role: models.RoleMember, JoinedAt: time.Now()})
}

func (f *fakeClubs) addMemberAt(clubID, userID uint, at time.Time) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.members = append(f.members, &models.ClubMember{ClubID: clubID, UserID: userID, Role: models.RoleMember, JoinedAt: at})
}

func (f *fakeClubs) FindByInviteToken(_ context.Context, token string, today time.Time) (*composeModel.ClubSummary, error) {
	s, err := f.findByInviteToken(token, today)
	if err == nil && f.afterInviteLookup != nil {
		f.afterInviteLookup()
	}
	return s, err
}

func (f *fakeClubs) findByInviteToken(token string, today time.Time) (*composeModel.ClubSummary, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, c := range f.clubs {
		if c.InviteToken == token && token != "" {
			s := f.summary(c, &models.ClubMember{}, today)
			return &s, nil
		}
	}
	return nil, repository.ErrNotFound
}

func (f *fakeClubs) MemberClubID(_ context.Context, publicID string, userID uint) (uint, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, m := range f.members {
		if f.clubs[m.ClubID].PublicID == publicID && m.UserID == userID && m.LeftAt == nil {
			return m.ClubID, nil
		}
	}
	return 0, repository.ErrNotFound
}

func (f *fakeClubs) IsActiveMember(_ context.Context, clubID, userID uint) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, m := range f.members {
		if m.ClubID == clubID && m.UserID == userID && m.LeftAt == nil {
			return true, nil
		}
	}
	return false, nil
}

func (f *fakeClubs) Join(_ context.Context, clubID, userID uint, inviteToken string, at time.Time, maxMembers, maxClubs int) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if c, ok := f.clubs[clubID]; !ok || c.InviteToken != inviteToken {
		return repository.ErrNotFound
	}
	count := 0
	for _, m := range f.members {
		if m.ClubID == clubID && m.LeftAt == nil {
			if m.UserID == userID {
				return repository.ErrAlreadyMember
			}
			count++
		}
	}
	if count >= maxMembers {
		return repository.ErrClubFull
	}
	if f.activeCount(userID) >= maxClubs {
		return repository.ErrMembershipLimit
	}
	f.members = append(f.members, &models.ClubMember{ClubID: clubID, UserID: userID, Role: models.RoleMember, JoinedAt: at})
	return nil
}

func (f *fakeClubs) SetInviteToken(_ context.Context, clubID uint, token string, _ time.Time) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.clubs[clubID].InviteToken = token
	return nil
}
