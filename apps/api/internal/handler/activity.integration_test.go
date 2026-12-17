//go:build integration

package handler_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"tiny-habit-club/api/models"
	"tiny-habit-club/api/shared/utils"
)

type activityBody struct {
	ID        string `json:"id"`
	Type      string `json:"type"`
	CreatedAt string `json:"createdAt"`
	Actor     struct {
		ID          string  `json:"id"`
		DisplayName string  `json:"displayName"`
		AvatarURL   *string `json:"avatarUrl"`
		IsMe        bool    `json:"isMe"`
		HasLeft     bool    `json:"hasLeft"`
	} `json:"actor"`
	CheckIn *struct {
		ID          string  `json:"id"`
		Message     *string `json:"message"`
		IsBackdated bool    `json:"isBackdated"`
		EditedAt    *string `json:"editedAt"`
	} `json:"checkIn"`
	ChangedFields []string `json:"changedFields"`
	Reactions     []struct {
		Emoji   string `json:"emoji"`
		Count   int    `json:"count"`
		Members []struct {
			ID          string `json:"id"`
			DisplayName string `json:"displayName"`
			IsMe        bool   `json:"isMe"`
		} `json:"members"`
	} `json:"reactions"`
	MyReaction *string `json:"myReaction"`
	Reaction   *struct {
		Emoji     string `json:"emoji"`
		CheckInID string `json:"checkInId"`
		Owner     struct {
			ID          string `json:"id"`
			DisplayName string `json:"displayName"`
			IsMe        bool   `json:"isMe"`
		} `json:"owner"`
	} `json:"reaction"`
	Goal *struct {
		Type          string  `json:"type"`
		Target        int     `json:"target"`
		EffectiveFrom *string `json:"effectiveFrom"`
	} `json:"goal"`
}

type activityPageBody struct {
	Items      []activityBody `json:"items"`
	NextBefore *string        `json:"nextBefore"`
}

func activities(t *testing.T, c *http.Client, url string) (activityPageBody, int, string) {
	t.Helper()
	var page activityPageBody
	st, code := send(t, c, http.MethodGet, url, "", nil, &page)
	return page, st, code
}

func mustActivities(t *testing.T, c *http.Client, url string) activityPageBody {
	t.Helper()
	page, st, code := activities(t, c, url)
	if st != 200 {
		t.Fatalf("GET %s: %d %s", url, st, code)
	}
	return page
}

// seedCheckIns writes n past check-ins of the club's owner with their feed
// items straight to the database, oldest first (one per day, n days back).
func seedCheckIns(t *testing.T, s *streamServer, base string, n int) {
	t.Helper()
	var club models.Club
	if err := s.db.Where("public_id = ?", base[strings.LastIndex(base, "/")+1:]).Take(&club).Error; err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	for i := n; i >= 1; i-- {
		at := now.AddDate(0, 0, -i)
		ci := &models.CheckIn{PublicID: utils.NewPublicID(), ClubID: club.ID, UserID: club.OwnerID, CheckDate: at, CreatedAt: at}
		if err := s.db.Create(ci).Error; err != nil {
			t.Fatal(err)
		}
		a := &models.Activity{ClubID: club.ID, ActorID: club.OwnerID, Type: models.ActivityCheckIn, CheckInID: &ci.ID, CreatedAt: at}
		if err := s.db.Create(a).Error; err != nil {
			t.Fatal(err)
		}
	}
}

// Page 2 by cursor neither repeats nor skips an item, even when a new one
// arrives between loading page 1 and page 2 (US-9.1 AC2).
func TestActivityFeedPagesWithoutRepeatsOrGapsUS91AC2(t *testing.T) {
	s := newStreamServer(t, 25*time.Second)
	owner, _ := signUpAs(t, s.srv, "มายด์")
	friend, _ := signUpAs(t, s.srv, "บอส")
	base, _ := newStreamClub(t, s, owner, friend)
	seedCheckIns(t, s, base, 35)

	first := mustActivities(t, owner, base+"/activities")
	if len(first.Items) != 30 || first.NextBefore == nil {
		t.Fatalf("first page: %d items, nextBefore %v; want 30 and a cursor", len(first.Items), first.NextBefore)
	}
	newCI := checkIn(t, friend, base, "มาแล้ว") // arrives while the owner is scrolling
	second := mustActivities(t, owner, base+"/activities?before="+*first.NextBefore)
	// The last 5 seeded check-ins and, oldest of all, the friend's join item.
	if len(second.Items) != 6 || second.NextBefore != nil || second.Items[5].Type != "member_joined" {
		t.Fatalf("second page: %d items, nextBefore %v; want the last 5 and the join, no cursor", len(second.Items), second.NextBefore)
	}
	seen := map[string]bool{}
	var prev int64 = 1 << 62
	for _, it := range append(first.Items, second.Items...) {
		id := mustInt(t, it.ID)
		if seen[it.ID] || id >= prev {
			t.Fatalf("item %s repeated or out of order (previous %d)", it.ID, prev)
		}
		seen[it.ID], prev = true, id
		if it.Type == "member_joined" {
			continue
		}
		if it.CheckIn == nil || it.CheckIn.ID == newCI || !it.Actor.IsMe || it.Type != "checkin" {
			t.Fatalf("item %+v, want only the owner's 35 seeded check-ins", it)
		}
	}
	// Refreshing shows the new item on top.
	again := mustActivities(t, owner, base+"/activities")
	top := again.Items[0]
	if top.CheckIn == nil || top.CheckIn.ID != newCI || top.Actor.DisplayName != "บอส" || top.Actor.IsMe ||
		top.CheckIn.Message == nil || *top.CheckIn.Message != "มาแล้ว" {
		t.Fatalf("top item = %+v, want the friend's new check-in", top)
	}

	for _, bad := range []string{"abc", "0", "-3"} {
		if _, st, code := activities(t, owner, base+"/activities?before="+bad); st != 400 || code != "ACTIVITY_CURSOR_INVALID" {
			t.Fatalf("before=%s: %d %s, want 400 ACTIVITY_CURSOR_INVALID", bad, st, code)
		}
	}
}

