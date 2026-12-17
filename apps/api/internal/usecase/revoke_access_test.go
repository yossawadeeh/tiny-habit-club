package usecase_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"go.uber.org/zap"

	"tiny-habit-club/api/internal/repository"
	"tiny-habit-club/api/internal/usecase"
	"tiny-habit-club/api/models"
	"tiny-habit-club/api/models/composeModel"
	"tiny-habit-club/api/shared/events"
	"tiny-habit-club/api/shared/utils"
)

// revokeEnv is newStreamEnv plus the membership usecase on the same stream
// plumbing: user 7 owns the club, user 8 has joined it.
type revokeEnv struct {
	*streamEnv
	members usecase.MembershipUsecase
	friend  utils.Principal
	revoked []events.MembershipRevoked
	deleted []events.ClubDeleted
}

func newRevokeEnv(t *testing.T) *revokeEnv {
	t.Helper()
	se := newStreamEnv(t)
	e := &revokeEnv{streamEnv: se}
	e.friend = utils.Principal{UserID: friendOfStream, UserPublicID: "u8", SessionID: 80, SessionPublicID: "s8"}
	checkIns := newFakeCheckIns()
	repo := &fakeMembership{fakeClubs: se.ce.clubs, checkIns: checkIns, files: newFakeFiles(checkIns)}
	e.members = usecase.NewMembershipUsecase(testConfig(t), se.ce.clubs, repo, se.ce.acts, newFakeStorage(), se.ce.clock, zap.NewNop(),
		se.parts.events, se.parts.access)
	se.parts.access.OnMembershipRevoked(func(ev events.MembershipRevoked) { e.revoked = append(e.revoked, ev) })
	se.parts.access.OnClubDeleted(func(ev events.ClubDeleted) { e.deleted = append(e.deleted, ev) })
	return e
}

// openAs opens p's stream (session token tok) and runs it.
func (e *revokeEnv) openAs(t *testing.T, p utils.Principal, tok string) (recWriter, chan error) {
	t.Helper()
	s, err := e.uc.Open(context.Background(), p, tok, e.clubID, "")
	if err != nil {
		t.Fatal(err)
	}
	w := newRecWriter()
	done := make(chan error, 1)
	go func() { done <- s.Run(context.Background(), w) }()
	t.Cleanup(s.Close)
	wantEvent(t, w.next(t), 0, usecase.StreamEventReady)
	return w, done
}

func dataOf(t *testing.T, l sseLine) map[string]string {
	t.Helper()
	var m map[string]string
	if err := json.Unmarshal([]byte(l.data), &m); err != nil {
		t.Fatalf("data %q: %v", l.data, err)
	}
	return m
}

// Every tab of a member who leaves gets access.revoked and ends at once;
// the others get member.left through the log (US-5.1 AC3, AC5, E17, RT-S5).
func TestLeavingEndsEveryStreamOfTheMemberUS51AC3(t *testing.T) {
	e := newRevokeEnv(t)
	tab1, done1 := e.openAs(t, e.friend, "tok8")
	tab2, done2 := e.openAs(t, e.friend, "tok8")
	owner, ownerDone := e.openAs(t, e.owner, "tok7")

	if err := e.members.Leave(context.Background(), friendOfStream, e.clubID); err != nil {
		t.Fatal(err)
	}
	for _, tab := range []struct {
		w    recWriter
		done chan error
	}{{tab1, done1}, {tab2, done2}} {
		got := tab.w.next(t)
		wantEvent(t, got, 0, models.StreamAccessRevoked)
		if d := dataOf(t, got); d["reason"] != "left" {
			t.Fatalf("data = %v", d)
		}
		waitEnded(t, tab.done)
	}
	got := owner.next(t)
	wantEvent(t, got, 1, models.StreamMemberLeft)
	if d := dataOf(t, got); d["memberId"] != "u8" {
		t.Fatalf("data = %v", d)
	}
	select {
	case err := <-ownerDone:
		t.Fatalf("owner's stream ended: %v", err)
	default:
	}
	if logged := e.parts.log.all(); len(logged) != 1 || logged[0].Type != models.StreamMemberLeft {
		t.Fatalf("log = %+v", logged)
	}
	if len(e.revoked) != 1 || e.revoked[0] != (events.MembershipRevoked{ClubID: e.clubDBID, UserID: friendOfStream, Reason: events.RevokeLeft}) {
		t.Fatalf("revoked = %+v", e.revoked)
	}
	// Reconnecting is refused like any outsider (RT-S5).
	_, err := e.uc.Open(context.Background(), e.friend, "tok8", e.clubID, "1")
	wantAppError(t, err, usecase.ErrClubNotFound)
}

