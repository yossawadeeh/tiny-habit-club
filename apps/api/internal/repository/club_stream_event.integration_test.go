//go:build integration

package repository_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"tiny-habit-club/api/internal/repo"
	"tiny-habit-club/api/internal/repository"
	"tiny-habit-club/api/models"
	"tiny-habit-club/api/shared/utils"
)

func newStreamClub(t *testing.T, db *repo.DB) *models.Club {
	t.Helper()
	ctx := context.Background()
	u := newUser("stream-" + utils.NewPublicID() + "@x.com")
	if err := repository.NewUserRepository(db).Create(ctx, u); err != nil {
		t.Fatal(err)
	}
	c, g := newClub(u.ID, time.Date(2026, 11, 25, 0, 0, 0, 0, time.UTC))
	if err := repository.NewClubRepository(db).CreateForOwner(ctx, c, g, time.Now(), 20); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		db.Exec("DELETE FROM clubs WHERE id = ?", c.ID)
		db.Delete(&models.User{}, u.ID)
	})
	return c
}

// Two transactions log an event of the same club at once. The second waits
// for the first to commit, so seq order is commit order: a client that saw
// seq 11 can never later miss a 10 that committed after it (RT-S3).
func TestStreamSeqFollowsCommitOrder(t *testing.T) {
	db := openMigratedDB(t)
	log := repository.NewClubStreamEventRepository(db)
	club := newStreamClub(t, db)
	ctx := context.Background()
	at := time.Now()

	firstAppended := make(chan int64)
	releaseFirst := make(chan struct{})
	firstDone := make(chan error)
	go func() {
		firstDone <- db.InTx(ctx, func(ctx context.Context) error {
			if err := log.LockClub(ctx, club.ID); err != nil {
				return err
			}
			ev, err := log.Append(ctx, club.ID, "first", []byte(`{}`), at)
			if err != nil {
				return err
			}
			firstAppended <- ev.Seq
			<-releaseFirst
			return nil
		})
	}()
	firstSeq := <-firstAppended

	secondSeq := make(chan int64, 1)
	secondDone := make(chan error)
	go func() {
		secondDone <- db.InTx(ctx, func(ctx context.Context) error {
			if err := log.LockClub(ctx, club.ID); err != nil {
				return err
			}
			ev, err := log.Append(ctx, club.ID, "second", []byte(`{}`), at)
			if err != nil {
				return err
			}
			secondSeq <- ev.Seq
			return nil
		})
	}()

	select {
	case err := <-secondDone:
		t.Fatalf("second transaction finished before the first committed: %v", err)
	case <-time.After(300 * time.Millisecond):
	}
	// Nothing of the open transaction is visible yet.
	if evs, err := log.After(ctx, club.ID, 0, 10); err != nil || len(evs) != 0 {
		t.Fatalf("uncommitted events visible: %+v %v", evs, err)
	}

	close(releaseFirst)
	if err := <-firstDone; err != nil {
		t.Fatal(err)
	}
	if err := <-secondDone; err != nil {
		t.Fatal(err)
	}
	if got := <-secondSeq; got != firstSeq+1 {
		t.Fatalf("second seq = %d, want %d", got, firstSeq+1)
	}
	evs, err := log.After(ctx, club.ID, 0, 10)
	if err != nil || len(evs) != 2 || evs[0].Type != "first" || evs[1].Type != "second" ||
		evs[0].Seq != firstSeq || evs[1].Seq != firstSeq+1 {
		t.Fatalf("log = %+v (%v)", evs, err)
	}
	if last, err := log.LastSeq(ctx, club.ID); err != nil || last != firstSeq+1 {
		t.Fatalf("LastSeq = %d %v", last, err)
	}
}

func TestStreamLogReadsAndTrims(t *testing.T) {
	db := openMigratedDB(t)
	log := repository.NewClubStreamEventRepository(db)
	club := newStreamClub(t, db)
	ctx := context.Background()
	old := time.Now().Add(-25 * time.Hour)
	fresh := time.Now()

	if last, err := log.LastSeq(ctx, club.ID); err != nil || last != 0 {
		t.Fatalf("LastSeq of a new club = %d %v", last, err)
	}
	for i, at := range []time.Time{old, old, fresh} {
		ev, err := log.Append(ctx, club.ID, models.StreamCheckInCreated, []byte(`{"checkInId":"x"}`), at)
		if err != nil || ev.Seq != int64(i+1) {
			t.Fatalf("append %d: %+v %v", i, ev, err)
		}
	}
	evs, err := log.After(ctx, club.ID, 1, 1)
	if err != nil || len(evs) != 1 || evs[0].Seq != 2 || string(evs[0].Payload) != `{"checkInId": "x"}` {
		t.Fatalf("After(1, limit 1) = %+v %v", evs, err)
	}

	if _, err := log.DeleteBefore(ctx, time.Now().Add(-24*time.Hour)); err != nil {
		t.Fatal(err)
	}
	evs, _ = log.After(ctx, club.ID, 0, 10)
	if len(evs) != 1 || evs[0].Seq != 3 {
		t.Fatalf("after trimming = %+v, want only seq 3", evs)
	}
	// The counter is not reset by trimming.
	if last, _ := log.LastSeq(ctx, club.ID); last != 3 {
		t.Fatalf("LastSeq after trimming = %d", last)
	}

	missing := uint(1 << 40)
	if err := db.InTx(ctx, func(ctx context.Context) error { return log.LockClub(ctx, missing) }); !errors.Is(err, repository.ErrClubGone) {
		t.Fatalf("LockClub of a missing club = %v", err)
	}
	if _, err := log.Append(ctx, missing, "x", []byte(`{}`), fresh); !errors.Is(err, repository.ErrClubGone) {
		t.Fatalf("Append to a missing club = %v", err)
	}
	if _, err := log.LastSeq(ctx, missing); !errors.Is(err, repository.ErrClubGone) {
		t.Fatalf("LastSeq of a missing club = %v", err)
	}
}
