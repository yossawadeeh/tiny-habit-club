//go:build integration

package handler_test

import (
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"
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