func mustInt(t *testing.T, s string) int64 {
	t.Helper()
	var n int64
	if err := json.Unmarshal([]byte(s), &n); err != nil {
		t.Fatalf("id %q is not a number", s)
	}
	return n
}

// Someone outside the club gets the same 404 as a missing club; without a
// session 401 (US-9.1 AC7, E12).
func TestActivityFeedOnlyForMembersE12(t *testing.T) {
	s := newStreamServer(t, 25*time.Second)
	owner, _ := signUpAs(t, s.srv, "มายด์")
	outsider, _ := signUpAs(t, s.srv, "คนนอก")
	base, _ := newStreamClub(t, s, owner, nil)
	checkIn(t, owner, base, "")
	id := mustActivities(t, owner, base+"/activities").Items[0].ID

	for _, url := range []string{base + "/activities", base + "/activities/" + id,
		s.srv.URL + "/api/clubs/" + utils.NewPublicID() + "/activities"} {
		if st, code := send(t, outsider, http.MethodGet, url, "", nil, nil); st != 404 || code != "CLUB_NOT_FOUND" {
			t.Fatalf("outsider GET %s: %d %s, want 404 CLUB_NOT_FOUND", url, st, code)
		}
	}
	if st, _ := send(t, &http.Client{}, http.MethodGet, base+"/activities", "", nil, nil); st != 401 {
		t.Fatalf("no session: %d, want 401", st)
	}
	if st, code := send(t, owner, http.MethodGet, base+"/activities/999999999", "", nil, nil); st != 404 || code != "ACTIVITY_NOT_FOUND" {
		t.Fatalf("missing item: %d %s, want 404 ACTIVITY_NOT_FOUND", st, code)
	}

	// An item of another club, asked through a club the user is a member of,
	// does not exist there: the id alone never crosses clubs.
	otherBase, _ := newStreamClub(t, s, outsider, nil)
	checkIn(t, outsider, otherBase, "ของอีก Club")
	otherID := mustActivities(t, outsider, otherBase+"/activities").Items[0].ID
	if st, code := send(t, owner, http.MethodGet, base+"/activities/"+otherID, "", nil, nil); st != 404 || code != "ACTIVITY_NOT_FOUND" {
		t.Fatalf("other club's item via own club: %d %s, want 404 ACTIVITY_NOT_FOUND", st, code)
	}
	if st, code := send(t, outsider, http.MethodGet, otherBase+"/activities/"+id, "", nil, nil); st != 404 || code != "ACTIVITY_NOT_FOUND" {
		t.Fatalf("reverse: %d %s, want 404 ACTIVITY_NOT_FOUND", st, code)
	}
}

