//go:build integration

package handler_test

import (
	"net/http"
	"strings"
	"testing"
	"time"
)

// Backdating against real Postgres (issue 014): the club's start is a DATE
// column and the join an instant, both read through FindForMember.
func TestCheckInBackdateEndToEnd(t *testing.T) {
	srv, db := newCheckInPhotoServer(t)
	owner := signUp(t, srv, "มายด์")
	friend := signUp(t, srv, "บอส")

	var club struct {
		ID          string `json:"id"`
		InviteToken string `json:"inviteToken"`
	}
	if st, code := send(t, owner, http.MethodPost, srv.URL+"/api/clubs", "application/json",
		strings.NewReader(`{"name":"วิ่งเช้า","emoji":"🏃","goalType":"daily","goalTarget":1}`), &club); st != 201 {
		t.Fatalf("create club: %d %s", st, code)
	}
	t.Cleanup(func() { db.Exec("DELETE FROM clubs WHERE public_id = ?", club.ID) })
	if st, code := send(t, friend, http.MethodPost, srv.URL+"/api/invites/"+club.InviteToken+"/join", "", nil, nil); st != 200 && st != 201 {
		t.Fatalf("join: %d %s", st, code)
	}
	base := srv.URL + "/api/clubs/" + club.ID + "/check-ins"

	type checkIn struct {
		ID          string `json:"id"`
		Date        string `json:"date"`
		IsBackdated bool   `json:"isBackdated"`
	}
	var today struct {
		Today     string `json:"today"`
		Yesterday struct {
			Date        string   `json:"date"`
			CanBackdate bool     `json:"canBackdate"`
			CheckIn     *checkIn `json:"checkIn"`
		} `json:"yesterday"`
	}

	// Created today: yesterday is before the club started.
	send(t, owner, http.MethodGet, base+"/today", "", nil, &today)
	if today.Yesterday.CanBackdate || today.Yesterday.CheckIn != nil {
		t.Fatalf("creation day: %+v", today.Yesterday)
	}
	yesterday := today.Yesterday.Date
	if st, code := send(t, owner, http.MethodPost, base, "application/json",
		strings.NewReader(`{"date":"`+yesterday+`"}`), nil); st != 400 || code != "CHECKIN_BACKDATE_TOO_EARLY" {
		t.Fatalf("backdate before start: %d %s", st, code)
	}

	// Move the club and the owner's join two days back; the friend joined today.
	twoDaysAgo := time.Now().Add(-48 * time.Hour)
	db.Exec("UPDATE clubs SET start_date = start_date - 2 WHERE public_id = ?", club.ID)
	db.Exec(`UPDATE club_members SET joined_at = ? WHERE role = 'owner'
		AND club_id = (SELECT id FROM clubs WHERE public_id = ?)`, twoDaysAgo, club.ID)

	send(t, owner, http.MethodGet, base+"/today", "", nil, &today)
	if !today.Yesterday.CanBackdate || today.Yesterday.CheckIn != nil {
		t.Fatalf("after moving the start back: %+v", today.Yesterday)
	}
	var ci checkIn
	if st, code := send(t, owner, http.MethodPost, base, "application/json",
		strings.NewReader(`{"date":"`+yesterday+`","message":"ลืมกด"}`), &ci); st != 201 || ci.Date != yesterday || !ci.IsBackdated {
		t.Fatalf("backdate: %d %s %+v", st, code, ci)
	}
	send(t, owner, http.MethodGet, base+"/today", "", nil, &today)
	if today.Yesterday.CheckIn == nil || today.Yesterday.CheckIn.ID != ci.ID {
		t.Fatalf("today after backdating: %+v", today.Yesterday)
	}

	// The friend was a member before (joined two days ago, left yesterday) and
	// rejoined today: the latest join counts (BR-S4, US-6.2 AC2).
	db.Exec(`INSERT INTO club_members (club_id, user_id, role, joined_at, left_at)
		SELECT club_id, user_id, 'member', ?, ? FROM club_members
		WHERE role = 'member' AND club_id = (SELECT id FROM clubs WHERE public_id = ?)`,
		twoDaysAgo, time.Now().Add(-24*time.Hour), club.ID)
	if st, code := send(t, friend, http.MethodPost, base, "application/json",
		strings.NewReader(`{"date":"`+yesterday+`"}`), nil); st != 400 || code != "CHECKIN_BACKDATE_TOO_EARLY" {
		t.Fatalf("friend backdating before the latest join: %d %s", st, code)
	}

	if st, code := send(t, owner, http.MethodDelete, base+"/"+ci.ID, "", nil, nil); st != 200 {
		t.Fatalf("cancel yesterday's check-in: %d %s", st, code)
	}
}
