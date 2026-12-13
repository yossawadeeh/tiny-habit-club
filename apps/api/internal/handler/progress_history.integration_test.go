//go:build integration

package handler_test

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"tiny-habit-club/api/shared/utils"
)

type historyBody struct {
	Member     struct{ ID, DisplayName string } `json:"member"`
	Today      string                           `json:"today"`
	Month      string                           `json:"month"`
	FirstMonth string                           `json:"firstMonth"`
	LastMonth  string                           `json:"lastMonth"`
	Days       []struct {
		Date    string `json:"date"`
		State   string `json:"state"`
		CheckIn *struct {
			ID          string `json:"id"`
			IsBackdated bool   `json:"isBackdated"`
		} `json:"checkIn"`
	} `json:"days"`
	Periods []struct {
		Start, Status string
		Count, Target int
	} `json:"periods"`
	Streak struct {
		Current, Longest int
		GoalType         string
	} `json:"streak"`
}

func (h historyBody) state(day string) string {
	for _, d := range h.Days {
		if d.Date == day {
			return d.State
		}
	}
	return "(not in month)"
}

// Against real SQL: a friend's month with every day state, two joins (E13),
// the authorization rules and a query count that does not grow with the
// number of joins or check-ins.
func TestMemberHistoryEndToEnd(t *testing.T) {
	srv, db := newMembershipServer(t)
	owner := signUp(t, srv, "มายด์")
	friend := signUp(t, srv, "บอส")
	var club struct {
		ID          string `json:"id"`
		InviteToken string `json:"inviteToken"`
	}
	if st, code := send(t, owner, http.MethodPost, srv.URL+"/api/clubs", "application/json",
		strings.NewReader(`{"name":"ประวัติ","emoji":"🏃","goalType":"daily","goalTarget":1}`), &club); st != 201 {
		t.Fatalf("create club: %d %s", st, code)
	}
	t.Cleanup(func() { db.Exec("DELETE FROM clubs WHERE public_id = ?", club.ID) })
	join := func() {
		if st, code := send(t, friend, http.MethodPost, srv.URL+"/api/invites/"+club.InviteToken+"/join", "", nil, nil); st != 200 && st != 201 {
			t.Fatalf("join: %d %s", st, code)
		}
	}
	join()

	var p struct {
		Today   string `json:"today"`
		Members []struct {
			Member struct{ ID, DisplayName string } `json:"member"`
		} `json:"members"`
	}
	send(t, owner, http.MethodGet, srv.URL+"/api/clubs/"+club.ID+"/progress", "", nil, &p)
	var friendID string
	for _, m := range p.Members {
		if m.Member.DisplayName == "บอส" {
			friendID = m.Member.ID
		}
	}
	today, err := time.Parse("2006-01-02", p.Today)
	if err != nil || friendID == "" {
		t.Fatalf("today %q friend %q: %v", p.Today, friendID, err)
	}
	day := func(n int) string { return today.AddDate(0, 0, -n).Format("2006-01-02") }

	// The club started 3 days ago; the friend checked in 3 and 1 days ago
	// (the latter backdated) and today.
	for _, q := range []string{
		"UPDATE clubs SET start_date = ?::date - 3 WHERE public_id = ?",
		`UPDATE club_goals SET effective_from = ?::date - 3 WHERE club_id = (SELECT id FROM clubs WHERE public_id = ?)`,
		`UPDATE club_members SET joined_at = (?::date - 3)::timestamp AT TIME ZONE 'Asia/Bangkok'
			WHERE club_id = (SELECT id FROM clubs WHERE public_id = ?)`,
	} {
		if err := db.Exec(q, p.Today, club.ID).Error; err != nil {
			t.Fatal(err)
		}
	}
	insert := func(n int, backdated bool) {
		if err := db.Exec(`INSERT INTO check_ins (public_id, club_id, user_id, check_date, is_backdated, created_at)
			SELECT ?, c.id, m.user_id, ?::date - ?::int, ?, now() FROM clubs c
			JOIN club_members m ON m.club_id = c.id AND m.role = 'member' AND m.left_at IS NULL
			WHERE c.public_id = ?`, utils.NewPublicID(), p.Today, n, backdated, club.ID).Error; err != nil {
			t.Fatal(err)
		}
	}
	insert(3, false)
	insert(1, true)
	insert(0, false)

	url := srv.URL + "/api/clubs/" + club.ID + "/members/" + friendID + "/history"
	get := func(c *http.Client, query string) (historyBody, int, string) {
		var h historyBody
		st, code := send(t, c, http.MethodGet, url+query, "", nil, &h)
		return h, st, code
	}
	h, st, code := get(owner, "")
	if st != 200 {
		t.Fatalf("history: %d %s", st, code)
	}
	if h.Member.DisplayName != "บอส" || h.Today != p.Today || h.Month != p.Today[:7] || h.LastMonth != p.Today[:7] {
		t.Fatalf("history head: %+v", h)
	}
	if h.FirstMonth != day(3)[:7] {
		t.Errorf("firstMonth = %s, want %s", h.FirstMonth, day(3)[:7])
	}
	// Every state that fits in this month (the club's start may be in the previous one).
	want := map[string]string{day(4): "not_member", day(3): "checked_in", day(2): "missed", day(1): "backdated", day(0): "today", day(-1): "future"}
	for d, s := range want {
		if d[:7] != h.Month {
			continue
		}
		if got := h.state(d); got != s {
			t.Errorf("%s = %s, want %s", d, got, s)
		}
	}
	for _, d := range h.Days {
		if d.Date == day(1) && (d.CheckIn == nil || !d.CheckIn.IsBackdated) {
			t.Errorf("yesterday's check-in = %+v, want the backdated one", d.CheckIn)
		}
	}
	if h.Streak.Current != 2 || h.Streak.Longest != 2 || h.Streak.GoalType != "daily" {
		t.Errorf("streak = %+v, want 2 / 2 days (yesterday + today)", h.Streak)
	}
	if _, st, code := get(owner, "?month="+today.AddDate(0, 1, 0).Format("2006-01")); st != 400 || code != "HISTORY_MONTH_INVALID" {
		t.Errorf("next month: %d %s", st, code)
	}
	if _, st, code := get(owner, "?month="+day(40)[:7]); st != 400 || code != "HISTORY_MONTH_INVALID" {
		t.Errorf("before the club: %d %s", st, code)
	}

	queries := countQueries(t, db)
	measure := func() int64 {
		before := queries.Load()
		if _, st, code := get(owner, ""); st != 200 {
			t.Fatalf("history: %d %s", st, code)
		}
		return queries.Load() - before
	}
	oneJoin := measure()

	// Leave, then come back: the old join stays as history (E13).
	if st, code := send(t, friend, http.MethodPost, srv.URL+"/api/clubs/"+club.ID+"/leave", "", nil, nil); st != 200 {
		t.Fatalf("leave: %d %s", st, code)
	}
	if _, st, code := get(owner, ""); st != 404 || code != "MEMBER_NOT_FOUND" {
		t.Errorf("a member who left: %d %s, want 404 MEMBER_NOT_FOUND", st, code)
	}
	if _, st, code := get(friend, ""); st != 404 || code != "CLUB_NOT_FOUND" {
		t.Errorf("the one who left asking: %d %s, want 404 CLUB_NOT_FOUND", st, code)
	}
	join()
	// Leave two days ago instead of today, so the joins are days apart.
	if err := db.Exec(`UPDATE club_members SET left_at = (?::date - 2)::timestamp AT TIME ZONE 'Asia/Bangkok' + interval '12 hours'
		WHERE left_at IS NOT NULL AND club_id = (SELECT id FROM clubs WHERE public_id = ?)`, p.Today, club.ID).Error; err != nil {
		t.Fatal(err)
	}
	twoJoins := measure()
	if oneJoin != twoJoins {
		t.Fatalf("queries grew: 1 join = %d, 2 joins = %d", oneJoin, twoJoins)
	}
	h, _, _ = get(owner, "")
	want = map[string]string{day(3): "checked_in", day(2): "missed", day(1): "backdated", day(0): "today"}
	for d, s := range want {
		if d[:7] == h.Month && h.state(d) != s {
			t.Errorf("after rejoining %s = %s, want %s (history stays)", d, h.state(d), s)
		}
	}
	// Today's check-in was made before leaving and still counts from the new join (BR-S4).
	if h.Streak.Current != 1 || h.Streak.Longest != 1 {
		t.Errorf("streak after rejoining = %+v, want 1 / 1 (restarts, E13)", h.Streak)
	}
	t.Logf("member history: %d queries", twoJoins)
}
