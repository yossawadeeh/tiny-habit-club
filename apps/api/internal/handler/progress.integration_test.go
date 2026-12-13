//go:build integration

package handler_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"

	"gorm.io/gorm"

	"tiny-habit-club/api/shared/utils"
)

// countQueries counts the SELECTs gorm runs (Find/First/Count and Raw/Row).
func countQueries(t *testing.T, db *gorm.DB) *atomic.Int64 {
	t.Helper()
	var n atomic.Int64
	inc := func(*gorm.DB) { n.Add(1) }
	name := "test:count-" + utils.NewPublicID()
	if err := db.Callback().Query().After("gorm:query").Register(name, inc); err != nil {
		t.Fatal(err)
	}
	if err := db.Callback().Row().After("gorm:row").Register(name, inc); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = db.Callback().Query().Remove(name)
		_ = db.Callback().Row().Remove(name)
	})
	return &n
}

type progressBody struct {
	Today        string `json:"today"`
	MemberCount  int    `json:"memberCount"`
	ReachedCount int    `json:"reachedCount"`
	CheckedIn    []struct {
		Member  struct{ DisplayName string } `json:"member"`
		CheckIn struct{ ID string }          `json:"checkIn"`
	} `json:"checkedIn"`
	NotCheckedIn []struct{ DisplayName string } `json:"notCheckedIn"`
	Members      []struct {
		Member   struct{ DisplayName string } `json:"member"`
		Progress struct {
			Count, Target int
			Badge         string
		} `json:"progress"`
	} `json:"members"`
}

// addMembers puts n users straight into the club; every other one checked in today.
func addMembers(t *testing.T, db *gorm.DB, clubID, today string, n int) {
	t.Helper()
	for i := 0; i < n; i++ {
		var userID uint
		if err := db.Raw(`INSERT INTO users (public_id, email, password_hash, display_name)
			VALUES (?, ?, 'x', ?) RETURNING id`, utils.NewPublicID(),
			"it-progress-"+utils.NewPublicID()+"@x.com", fmt.Sprintf("สมาชิก %02d", i)).Scan(&userID).Error; err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { db.Exec("DELETE FROM users WHERE id = ?", userID) })
		db.Exec(`INSERT INTO club_members (club_id, user_id, role, joined_at)
			VALUES ((SELECT id FROM clubs WHERE public_id = ?), ?, 'member', now())`, clubID, userID)
		if i%2 == 0 {
			db.Exec(`INSERT INTO check_ins (public_id, club_id, user_id, check_date, created_at)
				VALUES (?, (SELECT id FROM clubs WHERE public_id = ?), ?, ?::date, now())`,
				utils.NewPublicID(), clubID, userID, today)
		}
	}
}

func createClub(t *testing.T, srv string, c *http.Client, db *gorm.DB, name string) string {
	t.Helper()
	var club struct{ ID string }
	if st, code := send(t, c, http.MethodPost, srv+"/api/clubs", "application/json",
		strings.NewReader(`{"name":"`+name+`","emoji":"🏃","goalType":"daily","goalTarget":1}`), &club); st != 201 {
		t.Fatalf("create club: %d %s", st, code)
	}
	t.Cleanup(func() { db.Exec("DELETE FROM clubs WHERE public_id = ?", club.ID) })
	return club.ID
}

// The club page's progress costs the same number of queries for 2 members as
// for 30 (issue 015 AC: no query per member).
func TestClubProgressQueriesDoNotGrowWithMembers(t *testing.T) {
	srv, db := newCheckInPhotoServer(t)
	owner := signUp(t, srv, "มายด์")
	small := createClub(t, srv.URL, owner, db, "เล็ก")
	big := createClub(t, srv.URL, owner, db, "ใหญ่")

	var p progressBody
	if st, code := send(t, owner, http.MethodGet, srv.URL+"/api/clubs/"+small+"/progress", "", nil, &p); st != 200 {
		t.Fatalf("progress: %d %s", st, code)
	}
	addMembers(t, db, small, p.Today, 1)
	addMembers(t, db, big, p.Today, 29)

	queries := countQueries(t, db)
	measure := func(club string) (int64, progressBody) {
		var out progressBody
		before := queries.Load()
		if st, code := send(t, owner, http.MethodGet, srv.URL+"/api/clubs/"+club+"/progress", "", nil, &out); st != 200 {
			t.Fatalf("progress: %d %s", st, code)
		}
		return queries.Load() - before, out
	}
	smallN, _ := measure(small)
	bigN, got := measure(big)
	if smallN != bigN {
		t.Fatalf("queries grew with members: 2 members = %d, 30 members = %d", smallN, bigN)
	}
	if got.MemberCount != 30 || len(got.Members) != 30 || len(got.CheckedIn) != 15 || len(got.NotCheckedIn) != 15 {
		t.Fatalf("30-member club: members %d rows %d checked in %d not %d",
			got.MemberCount, len(got.Members), len(got.CheckedIn), len(got.NotCheckedIn))
	}
	if got.ReachedCount != 15 || got.CheckedIn[0].CheckIn.ID == "" {
		t.Fatalf("reached %d, first check-in %+v", got.ReachedCount, got.CheckedIn[0])
	}
	t.Logf("progress: %d queries for 2 members, %d for 30", smallN, bigN)
}