// Removing a member has the same outcome, with reason removed and
// member.removed for the rest (US-5.2 AC2).
func TestRemovedMemberIsCutOffAtOnceUS52AC2(t *testing.T) {
	e := newRevokeEnv(t)
	friend, friendDone := e.openAs(t, e.friend, "tok8")
	owner, _ := e.openAs(t, e.owner, "tok7")

	if _, err := e.members.Remove(context.Background(), 7, e.clubID, "u8", true); err != nil {
		t.Fatal(err)
	}
	got := friend.next(t)
	wantEvent(t, got, 0, models.StreamAccessRevoked)
	if d := dataOf(t, got); d["reason"] != "removed" {
		t.Fatalf("data = %v", d)
	}
	waitEnded(t, friendDone)
	got = owner.next(t)
	wantEvent(t, got, 1, models.StreamMemberRemoved)
	if d := dataOf(t, got); d["memberId"] != "u8" {
		t.Fatalf("data = %v", d)
	}
	if len(e.revoked) != 1 || e.revoked[0].Reason != events.RevokeRemoved {
		t.Fatalf("revoked = %+v", e.revoked)
	}
}

// Deleting the club sends club.deleted to every stream of it and ends them;
// nothing is logged, as the club's log goes with it (US-5.3 AC3, E6).
func TestDeletingTheClubEndsEveryStreamUS53AC3(t *testing.T) {
	e := newRevokeEnv(t)
	owner, ownerDone := e.openAs(t, e.owner, "tok7")
	friend, friendDone := e.openAs(t, e.friend, "tok8")

	if err := e.members.DeleteClub(context.Background(), 7, e.clubID, "วิ่งเช้า 3 กม."); err != nil {
		t.Fatal(err)
	}
	for _, s := range []struct {
		w    recWriter
		done chan error
	}{{owner, ownerDone}, {friend, friendDone}} {
		wantEvent(t, s.w.next(t), 0, models.StreamClubDeleted)
		waitEnded(t, s.done)
	}
	if len(e.deleted) != 1 || e.deleted[0].ClubID != e.clubDBID {
		t.Fatalf("deleted = %+v", e.deleted)
	}
	if n := len(e.parts.log.all()); n != 0 {
		t.Fatalf("%d events logged", n)
	}
	_, err := e.uc.Open(context.Background(), e.friend, "tok8", e.clubID, "")
	wantAppError(t, err, usecase.ErrClubNotFound)
}

// Refused or repeated changes publish nothing.
func TestFailedMembershipChangesPublishNothing(t *testing.T) {
	e := newRevokeEnv(t)
	ctx := context.Background()
	wantAppError(t, e.members.Leave(ctx, 7, e.clubID), usecase.ErrClubOwnerCannotLeave)
	_, err := e.members.Remove(ctx, friendOfStream, e.clubID, "u7", false)
	wantAppError(t, err, usecase.ErrClubOwnerOnly)
	wantAppError(t, e.members.DeleteClub(ctx, 7, e.clubID, "ชื่ออื่น"), usecase.ErrClubDeleteNameMismatch)
	if err := e.members.Leave(ctx, friendOfStream, e.clubID); err != nil {
		t.Fatal(err)
	}
	wantAppError(t, e.members.Leave(ctx, friendOfStream, e.clubID), usecase.ErrClubNotFound)
	if len(e.revoked) != 1 || len(e.deleted) != 0 || len(e.parts.log.all()) != 1 {
		t.Fatalf("revoked %+v, deleted %+v, log %+v", e.revoked, e.deleted, e.parts.log.all())
	}
}