// A member who left keeps their items, shown with their current name and
// hasLeft (US-5.1 AC4); a new member and one who comes back see every item,
// from before they joined too (US-9.1 AC8, E13).
func TestActivityFeedForLeftNewAndReturningMembersUS51AC4E13(t *testing.T) {
	s := newStreamServer(t, 25*time.Second)
	owner, _ := signUpAs(t, s.srv, "มายด์")
	friend, _ := signUpAs(t, s.srv, "บอส")
	base, _ := newStreamClub(t, s, owner, friend)
	var club struct {
		InviteToken string `json:"inviteToken"`
	}
	if st, code := send(t, owner, http.MethodGet, base, "", nil, &club); st != 200 {
		t.Fatalf("club: %d %s", st, code)
	}
	friendCI := checkIn(t, friend, base, "")
	checkIn(t, owner, base, "")
	if st, code := send(t, friend, http.MethodPost, base+"/leave", "", nil, nil); st != 200 {
		t.Fatalf("leave: %d %s", st, code)
	}

	// Newest first: their leave, my check-in, their check-in, their join.
	feed := mustActivities(t, owner, base+"/activities")
	if len(feed.Items) != 4 || feed.Items[0].Type != "member_left" || feed.Items[3].Type != "member_joined" {
		t.Fatalf("items = %+v, want left, check-in, check-in, joined", feed.Items)
	}
	theirs := feed.Items[2]
	if theirs.CheckIn == nil || theirs.CheckIn.ID != friendCI || !theirs.Actor.HasLeft || theirs.Actor.DisplayName != "บอส" {
		t.Fatalf("their item = %+v, want hasLeft with their name", theirs)
	}
	if feed.Items[1].Actor.HasLeft {
		t.Fatal("my item is marked hasLeft")
	}
	if _, st, code := activities(t, friend, base+"/activities"); st != 404 || code != "CLUB_NOT_FOUND" {
		t.Fatalf("after leaving: %d %s, want 404", st, code)
	}

	newcomer, _ := signUpAs(t, s.srv, "จูน")
	for _, c := range []*http.Client{newcomer, friend} {
		if st, code := send(t, c, http.MethodPost, s.srv.URL+"/api/invites/"+club.InviteToken+"/join", "", nil, nil); st != 200 {
			t.Fatalf("join: %d %s", st, code)
		}
	}
	// Both see every item from before they joined, plus the two new joins;
	// the returning friend's items no longer say they left.
	for name, c := range map[string]*http.Client{"newcomer": newcomer, "returning": friend} {
		feed := mustActivities(t, c, base+"/activities")
		if len(feed.Items) != 6 {
			t.Fatalf("%s sees %d items, want 6", name, len(feed.Items))
		}
		for _, it := range feed.Items {
			if it.Actor.HasLeft {
				t.Fatalf("%s sees %+v, want the friend back", name, it)
			}
		}
	}
}

// Check-in, edit and cancel reach the stream with the item's activityId; the
// edit keeps the one item with the new message (US-6.1 AC1.4) and the cancel
// removes it (US-6.3 AC2).
func TestCheckInChangesReachTheFeedByActivityIDUS61AC14US63AC2(t *testing.T) {
	s := newStreamServer(t, 25*time.Second)
	owner, _ := signUpAs(t, s.srv, "มายด์")
	friend, _ := signUpAs(t, s.srv, "บอส")
	base, _ := newStreamClub(t, s, owner, friend)
	stream := openStream(t, owner, base+"/stream", "")
	stream.want(t, "0", "ready")
	activityIDOf := func(ev sseEvent) string {
		var data map[string]string
		if err := json.Unmarshal([]byte(ev.Data), &data); err != nil || data["activityId"] == "" {
			t.Fatalf("data %s has no activityId (%v)", ev.Data, err)
		}
		return data["activityId"]
	}

	ci := checkIn(t, friend, base, "วิ่งแล้ว")
	id := activityIDOf(stream.want(t, "1", "checkin.created"))
	var item activityBody
	if st, code := send(t, owner, http.MethodGet, base+"/activities/"+id, "", nil, &item); st != 200 {
		t.Fatalf("item: %d %s", st, code)
	}
	if item.CheckIn == nil || item.CheckIn.ID != ci || item.CheckIn.EditedAt != nil {
		t.Fatalf("item = %+v", item)
	}

	editCheckIn(t, friend, base, ci, "วิ่ง 5 กม.")
	if got := activityIDOf(stream.want(t, "2", "checkin.updated")); got != id {
		t.Fatalf("updated activityId = %s, want %s", got, id)
	}
	feed := mustActivities(t, owner, base+"/activities")
	if len(feed.Items) != 2 || feed.Items[0].ID != id || *feed.Items[0].CheckIn.Message != "วิ่ง 5 กม." ||
		feed.Items[0].CheckIn.EditedAt == nil {
		t.Fatalf("feed after edit = %+v, want the same check-in item (and the join), edited", feed.Items)
	}

	cancelCheckIn(t, friend, base, ci)
	if got := activityIDOf(stream.want(t, "3", "checkin.deleted")); got != id {
		t.Fatalf("deleted activityId = %s, want %s", got, id)
	}
	if feed := mustActivities(t, owner, base+"/activities"); len(feed.Items) != 1 || feed.Items[0].Type != "member_joined" {
		t.Fatalf("feed after cancel = %+v, want only the join", feed.Items)
	}
	if st, code := send(t, owner, http.MethodGet, base+"/activities/"+id, "", nil, nil); st != 404 || code != "ACTIVITY_NOT_FOUND" {
		t.Fatalf("cancelled item: %d %s, want 404 ACTIVITY_NOT_FOUND", st, code)
	}
}
