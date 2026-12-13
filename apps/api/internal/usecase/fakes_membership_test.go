package usecase_test

import (
	"context"
	"time"

	"tiny-habit-club/api/internal/repository"
	"tiny-habit-club/api/models"
)

// fakeClubs also serves as the in-memory MembershipRepository: memberships
// live in fakeClubs.members.

func (f *fakeClubs) Leave(_ context.Context, clubID, userID uint, at time.Time) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, m := range f.members {
		if m.ClubID == clubID && m.UserID == userID && m.LeftAt == nil && m.Role == models.RoleMember {
			left := at
			m.LeftAt = &left
			return nil
		}
	}
	return repository.ErrNotFound
}

// memberRows returns every membership row of userID in clubID, oldest first.
func (f *fakeClubs) memberRows(clubID, userID uint) []models.ClubMember {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []models.ClubMember
	for _, m := range f.members {
		if m.ClubID == clubID && m.UserID == userID {
			out = append(out, *m)
		}
	}
	return out
}
