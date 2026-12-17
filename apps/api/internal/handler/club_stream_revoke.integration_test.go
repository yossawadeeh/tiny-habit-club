//go:build integration

package handler_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"
)

// revokeWithin is how fast a stream that lost access must end (task 049 AC).
const revokeWithin = 2 * time.Second

func reasonOf(t *testing.T, ev sseEvent) string {
	t.Helper()
	var d struct {
		Reason string `json:"reason"`
	}
	if err := json.Unmarshal([]byte(ev.Data), &d); err != nil {
		t.Fatalf("data %q: %v", ev.Data, err)
	}
	return d.Reason
}

func memberIDOf(t *testing.T, ev sseEvent) string {
	t.Helper()
	var d struct {
		MemberID string `json:"memberId"`
	}
	if err := json.Unmarshal([]byte(ev.Data), &d); err != nil {
		t.Fatalf("data %q: %v", ev.Data, err)
	}
	return d.MemberID
}

func myID(t *testing.T, s *streamServer, c *http.Client) string {
	t.Helper()
	var me struct {
		ID string `json:"id"`
	}
	if st, code := send(t, c, http.MethodGet, s.srv.URL+"/api/auth/me", "", nil, &me); st != 200 {
		t.Fatalf("me: %d %s", st, code)
	}
	return me.ID
}

// Two tabs of a member, then the member leaves (or is removed): both tabs get
// access.revoked and end within 2 seconds, reconnecting gets 404, and the
// others get member.left (or member.removed) through the log, so a resume
// replays it (US-5.1 AC3, US-5.2 AC2, E17, RT-S5).
func TestLeavingOrBeingRemovedEndsTheStreamsAtOnceUS51AC3US52AC2(t *testing.T) {
	for _, tc := range []struct {
		reason, event string
		end           func(t *testing.T, s *streamServer, owner, friend *http.Client, base string)
	}{
		{"left", "member.left", func(t *testing.T, _ *streamServer, _, friend *http.Client, base string) {
			if st, code := send(t, friend, http.MethodPost, base+"/leave", "", nil, nil); st != 200 {
				t.Fatalf("leave: %d %s", st, code)
			}
		}},
		{"removed", "member.removed", func(t *testing.T, s *streamServer, owner, friend *http.Client, base string) {
			if st, code := send(t, owner, http.MethodDelete, base+"/members/"+myID(t, s, friend)+"?resetInvite=true",
				"", nil, nil); st != 200 {
				t.Fatalf("remove: %d %s", st, code)
			}
		}},
	} {
		t.Run(tc.reason, func(t *testing.T) {
			s := newStreamServer(t, 25*time.Second)
			owner, _ := signUpAs(t, s.srv, "มายด์")
			friend, _ := signUpAs(t, s.srv, "บอส")
			base, _ := newStreamClub(t, s, owner, friend)
			friendID := myID(t, s, friend)

			tab1 := openStream(t, friend, base+"/stream", "")
			tab2 := openStream(t, friend, base+"/stream", "")
			ownerTab := openStream(t, owner, base+"/stream", "")
			for _, c := range []*sseConn{tab1, tab2, ownerTab} {
				c.want(t, "0", "ready")
			}

			tc.end(t, s, owner, friend, base)
			for _, c := range []*sseConn{tab1, tab2} {
				ev := c.want(t, "0", "access.revoked")
				if got := reasonOf(t, ev); got != tc.reason {
					t.Fatalf("reason = %q, want %q", got, tc.reason)
				}
				c.waitEnded(t, revokeWithin)
			}
			ev := ownerTab.want(t, "1", tc.event)
			if got := memberIDOf(t, ev); got != friendID {
				t.Fatalf("memberId = %q, want %q", got, friendID)
			}
			ownerTab.stillOpen(t)

			again := openStream(t, friend, base+"/stream", "0")
			if again.status != http.StatusNotFound || !strings.Contains(again.body, "CLUB_NOT_FOUND") {
				t.Fatalf("reconnect: %d %s", again.status, again.body)
			}
			// Logged like any club change: an owner who was away gets it on resume.
			resumed := openStream(t, owner, base+"/stream", "0")
			resumed.want(t, "1", tc.event)
			resumed.want(t, "1", "ready")
		})
	}
}

// Two members have the club open, then the owner deletes it: both get
// club.deleted and end within 2 seconds; reconnecting gets 404 (US-5.3 AC3, E6).
func TestDeletingTheClubEndsEveryStreamUS53AC3E6(t *testing.T) {
	s := newStreamServer(t, 25*time.Second)
	owner, _ := signUpAs(t, s.srv, "มายด์")
	friend, _ := signUpAs(t, s.srv, "บอส")
	base, name := newStreamClub(t, s, owner, friend)

	ownerTab := openStream(t, owner, base+"/stream", "")
	friendTab := openStream(t, friend, base+"/stream", "")
	for _, c := range []*sseConn{ownerTab, friendTab} {
		c.want(t, "0", "ready")
	}
	checkIn(t, owner, base, "")
	for _, c := range []*sseConn{ownerTab, friendTab} {
		c.want(t, "1", "checkin.created")
	}

	if st, code := send(t, owner, http.MethodDelete, base, "application/json",
		strings.NewReader(`{"name":"`+name+`"}`), nil); st != 200 {
		t.Fatalf("delete: %d %s", st, code)
	}
	for _, c := range []*sseConn{ownerTab, friendTab} {
		c.want(t, "1", "club.deleted")
		c.waitEnded(t, revokeWithin)
	}
	for _, c := range []*http.Client{owner, friend} {
		again := openStream(t, c, base+"/stream", "1")
		if again.status != http.StatusNotFound || !strings.Contains(again.body, "CLUB_NOT_FOUND") {
			t.Fatalf("reconnect: %d %s", again.status, again.body)
		}
	}
}
