package usecase_test

import (
	"context"
	"errors"
	"fmt"
	"time"

	"tiny-habit-club/api/internal/repository"
	"tiny-habit-club/api/models"
	"tiny-habit-club/api/models/composeModel"
	"tiny-habit-club/api/third-party/storage"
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

func (f *fakeClubs) ListActive(_ context.Context, clubID uint) ([]composeModel.Member, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []composeModel.Member
	for _, m := range f.members {
		if m.ClubID == clubID && m.LeftAt == nil {
			out = append(out, composeModel.Member{
				UserID: m.UserID, PublicID: fakeUserPublicID(m.UserID), DisplayName: fmt.Sprintf("user %d", m.UserID),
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

// fakeMembership is the in-memory MembershipRepository: memberships live in
// fakeClubs, and DeleteClub also clears the club's check-ins and their files.
type fakeMembership struct {
	*fakeClubs
	checkIns *fakeCheckIns
	files    *fakeFiles
}

func (f *fakeMembership) DeleteClub(_ context.Context, clubID uint) ([]string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, ok := f.clubs[clubID]; !ok {
		return nil, repository.ErrNotFound
	}
	delete(f.clubs, clubID)
	keptMembers := f.members[:0]
	for _, m := range f.members {
		if m.ClubID != clubID {
			keptMembers = append(keptMembers, m)
		}
	}
	f.members = keptMembers
	keptGoals := f.goals[:0]
	for _, g := range f.goals {
		if g.ClubID != clubID {
			keptGoals = append(keptGoals, g)
		}
	}
	f.goals = keptGoals

	var keys []string
	f.checkIns.mu.Lock()
	f.files.mu.Lock()
	keptCheckIns := f.checkIns.rows[:0]
	for _, c := range f.checkIns.rows {
		if c.ClubID != clubID {
			keptCheckIns = append(keptCheckIns, c)
			continue
		}
		if c.FileID != nil {
			if file, ok := f.files.rows[*c.FileID]; ok {
				keys = append(keys, file.StorageKey)
				delete(f.files.rows, file.ID)
			}
		}
	}
	f.checkIns.rows = keptCheckIns
	f.files.mu.Unlock()
	f.checkIns.mu.Unlock()
	return keys, nil
}

// failingStorage fails to delete the given keys.
type failingStorage struct {
	*fakeStorage
	fail map[string]bool
}

func (f *failingStorage) Delete(ctx context.Context, key string) error {
	if f.fail[key] {
		return errors.New("storage unavailable")
	}
	return f.fakeStorage.Delete(ctx, key)
}

func (f *failingStorage) DeleteMany(ctx context.Context, keys []string) ([]storage.DeleteFailure, error) {
	var failed []storage.DeleteFailure
	var ok []string
	for _, k := range keys {
		if f.fail[k] {
			failed = append(failed, storage.DeleteFailure{Key: k, Reason: "AccessDenied: denied"})
		} else {
			ok = append(ok, k)
		}
	}
	more, err := f.fakeStorage.DeleteMany(ctx, ok)
	return append(failed, more...), err
}

// panickingStorage panics when asked to delete many keys.
type panickingStorage struct{ *fakeStorage }

func (panickingStorage) DeleteMany(context.Context, []string) ([]storage.DeleteFailure, error) {
	panic("boom")
}

// cancelAfterDelete cancels the request context as soon as the club rows are
// deleted: the owner's tab closed or the client gave up.
type cancelAfterDelete struct {
	*fakeMembership
	cancel context.CancelFunc
}

func (f *cancelAfterDelete) DeleteClub(ctx context.Context, clubID uint) ([]string, error) {
	keys, err := f.fakeMembership.DeleteClub(ctx, clubID)
	f.cancel()
	return keys, err
}
