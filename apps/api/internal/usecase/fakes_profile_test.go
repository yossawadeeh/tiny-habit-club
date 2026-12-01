package usecase_test

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"tiny-habit-club/api/internal/repository"
)

var errFakeDB = errors.New("fake db down")

func (f *fakeUsers) UpdateDisplayName(_ context.Context, id uint, name string, at time.Time) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	x, ok := f.byID[id]
	if !ok {
		return repository.ErrNotFound
	}
	x.DisplayName = name
	x.UpdatedAt = at
	return nil
}

func (f *fakeUsers) SetAvatarKey(_ context.Context, id uint, key *string, at time.Time) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.failSetAvatar {
		f.failSetAvatar = false
		return errFakeDB
	}
	x, ok := f.byID[id]
	if !ok {
		return repository.ErrNotFound
	}
	x.AvatarKey = key
	x.UpdatedAt = at
	return nil
}

type fakeRateLimits struct {
	mu     sync.Mutex
	events map[string][]time.Time
}

func newFakeRateLimits() *fakeRateLimits { return &fakeRateLimits{events: map[string][]time.Time{}} }

func rlKey(userID uint, action string) string { return fmt.Sprintf("%d/%s", userID, action) }

func (f *fakeRateLimits) Record(_ context.Context, userID uint, action string, at time.Time) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	k := rlKey(userID, action)
	f.events[k] = append(f.events[k], at)
	return nil
}

func (f *fakeRateLimits) CountSince(_ context.Context, userID uint, action string, since time.Time) (int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var n int64
	for _, t := range f.events[rlKey(userID, action)] {
		if t.After(since) {
			n++
		}
	}
	return n, nil
}

// fakeStorage keeps objects in memory.
type fakeStorage struct {
	mu      sync.Mutex
	objects map[string][]byte
}

func newFakeStorage() *fakeStorage { return &fakeStorage{objects: map[string][]byte{}} }

func (f *fakeStorage) Put(_ context.Context, key string, data []byte, _ string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.objects[key] = data
	return nil
}

func (f *fakeStorage) Delete(_ context.Context, key string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.objects, key)
	return nil
}

func (f *fakeStorage) PresignGet(_ context.Context, key string, ttl time.Duration) (string, error) {
	return "https://fake-s3.test/" + key + "?ttl=" + ttl.String(), nil
}

func (f *fakeStorage) keys() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]string, 0, len(f.objects))
	for k := range f.objects {
		out = append(out, k)
	}
	return out
}
