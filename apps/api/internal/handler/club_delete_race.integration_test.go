//go:build integration

package handler_test

import (
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"gorm.io/gorm"
)

// Cancelling and making check-ins, and a member leaving, while the owner
// deletes the club: every write locks the club row first (tasks 020, 049), so
// nothing deadlocks and each request ends as success or "club not found",
// never a 500.
func TestCheckInWritesRacingClubDeleteFinishWithoutDeadlock(t *testing.T) {
	srv, db := newMembershipServer(t)
	owner := signUp(t, srv, "มายด์")
	friend := signUp(t, srv, "บอส")

	for round := range 8 {
		name := fmt.Sprintf("แข่งลบ %d", round)
		var club struct {
			ID          string `json:"id"`
			InviteToken string `json:"inviteToken"`
		}
		if st, code := send(t, owner, http.MethodPost, srv.URL+"/api/clubs", "application/json",
			strings.NewReader(`{"name":"`+name+`","emoji":"🏃","goalType":"daily","goalTarget":1}`), &club); st != 201 {
			t.Fatalf("create club: %d %s", st, code)
		}
		t.Cleanup(func() { db.Exec("DELETE FROM clubs WHERE public_id = ?", club.ID) })
		base := srv.URL + "/api/clubs/" + club.ID
		if st, code := send(t, friend, http.MethodPost, srv.URL+"/api/invites/"+club.InviteToken+"/join", "", nil, nil); st != 200 {
			t.Fatalf("join: %d %s", st, code)
		}
		var ci struct {
			ID string `json:"id"`
		}
		if st, code := send(t, owner, http.MethodPost, base+"/check-ins", "application/json", strings.NewReader(`{}`), &ci); st != 201 {
			t.Fatalf("check-in: %d %s", st, code)
		}

		type result struct {
			what string
			st   int
			code string
		}
		results := make(chan result, 4)
		var wg sync.WaitGroup
		run := func(what string, f func() (int, string)) {
			wg.Go(func() {
				st, code := f()
				results <- result{what, st, code}
			})
		}
		run("cancel", func() (int, string) {
			return send(t, owner, http.MethodDelete, base+"/check-ins/"+ci.ID, "", nil, nil)
		})
		run("check-in", func() (int, string) {
			return send(t, friend, http.MethodPost, base+"/check-ins", "application/json", strings.NewReader(`{}`), nil)
		})
		run("leave", func() (int, string) { // logs member.left under the same club lock (task 049)
			return send(t, friend, http.MethodPost, base+"/leave", "", nil, nil)
		})
		run("delete", func() (int, string) {
			return send(t, owner, http.MethodDelete, base, "application/json", strings.NewReader(`{"name":"`+name+`"}`), nil)
		})
		done := make(chan struct{})
		go func() { wg.Wait(); close(done) }()
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			t.Fatalf("round %d: requests still running after 5 seconds", round)
		}
		close(results)
		for r := range results {
			ok := map[string][]int{"cancel": {200, 404}, "check-in": {201, 404}, "leave": {200, 404}, "delete": {200}}[r.what]
			if r.st != ok[0] && (len(ok) < 2 || r.st != ok[1]) {
				t.Fatalf("round %d %s: %d %s", round, r.what, r.st, r.code)
			}
		}
	}
}