// leavesDuringOpen is a ClubRepository whose FindForMember lets the member
// through, then has them leave (committed and published) before Open
// subscribes: the moment a revoke could slip past a stream being opened.
type leavesDuringOpen struct {
	repository.ClubRepository
	leave func()
}

func (l leavesDuringOpen) FindForMember(ctx context.Context, publicID string, userID uint, today time.Time) (*composeModel.ClubSummary, error) {
	c, err := l.ClubRepository.FindForMember(ctx, publicID, userID, today)
	if err == nil && l.leave != nil {
		l.leave()
	}
	return c, err
}

// A stream opened while its member leaves is refused, not left open until
// the next heartbeat (RT-S5).
func TestStreamOpenedWhileTheMemberLeavesIsRefusedRTS5(t *testing.T) {
	e := newRevokeEnv(t)
	clubs := leavesDuringOpen{ClubRepository: e.ce.clubs, leave: func() {
		if err := e.members.Leave(context.Background(), friendOfStream, e.clubID); err != nil {
			t.Error(err)
		}
	}}
	uc := usecase.NewClubStreamUsecase(testConfig(t), clubs, e.parts.log, e.parts.hub, e.sessions, e.ce.clock, zap.NewNop())
	_, err := uc.Open(context.Background(), e.friend, "tok8", e.clubID, "")
	wantAppError(t, err, usecase.ErrClubNotFound)
}

// A stream that loses access before it starts writing sends nothing it had
// queued (missed events, reset, ready): only access.revoked (review of 049).
func TestRevokedStreamSendsNoQueuedEventsOnlyAccessRevoked(t *testing.T) {
	for name, last := range map[string]string{"replay": "0", "reset": "abc"} {
		t.Run(name, func(t *testing.T) {
			e := newRevokeEnv(t)
			e.appendN(t, 3)
			s, err := e.uc.Open(context.Background(), e.friend, "tok8", e.clubID, last)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(s.Close)
			e.parts.access.PublishMembershipRevoked(events.MembershipRevoked{ClubID: e.clubDBID, UserID: friendOfStream, Reason: events.RevokeLeft})
			w := newRecWriter()
			if err := s.Run(context.Background(), w); err != nil {
				t.Fatal(err)
			}
			if got := w.next(t); got.comment || got.typ != models.StreamAccessRevoked {
				t.Fatalf("got %+v, want access.revoked first", got)
			}
			w.none(t)
		})
	}
}

// Events that arrive with the revoke never follow it, whatever the order the
// stream reads them in.
func TestRevokedStreamWritesNothingAfterAccessRevoked(t *testing.T) {
	for range 20 {
		e := newRevokeEnv(t)
		w, done := e.openAs(t, e.friend, "tok8")
		e.appendN(t, 1)
		e.parts.hub.Publish(events.ClubEvent{ClubID: e.clubDBID, Seq: 2, Type: models.StreamCheckInUpdated}) // seq 1 missing: catch-up
		e.parts.access.PublishMembershipRevoked(events.MembershipRevoked{ClubID: e.clubDBID, UserID: friendOfStream, Reason: events.RevokeLeft})
		waitEnded(t, done)
		var got []string
		for len(w.ch) > 0 {
			got = append(got, (<-w.ch).typ)
		}
		if len(got) == 0 || got[len(got)-1] != models.StreamAccessRevoked {
			t.Fatalf("writes = %v, want access.revoked last", got)
		}
	}
}
