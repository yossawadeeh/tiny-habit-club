package usecase_test

import (
	"context"
	"fmt"
	"time"

	"tiny-habit-club/api/internal/repository"
	"tiny-habit-club/api/models"
	"tiny-habit-club/api/models/composeModel"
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

// fakeUserPublicID is the public id the fake gives user n ("u7" for user 7).
func fakeUserPublicID(n uint) string { return fmt.Sprintf("u%d", n) }

func (f *fakeClubs) ListActive(_ context.Context, clubID uint) ([]composeModel.ClubMemberSummary, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []composeModel.ClubMemberSummary
	for _, m := range f.members {
		if m.ClubID == clubID && m.LeftAt == nil {
			out = append(out, composeModel.ClubMemberSummary{
				UserID: m.UserID, UserPublicID: fakeUserPublicID(m.UserID), DisplayName: fmt.Sprintf("user %d", m.UserID),
				Role: m.Role, JoinedAt: m.JoinedAt,
			})
		}
	}
	return out, nil
}

func (f *fakeClubs) FindActive(_ context.Context, clubID uint, userPublicID string) (*models.ClubMember, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, m := range f.members {
		if m.ClubID == clubID && m.LeftAt == nil && fakeUserPublicID(m.UserID) == userPublicID {
			cp := *m
			return &cp, nil
		}
	}
	return nil, repository.ErrNotFound
}

func (f *fakeClubs) Remove(ctx context.Context, clubID, userID uint, at time.Time, newInviteToken string) error {
	if err := f.Leave(ctx, clubID, userID, at); err != nil {
		return err
	}
	if newInviteToken != "" {
		f.mu.Lock()
		f.clubs[clubID].InviteToken = newInviteToken
		f.mu.Unlock()
	}
	return nil
}