// A member leaving while their own check-in, edit or cancel is in flight
// (BR-M6): every write checks membership again under the club's lock, so each
// request is either done before the leave or answered "club not found", and
// the log never holds a checkin.* event or a check-in feed item of that member
// after their member.left (task 052).
func TestCheckInWritesRacingLeaveNeverLandAfterMemberLeft(t *testing.T) {
	srv, db := newMembershipServer(t)

	type racer struct {
		name      string
		client    *http.Client
		email     string
		checkInID string // the check-in to edit or cancel, "" = the member checks in during the race
	}
	for round := range 25 {
		owner := signUp(t, srv, "มายด์") // a club limit is per owner
		var club struct {
			ID          string `json:"id"`
			InviteToken string `json:"inviteToken"`
		}
		if st, code := send(t, owner, http.MethodPost, srv.URL+"/api/clubs", "application/json",
			strings.NewReader(fmt.Sprintf(`{"name":"แข่งออก %d","emoji":"🏃","goalType":"daily","goalTarget":1}`, round)), &club); st != 201 {
			t.Fatalf("create club: %d %s", st, code)
		}
		t.Cleanup(func() { db.Exec("DELETE FROM clubs WHERE public_id = ?", club.ID) })
		base := srv.URL + "/api/clubs/" + club.ID

		racers := []*racer{{name: "check-in"}, {name: "edit"}, {name: "cancel"}}
		for _, r := range racers {
			r.client, r.email = signUpAs(t, srv, "บอส")
			if st, code := send(t, r.client, http.MethodPost, srv.URL+"/api/invites/"+club.InviteToken+"/join", "", nil, nil); st != 200 {
				t.Fatalf("join: %d %s", st, code)
			}
			if r.name == "check-in" {
				continue
			}
			var ci struct {
				ID string `json:"id"`
			}
			if st, code := send(t, r.client, http.MethodPost, base+"/check-ins", "application/json", strings.NewReader(`{}`), &ci); st != 201 {
				t.Fatalf("check-in: %d %s", st, code)
			}
			r.checkInID = ci.ID
		}

		start := make(chan struct{})
		var wg sync.WaitGroup
		type result struct {
			what string
			st   int
			code string
		}
		results := make(chan result, 2*len(racers))
		run := func(what string, f func() (int, string)) {
			wg.Go(func() {
				<-start
				st, code := f()
				results <- result{what, st, code}
			})
		}
		for _, r := range racers {
			run("leave "+r.name, func() (int, string) {
				return send(t, r.client, http.MethodPost, base+"/leave", "", nil, nil)
			})
			switch r.name {
			case "check-in":
				run(r.name, func() (int, string) {
					return send(t, r.client, http.MethodPost, base+"/check-ins", "application/json", strings.NewReader(`{"message":"ไป"}`), nil)
				})
			case "edit":
				run(r.name, func() (int, string) {
					return send(t, r.client, http.MethodPatch, base+"/check-ins/"+r.checkInID, "application/json", strings.NewReader(`{"message":"แก้"}`), nil)
				})
			case "cancel":
				run(r.name, func() (int, string) {
					return send(t, r.client, http.MethodDelete, base+"/check-ins/"+r.checkInID, "", nil, nil)
				})
			}
		}
		close(start)
		done := make(chan struct{})
		go func() { wg.Wait(); close(done) }()
		select {
		case <-done:
		case <-time.After(10 * time.Second):
			t.Fatalf("round %d: requests still running after 10 seconds", round)
		}
		close(results)
		for r := range results {
			switch {
			case strings.HasPrefix(r.what, "leave"):
				if r.st != 200 {
					t.Fatalf("round %d %s: %d %s, want 200", round, r.what, r.st, r.code)
				}
			case r.st == 404:
				if r.code != "CLUB_NOT_FOUND" {
					t.Fatalf("round %d %s: 404 %s, want CLUB_NOT_FOUND", round, r.what, r.code)
				}
			case r.st != map[string]int{"check-in": 201, "edit": 200, "cancel": 200}[r.what]:
				t.Fatalf("round %d %s: %d %s", round, r.what, r.st, r.code)
			}
		}
		for _, r := range racers {
			assertNothingAfterLeaving(t, db, club.ID, r.email, round, r.name)
		}
	}
}

// assertNothingAfterLeaving: the member's stream events and feed items of
// the club hold no check-in change after their member.left / member_left.
func assertNothingAfterLeaving(t *testing.T, db *gorm.DB, clubPublicID, email string, round int, who string) {
	t.Helper()
	var events []string
	if err := db.Raw(`SELECT e.type FROM club_stream_events e
		JOIN clubs c ON c.id = e.club_id
		JOIN users u ON u.public_id = e.payload->>'memberId'
		WHERE c.public_id = ? AND u.email = ? ORDER BY e.seq`, clubPublicID, email).Scan(&events).Error; err != nil {
		t.Fatal(err)
	}
	var items []string
	if err := db.Raw(`SELECT a.type FROM activities a
		JOIN clubs c ON c.id = a.club_id
		JOIN users u ON u.id = a.actor_id
		WHERE c.public_id = ? AND u.email = ? ORDER BY a.id`, clubPublicID, email).Scan(&items).Error; err != nil {
		t.Fatal(err)
	}
	after := func(list []string, left, change string) {
		seenLeft := false
		for _, typ := range list {
			if typ == left {
				seenLeft = true
			} else if seenLeft && strings.HasPrefix(typ, change) {
				t.Fatalf("round %d %s: %s after %s: events %v, feed %v", round, who, typ, left, events, items)
			}
		}
		if !seenLeft {
			t.Fatalf("round %d %s: no %s: events %v, feed %v", round, who, left, events, items)
		}
	}
	after(events, "member.left", "checkin.")
	after(items, "member_left", "checkin")
}
