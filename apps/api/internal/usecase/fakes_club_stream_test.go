package usecase_test

import (
	"context"
	"fmt"
	"sync"
	"time"

	"tiny-habit-club/api/internal/repository"
	"tiny-habit-club/api/internal/usecase"
	"tiny-habit-club/api/models"
	"tiny-habit-club/api/shared/events"
	"tiny-habit-club/api/shared/utils"
)

// fakeTx runs fn without a real transaction.
type fakeTx struct{}

func (fakeTx) InTx(ctx context.Context, fn func(ctx context.Context) error) error { return fn(ctx) }

// fakeStreamLog is an in-memory ClubStreamEventRepository.
type fakeStreamLog struct {
	mu   sync.Mutex
	seq  map[uint]int64
	rows []models.ClubStreamEvent
	gone map[uint]bool // clubs that were deleted
}

func newFakeStreamLog() *fakeStreamLog {
	return &fakeStreamLog{seq: map[uint]int64{}, gone: map[uint]bool{}}
}

func (f *fakeStreamLog) LockClub(_ context.Context, clubID uint) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.gone[clubID] {
		return repository.ErrClubGone
	}
	return nil
}

func (f *fakeStreamLog) Append(_ context.Context, clubID uint, typ string, payload []byte, at time.Time) (*models.ClubStreamEvent, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.gone[clubID] {
		return nil, repository.ErrClubGone
	}
	f.seq[clubID]++
	ev := models.ClubStreamEvent{ClubID: clubID, Seq: f.seq[clubID], Type: typ, Payload: payload, CreatedAt: at}
	f.rows = append(f.rows, ev)
	return &ev, nil
}

func (f *fakeStreamLog) After(_ context.Context, clubID uint, seq int64, limit int) ([]models.ClubStreamEvent, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []models.ClubStreamEvent
	for _, r := range f.rows {
		if r.ClubID == clubID && r.Seq > seq && len(out) < limit {
			out = append(out, r)
		}
	}
	return out, nil
}

func (f *fakeStreamLog) LastSeq(_ context.Context, clubID uint) (int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.seq[clubID], nil
}

func (f *fakeStreamLog) DeleteBefore(_ context.Context, cutoff time.Time) (int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	kept := f.rows[:0]
	var n int64
	for _, r := range f.rows {
		if r.CreatedAt.Before(cutoff) {
			n++
			continue
		}
		kept = append(kept, r)
	}
	f.rows = kept
	return n, nil
}

func (f *fakeStreamLog) all() []models.ClubStreamEvent {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]models.ClubStreamEvent(nil), f.rows...)
}

// anyUsers finds every user ID, with public ID "u<id>".
type anyUsers struct{ repository.UserRepository }

func (anyUsers) FindByID(_ context.Context, id uint) (*models.User, error) {
	return &models.User{ID: id, PublicID: fmt.Sprintf("u%d", id)}, nil
}

// streamParts is the stream plumbing shared by a test's usecases.
type streamParts struct {
	log         *fakeStreamLog
	revocations *events.SessionRevocations
	access      *events.ClubAccess
	hub         *events.ClubStreamHub
	events      *usecase.ClubEventLog
}

func newStreamParts(clock utils.Clock) *streamParts {
	p := &streamParts{log: newFakeStreamLog(), revocations: events.NewSessionRevocations(), access: events.NewClubAccess()}
	p.hub = events.NewClubStreamHub(p.revocations, p.access)
	p.events = usecase.NewClubEventLog(fakeTx{}, p.log, anyUsers{}, p.hub, clock)
	return p
}

// noStream is an event log for tests that don't look at the stream.
func noStream(clock utils.Clock) *usecase.ClubEventLog { return newStreamParts(clock).events }