// Home carries my progress and today's count per club; computing them costs
// no query per club.
func TestHomeProgressQueriesDoNotGrowWithClubs(t *testing.T) {
	srv, db := newCheckInPhotoServer(t)
	one := signUp(t, srv, "หนึ่ง")
	three := signUp(t, srv, "สาม")
	first := createClub(t, srv.URL, one, db, "ชมรม 1")
	for i := 1; i <= 3; i++ {
		createClub(t, srv.URL, three, db, fmt.Sprintf("ชมรม %d", i))
	}
	var p progressBody
	send(t, one, http.MethodGet, srv.URL+"/api/clubs/"+first+"/progress", "", nil, &p)
	addMembers(t, db, first, p.Today, 4)

	type homeClub struct {
		ID             string `json:"id"`
		CheckedInCount *int   `json:"checkedInCount"`
		MyProgress     *struct {
			Badge  string `json:"badge"`
			Streak struct {
				Current  int    `json:"current"`
				GoalType string `json:"goalType"`
			} `json:"streak"`
		} `json:"myProgress"`
	}
	queries := countQueries(t, db)
	home := func(c *http.Client) (int64, []homeClub) {
		before := queries.Load()
		res, err := c.Get(srv.URL + "/api/clubs")
		if err != nil || res.StatusCode != 200 {
			t.Fatalf("home: %v %v", res.StatusCode, err)
		}
		defer res.Body.Close()
		var env struct {
			Data struct{ Items []homeClub } `json:"data"`
		}
		if err := json.NewDecoder(res.Body).Decode(&env); err != nil {
			t.Fatal(err)
		}
		return queries.Load() - before, env.Data.Items
	}
	oneN, oneClubs := home(one)
	threeN, threeClubs := home(three)
	// ListForUser still summarizes each club with its own queries (issue 008's
	// choice, batching tracked in issue 029); the progress part adds none.
	const summaryQueriesPerClub = 4
	if threeN-oneN != 2*summaryQueriesPerClub {
		t.Fatalf("queries per extra club: 1 club = %d, 3 clubs = %d", oneN, threeN)
	}
	if len(oneClubs) != 1 || len(threeClubs) != 3 {
		t.Fatalf("clubs: %d, %d", len(oneClubs), len(threeClubs))
	}
	c := oneClubs[0]
	if c.CheckedInCount == nil || *c.CheckedInCount != 2 || c.MyProgress == nil ||
		c.MyProgress.Badge != "at_risk" || c.MyProgress.Streak.GoalType != "daily" {
		t.Fatalf("home card: %+v %+v", c, c.MyProgress)
	}
	t.Logf("home: %d queries for 1 club, %d for 3", oneN, threeN)
}

