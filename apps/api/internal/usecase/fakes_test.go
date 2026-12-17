package usecase_test

import (
	"context"
	"strings"
	"sync"
	"time"

	"tiny-habit-club/api/internal/repository"
	"tiny-habit-club/api/models"
)

// In-memory repositories for usecase tests. They mimic the DB contract that
// matters here: email is case-insensitive and unique (CITEXT UNIQUE).

type fakeUsers struct {
	mu     sync.Mutex
	nextID uint
	byID   map[uint]*models.User

	failSetAvatar bool // next SetAvatarKey fails (simulated DB error)
	outbox        *fakeOutbox
	sessions      *fakeSessions // revoked by ResetToTemporary, when set
}

func newFakeUsers() *fakeUsers {
	return &fakeUsers{byID: map[uint]*models.User{}, outbox: newFakeOutbox()}
}

func (f *fakeUsers) Create(_ context.Context, u *models.User) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, x := range f.byID {
		if strings.EqualFold(x.Email, u.Email) {
			return repository.ErrDuplicate
		}
	}
	f.nextID++
	u.ID = f.nextID
	cp := *u
	f.byID[u.ID] = &cp
	return nil
}

func (f *fakeUsers) FindByEmail(_ context.Context, email string) (*models.User, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, x := range f.byID {
		if strings.EqualFold(x.Email, email) {
			cp := *x
			return &cp, nil
		}
	}
	return nil, repository.ErrNotFound
}

func (f *fakeUsers) FindByID(_ context.Context, id uint) (*models.User, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if x, ok := f.byID[id]; ok {
		cp := *x
		return &cp, nil
	}
	return nil, repository.ErrNotFound
}

func (f *fakeUsers) UpdatePassword(_ context.Context, id uint, hash string, at time.Time) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	x, ok := f.byID[id]
	if !ok {
		return repository.ErrNotFound
	}
	x.PasswordHash = hash
	x.PasswordChangedAt = at
	x.MustChangePassword = false
	return nil
}

// ResetToTemporary mimics the transaction: the sessions (if linked) are
// revoked along with the password and flag.
func (f *fakeUsers) ResetToTemporary(ctx context.Context, id uint, hash string, at time.Time) error {
	if err := f.UpdatePassword(ctx, id, hash, at); err != nil {
		return err
	}
	f.mu.Lock()
	f.byID[id].MustChangePassword = true
	f.mu.Unlock()
	if f.sessions != nil {
		_, _ = f.sessions.RevokeAllExcept(ctx, id, 0, at)
	}
	return nil
}

type fakeSessions struct {
	mu     sync.Mutex
	nextID uint
	byID   map[uint]*models.Session
}

func newFakeSessions() *fakeSessions { return &fakeSessions{byID: map[uint]*models.Session{}} }

func (f *fakeSessions) Create(_ context.Context, s *models.Session) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.nextID++
	s.ID = f.nextID
	cp := *s
	f.byID[s.ID] = &cp
	return nil
}

func (f *fakeSessions) find(match func(*models.Session) bool) (*models.Session, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, s := range f.byID {
		if match(s) {
			cp := *s
			return &cp, nil
		}
	}
	return nil, repository.ErrNotFound
}

func (f *fakeSessions) FindByPublicID(_ context.Context, id string) (*models.Session, error) {
	return f.find(func(s *models.Session) bool { return s.PublicID == id })
}

func (f *fakeSessions) FindByRefreshHash(_ context.Context, h string) (*models.Session, error) {
	return f.find(func(s *models.Session) bool { return s.RefreshTokenHash == h })
}

func (f *fakeSessions) Touch(_ context.Context, id uint, at time.Time) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if s, ok := f.byID[id]; ok && s.RevokedAt == nil {
		s.LastUsedAt = at
	}
	return nil
}

func (f *fakeSessions) Revoke(_ context.Context, id uint, at time.Time) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if s, ok := f.byID[id]; ok && s.RevokedAt == nil {
		t := at
		s.RevokedAt = &t
	}
	return nil
}

func (f *fakeSessions) RevokeAllExcept(_ context.Context, userID, keepID uint, at time.Time) ([]string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var ids []string
	for _, s := range f.byID {
		if s.UserID == userID && s.ID != keepID && s.RevokedAt == nil {
			t := at
			s.RevokedAt = &t
			ids = append(ids, s.PublicID)
		}
	}
	return ids, nil
}

type fakeAttempts struct {
	mu       sync.Mutex
	failures map[string][]time.Time
	locks    map[string]time.Time
}

func newFakeAttempts() *fakeAttempts {
	return &fakeAttempts{failures: map[string][]time.Time{}, locks: map[string]time.Time{}}
}

func (f *fakeAttempts) RecordFailure(_ context.Context, email string, at time.Time) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	k := strings.ToLower(email)
	f.failures[k] = append(f.failures[k], at)
	return nil
}

func (f *fakeAttempts) CountFailuresSince(_ context.Context, email string, since time.Time) (int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var n int64
	for _, t := range f.failures[strings.ToLower(email)] {
		if t.After(since) {
			n++
		}
	}
	return n, nil
}

func (f *fakeAttempts) ClearFailures(_ context.Context, email string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.failures, strings.ToLower(email))
	return nil
}

func (f *fakeAttempts) LockedUntil(_ context.Context, email string) (*time.Time, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if t, ok := f.locks[strings.ToLower(email)]; ok {
		return &t, nil
	}
	return nil, nil
}

func (f *fakeAttempts) SetLock(_ context.Context, email string, until time.Time) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.locks[strings.ToLower(email)] = until
	return nil
}

func (f *fakeAttempts) ClearLock(_ context.Context, email string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.locks, strings.ToLower(email))
	return nil
}