// Against real SQL (two club_members rows): a member who left is in no count
// or row, and after rejoining starts again from the new join (US-5.1 AC5,
// US-5.4, BR-S4) while the check-in already made today still counts.
func TestProgressExcludesLeftMembersAndRestartsOnRejoin(t *testing.T) {
	srv, db := newMembershipServer(t)
	owner := signUp(t, srv, "มายด์")
	friend := signUp(t, srv, "บอส")
	var club struct {
		ID          string `json:"id"`
		InviteToken string `json:"inviteToken"`
	}
	if st, code := send(t, owner, http.MethodPost, srv.URL+"/api/clubs", "application/json",
		strings.NewReader(`{"name":"ออกแล้วกลับ","emoji":"🏃","goalType":"daily","goalTarget":1}`), &club); st != 201 {
		t.Fatalf("create club: %d %s", st, code)
	}
	t.Cleanup(func() { db.Exec("DELETE FROM clubs WHERE public_id = ?", club.ID) })
	join := func() {
		if st, code := send(t, friend, http.MethodPost, srv.URL+"/api/invites/"+club.InviteToken+"/join", "", nil, nil); st != 200 && st != 201 {
			t.Fatalf("join: %d %s", st, code)
		}
	}
	join()

	type row struct {
		Member   struct{ DisplayName string } `json:"member"`
		Progress struct {
			Count  int                   `json:"count"`
			Streak struct{ Current int } `json:"streak"`
		} `json:"progress"`
	}
	type progress struct {
		Today        string                                          `json:"today"`
		MemberCount  int                                             `json:"memberCount"`
		CheckedIn    []struct{ Member struct{ DisplayName string } } `json:"checkedIn"`
		NotCheckedIn []struct{ DisplayName string }                  `json:"notCheckedIn"`
		Members      []row                                           `json:"members"`
	}
	get := func() progress {
		var p progress
		if st, code := send(t, owner, http.MethodGet, srv.URL+"/api/clubs/"+club.ID+"/progress", "", nil, &p); st != 200 {
			t.Fatalf("progress: %d %s", st, code)
		}
		return p
	}
	homeCount := func() int {
		var clubs []struct {
			CheckedInCount int `json:"checkedInCount"`
		}
		sendList(t, owner, srv.URL+"/api/clubs", &clubs)
		return clubs[0].CheckedInCount
	}
	friendRow := func(p progress) *row {
		for i := range p.Members {
			if p.Members[i].Member.DisplayName == "บอส" {
				return &p.Members[i]
			}
		}
		return nil
	}

	// Five days in the club, checked in on every one of them, today included.
	today := get().Today
	for _, q := range []string{
		"UPDATE clubs SET start_date = ?::date - 4 WHERE public_id = ?",
		`UPDATE club_goals SET effective_from = ?::date - 4
			WHERE club_id = (SELECT id FROM clubs WHERE public_id = ?)`,
		`UPDATE club_members SET joined_at = (?::date - 4)::timestamp AT TIME ZONE 'Asia/Bangkok'
			WHERE club_id = (SELECT id FROM clubs WHERE public_id = ?)`,
	} {
		if err := db.Exec(q, today, club.ID).Error; err != nil {
			t.Fatal(err)
		}
	}
	for d := 0; d <= 4; d++ {
		if err := db.Exec(`INSERT INTO check_ins (public_id, club_id, user_id, check_date, created_at)
			SELECT ?, c.id, m.user_id, ?::date - ?::int, now() FROM clubs c
			JOIN club_members m ON m.club_id = c.id AND m.role = 'member'
			WHERE c.public_id = ?`, utils.NewPublicID(), today, d, club.ID).Error; err != nil {
			t.Fatal(err)
		}
	}
	if r := friendRow(get()); r == nil || r.Progress.Streak.Current != 5 {
		t.Fatalf("before leaving: %+v", r)
	}
	if n := homeCount(); n != 1 {
		t.Fatalf("home checkedInCount before leaving = %d", n)
	}

	if st, code := send(t, friend, http.MethodPost, srv.URL+"/api/clubs/"+club.ID+"/leave", "", nil, nil); st != 200 {
		t.Fatalf("leave: %d %s", st, code)
	}
	p := get()
	if p.MemberCount != 1 || len(p.Members) != 1 || len(p.CheckedIn) != 0 || len(p.NotCheckedIn) != 1 || friendRow(p) != nil {
		t.Fatalf("after leaving: %+v", p)
	}
	if n := homeCount(); n != 0 {
		t.Fatalf("home checkedInCount after leaving = %d", n)
	}

	join()
	p = get()
	r := friendRow(p)
	if p.MemberCount != 2 || r == nil || r.Progress.Count != 1 || r.Progress.Streak.Current != 1 || len(p.CheckedIn) != 1 {
		t.Fatalf("after rejoining: %+v", p)
	}
	if n := homeCount(); n != 1 {
		t.Fatalf("home checkedInCount after rejoining = %d", n)
	}
}
