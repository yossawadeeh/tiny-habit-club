//go:build integration

package handler_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"tiny-habit-club/api/models"
	"tiny-habit-club/api/shared/utils"
)

type reactionSummaryBody struct {
	Reactions []struct {
		Emoji   string `json:"emoji"`
		Count   int    `json:"count"`
		Members []struct {
			ID          string `json:"id"`
			DisplayName string `json:"displayName"`
			IsMe        bool   `json:"isMe"`
		} `json:"members"`
	} `json:"reactions"`
	MyReaction *string `json:"myReaction"`
}

func putReaction(t *testing.T, c *http.Client, base, checkInID, emoji string) (reactionSummaryBody, int, string) {
	t.Helper()
	var out reactionSummaryBody
	b, _ := json.Marshal(map[string]string{"emoji": emoji})
	st, code := send(t, c, http.MethodPut, base+"/check-ins/"+checkInID+"/reaction", "application/json", strings.NewReader(string(b)), &out)
	return out, st, code
}

func mustReact(t *testing.T, c *http.Client, base, checkInID, emoji string) reactionSummaryBody {
	t.Helper()
	out, st, code := putReaction(t, c, base, checkInID, emoji)
	if st != 200 {
		t.Fatalf("react %s: %d %s", emoji, st, code)
	}
	return out
}

func deleteReaction(t *testing.T, c *http.Client, base, checkInID string) (reactionSummaryBody, int, string) {
	t.Helper()
	var out reactionSummaryBody
	st, code := send(t, c, http.MethodDelete, base+"/check-ins/"+checkInID+"/reaction", "", nil, &out)
	return out, st, code
}

// dbCount counts the rows of a table of the test database.
func (s *streamServer) dbCount(t *testing.T, table, where string, args ...any) int64 {
	t.Helper()
	var n int64
	if err := s.db.Table(table).Where(where, args...).Count(&n).Error; err != nil {
		t.Fatal(err)
	}
	return n
}

// reactionsOf counts the reactions to a check-in by its public ID.
func (s *streamServer) reactionsOf(t *testing.T, checkInID string) int64 {
	t.Helper()
	return s.dbCount(t, "reactions", "check_in_id = (SELECT id FROM check_ins WHERE public_id = ?)", checkInID)
}

// reactionItems counts the feed items of type reaction in the club.
func (s *streamServer) reactionItems(t *testing.T, base string) int64 {
	t.Helper()
	return s.dbCount(t, "activities", "type = 'reaction' AND club_id = (SELECT id FROM clubs WHERE public_id = ?)", base[strings.LastIndex(base, "/")+1:])
}

// One reaction per member per check-in; changing it keeps one row; taking it
// back deletes it; anything but the five is a 400 (BR-R, US-8.1 AC2, AC3).
func TestOneReactionPerMemberPerCheckInBRR(t *testing.T) {
	s := newStreamServer(t, 25*time.Second)
	owner, _ := signUpAs(t, s.srv, "มายด์")
	friend, _ := signUpAs(t, s.srv, "บอส")
	base, _ := newStreamClub(t, s, owner, friend)
	ci := checkIn(t, friend, base, "วิ่งแล้ว")

	got := mustReact(t, owner, base, ci, models.ReactionFire)
	if s.reactionsOf(t, ci) != 1 || got.MyReaction == nil || *got.MyReaction != models.ReactionFire ||
		len(got.Reactions) != 1 || got.Reactions[0].Count != 1 || !got.Reactions[0].Members[0].IsMe {
		t.Fatalf("rows=%d summary=%+v, want one 🔥 by me", s.reactionsOf(t, ci), got)
	}
	got = mustReact(t, owner, base, ci, models.ReactionClap)
	if s.reactionsOf(t, ci) != 1 || *got.MyReaction != models.ReactionClap || len(got.Reactions) != 1 || got.Reactions[0].Emoji != models.ReactionClap {
		t.Fatalf("rows=%d summary=%+v, want the same single row now 👏", s.reactionsOf(t, ci), got)
	}
	// A friend's reaction makes the 2nd row; their view says which is mine.
	got = mustReact(t, friend, base, ci, models.ReactionClap)
	if s.reactionsOf(t, ci) != 2 || len(got.Reactions) != 1 || got.Reactions[0].Count != 2 || *got.MyReaction != models.ReactionClap {
		t.Fatalf("rows=%d summary=%+v, want two 👏", s.reactionsOf(t, ci), got)
	}
	got, st, code := deleteReaction(t, owner, base, ci)
	if st != 200 || s.reactionsOf(t, ci) != 1 || got.MyReaction != nil || len(got.Reactions) != 1 || got.Reactions[0].Count != 1 {
		t.Fatalf("delete: %d %s rows=%d summary=%+v", st, code, s.reactionsOf(t, ci), got)
	}
	// Taking back what is not there: 200, nothing changes.
	if _, st, code := deleteReaction(t, owner, base, ci); st != 200 {
		t.Fatalf("second delete: %d %s, want 200", st, code)
	}

	for _, bad := range []string{"😂", "", "🔥🔥", "x"} {
		if _, st, code := putReaction(t, owner, base, ci, bad); st != 400 || code != "REACTION_EMOJI_INVALID" {
			t.Fatalf("emoji %q: %d %s, want 400 REACTION_EMOJI_INVALID", bad, st, code)
		}
	}
	if st, code := send(t, owner, http.MethodPut, base+"/check-ins/"+ci+"/reaction", "application/json", strings.NewReader("{"), nil); st != 400 || code != "INVALID_BODY" {
		t.Fatalf("bad body: %d %s", st, code)
	}
	// ❤ sent without the emoji selector is the same heart.
	if got := mustReact(t, owner, base, ci, "❤"); *got.MyReaction != models.ReactionHeart {
		t.Fatalf("heart = %q, want ❤️", *got.MyReaction)
	}
	if s.reactionsOf(t, ci) != 2 {
		t.Fatalf("rows = %d, want 2", s.reactionsOf(t, ci))
	}

	// The database refuses what the API does not: a sixth emoji, and a second row.
	var checkInID uint
	s.db.Raw("SELECT id FROM check_ins WHERE public_id = ?", ci).Scan(&checkInID)
	var ownerID uint
	s.db.Raw("SELECT user_id FROM reactions WHERE check_in_id = ? ORDER BY id LIMIT 1", checkInID).Scan(&ownerID)
	if err := s.db.Exec("INSERT INTO reactions (check_in_id, user_id, emoji, created_at, updated_at) VALUES (?, ?, '😂', now(), now())", checkInID, ownerID).Error; err == nil {
		t.Fatal("a sixth emoji was accepted by the database")
	}
	if err := s.db.Exec("INSERT INTO reactions (check_in_id, user_id, emoji, created_at, updated_at) VALUES (?, ?, ?, now(), now())", checkInID, ownerID, models.ReactionFire).Error; err == nil {
		t.Fatal("a second reaction by the same member was accepted by the database")
	}
}

// Two tabs or a double tap: concurrent requests still leave one row and one item.
func TestConcurrentReactionsLeaveOneRowBRR(t *testing.T) {
	s := newStreamServer(t, 25*time.Second)
	owner, _ := signUpAs(t, s.srv, "มายด์")
	friend, _ := signUpAs(t, s.srv, "บอส")
	base, _ := newStreamClub(t, s, owner, friend)
	ci := checkIn(t, friend, base, "")

	for _, emojis := range [][]string{
		{models.ReactionFire, models.ReactionFire, models.ReactionFire, models.ReactionFire, models.ReactionFire},
		{models.ReactionFire, models.ReactionClap, models.ReactionMuscle, models.ReactionHeart, models.ReactionParty},
	} {
		if _, st, _ := deleteReaction(t, owner, base, ci); st != 200 {
			t.Fatal("reset failed")
		}
		var wg sync.WaitGroup
		statuses := make([]int, len(emojis))
		for i, e := range emojis {
			wg.Add(1)
			go func() {
				defer wg.Done()
				_, statuses[i], _ = putReaction(t, owner, base, ci, e)
			}()
		}
		wg.Wait()
		for i, st := range statuses {
			if st != 200 {
				t.Fatalf("request %d answered %d, want 200", i, st)
			}
		}
		if n := s.reactionsOf(t, ci); n != 1 {
			t.Fatalf("%v: %d rows, want 1", emojis, n)
		}
		if n := s.reactionItems(t, base); n != 1 {
			t.Fatalf("%v: %d feed items, want 1", emojis, n)
		}
	}
}

// Cancelling a check-in takes its reactions and their feed items with it
// (E10, US-6.3 AC2); a friend's open feed hears checkin.deleted.
func TestCancellingACheckInDeletesItsReactionsAndTheirItemsE10(t *testing.T) {
	s := newStreamServer(t, 25*time.Second)
	owner, _ := signUpAs(t, s.srv, "มายด์")
	friend, _ := signUpAs(t, s.srv, "บอส")
	base, _ := newStreamClub(t, s, owner, friend)
	keep := checkIn(t, owner, base, "ของมายด์")
	gone := checkIn(t, friend, base, "กดผิด")
	mustReact(t, owner, base, gone, models.ReactionFire)
	mustReact(t, friend, base, gone, models.ReactionHeart) // his own: no item
	mustReact(t, friend, base, keep, models.ReactionClap)
	if s.reactionsOf(t, gone) != 2 || s.reactionItems(t, base) != 2 {
		t.Fatalf("setup: rows=%d items=%d", s.reactionsOf(t, gone), s.reactionItems(t, base))
	}

	conn := openStream(t, owner, base+"/stream", "")
	conn.want(t, "5", "ready") // 2 check-ins and 3 reactions came before
	cancelCheckIn(t, friend, base, gone)
	conn.want(t, "6", "checkin.deleted")

	if s.reactionsOf(t, gone) != 0 {
		t.Fatalf("%d reactions left on the cancelled check-in", s.reactionsOf(t, gone))
	}
	// Only the friend's 👏 on the owner's check-in is left, with its item.
	if s.reactionItems(t, base) != 1 || s.reactionsOf(t, keep) != 1 {
		t.Fatalf("items=%d kept rows=%d, want 1 and 1", s.reactionItems(t, base), s.reactionsOf(t, keep))
	}
	page := mustActivities(t, owner, base+"/activities")
	for _, it := range page.Items {
		if it.Type == "reaction" && (it.Reaction == nil || it.Reaction.CheckInID != keep) {
			t.Fatalf("feed still has a reaction to %+v", it.Reaction)
		}
	}
	// Reacting to it now: it is gone.
	if _, st, code := putReaction(t, owner, base, gone, models.ReactionFire); st != 404 || code != "CHECKIN_NOT_FOUND" {
		t.Fatalf("react to a cancelled check-in: %d %s, want 404 CHECKIN_NOT_FOUND", st, code)
	}
}

// Only active members of the club, and only for its own check-ins (E12, BR-M6).
func TestOnlyMembersReactToTheClubsCheckInsE12(t *testing.T) {
	s := newStreamServer(t, 25*time.Second)
	owner, _ := signUpAs(t, s.srv, "มายด์")
	friend, _ := signUpAs(t, s.srv, "บอส")
	outsider, _ := signUpAs(t, s.srv, "คนนอก")
	base, _ := newStreamClub(t, s, owner, friend)
	otherBase, _ := newStreamClub(t, s, outsider, nil)
	ci := checkIn(t, friend, base, "")
	foreign := checkIn(t, outsider, otherBase, "")

	// Outside the club: the same 404 as a missing club; no session: 401.
	if _, st, code := putReaction(t, outsider, base, ci, models.ReactionFire); st != 404 || code != "CLUB_NOT_FOUND" {
		t.Fatalf("outsider PUT: %d %s, want 404 CLUB_NOT_FOUND", st, code)
	}
	if _, st, code := deleteReaction(t, outsider, base, ci); st != 404 || code != "CLUB_NOT_FOUND" {
		t.Fatalf("outsider DELETE: %d %s, want 404 CLUB_NOT_FOUND", st, code)
	}
	if _, st, _ := putReaction(t, &http.Client{}, base, ci, models.ReactionFire); st != 401 {
		t.Fatalf("no session: %d, want 401", st)
	}
	// Another club's check-in through my own club does not exist.
	if _, st, code := putReaction(t, owner, base, foreign, models.ReactionFire); st != 404 || code != "CHECKIN_NOT_FOUND" {
		t.Fatalf("foreign check-in: %d %s, want 404 CHECKIN_NOT_FOUND", st, code)
	}
	if _, st, code := deleteReaction(t, owner, base, foreign); st != 404 || code != "CHECKIN_NOT_FOUND" {
		t.Fatalf("foreign check-in DELETE: %d %s, want 404 CHECKIN_NOT_FOUND", st, code)
	}
	// And the reverse: my check-in through the other club.
	if _, st, code := putReaction(t, outsider, otherBase, ci, models.ReactionFire); st != 404 || code != "CHECKIN_NOT_FOUND" {
		t.Fatalf("reverse: %d %s, want 404 CHECKIN_NOT_FOUND", st, code)
	}
	if _, st, code := putReaction(t, owner, base, utils.NewPublicID(), models.ReactionFire); st != 404 || code != "CHECKIN_NOT_FOUND" {
		t.Fatalf("missing: %d %s, want 404 CHECKIN_NOT_FOUND", st, code)
	}
	if s.reactionsOf(t, ci)+s.reactionsOf(t, foreign) != 0 {
		t.Fatal("a refused request left a reaction")
	}

	// A member who leaves keeps the reaction they gave (BR-M6) but can't
	// change it; the check-in of someone who left can still be reacted to (AC5).
	mustReact(t, owner, base, ci, models.ReactionFire)
	third, _ := signUpAs(t, s.srv, "แก้ม")
	var club struct {
		InviteToken string `json:"inviteToken"`
	}
	send(t, owner, http.MethodGet, base, "", nil, &club)
	if st, code := send(t, third, http.MethodPost, s.srv.URL+"/api/invites/"+club.InviteToken+"/join", "", nil, nil); st != 200 {
		t.Fatalf("join: %d %s", st, code)
	}
	mustReact(t, third, base, ci, models.ReactionClap)
	if st, code := send(t, third, http.MethodPost, base+"/leave", "", nil, nil); st != 200 {
		t.Fatalf("leave: %d %s", st, code)
	}
	if _, st, code := putReaction(t, third, base, ci, models.ReactionParty); st != 404 || code != "CLUB_NOT_FOUND" {
		t.Fatalf("left member PUT: %d %s, want 404 CLUB_NOT_FOUND", st, code)
	}
	if _, st, code := deleteReaction(t, third, base, ci); st != 404 || code != "CLUB_NOT_FOUND" {
		t.Fatalf("left member DELETE: %d %s, want 404 CLUB_NOT_FOUND", st, code)
	}
	var kept string
	s.db.Raw("SELECT emoji FROM reactions r JOIN users u ON u.id = r.user_id WHERE r.check_in_id = (SELECT id FROM check_ins WHERE public_id = ?) AND u.display_name = 'แก้ม'", ci).Scan(&kept)
	if kept != models.ReactionClap {
		t.Fatalf("the leaver's reaction = %q, want 👏 kept", kept)
	}
	// The friend leaves too; the owner can still react to their check-in.
	if st, code := send(t, friend, http.MethodPost, base+"/leave", "", nil, nil); st != 200 {
		t.Fatalf("friend leave: %d %s", st, code)
	}
	if got := mustReact(t, owner, base, ci, models.ReactionMuscle); len(got.Reactions) != 2 {
		t.Fatalf("summary = %+v, want 💪 by me and the leaver's 👏", got)
	}
}

// Your own check-in takes a reaction without a feed item, and so does an old one
// (US-8.1 AC4, AC5).
func TestOwnAndOldCheckInsTakeReactionsUS81(t *testing.T) {
	s := newStreamServer(t, 25*time.Second)
	owner, _ := signUpAs(t, s.srv, "มายด์")
	friend, _ := signUpAs(t, s.srv, "บอส")
	base, _ := newStreamClub(t, s, owner, friend)
	seedCheckIns(t, s, base, 40) // the owner's, one a day back to 40 days ago
	mine := checkIn(t, owner, base, "")

	mustReact(t, owner, base, mine, models.ReactionHeart)
	if s.reactionsOf(t, mine) != 1 || s.reactionItems(t, base) != 0 {
		t.Fatalf("rows=%d items=%d, want a reaction and no item for my own check-in", s.reactionsOf(t, mine), s.reactionItems(t, base))
	}
	var oldest string
	s.db.Raw(`SELECT public_id FROM check_ins WHERE club_id = (SELECT id FROM clubs WHERE public_id = ?) ORDER BY check_date LIMIT 1`,
		base[strings.LastIndex(base, "/")+1:]).Scan(&oldest)
	mustReact(t, friend, base, oldest, models.ReactionParty)
	if s.reactionsOf(t, oldest) != 1 || s.reactionItems(t, base) != 1 {
		t.Fatalf("rows=%d items=%d, want the old check-in to take the friend's 🎉 and one item", s.reactionsOf(t, oldest), s.reactionItems(t, base))
	}
}

// The stream names what changed by id and the API gives the data, which after a
// refresh is the same (US-8.1 AC6, AC7, US-9.1, RT-S2).
func TestReactionEventsNameTheItemsAndTheFeedAgreesAfterRefreshUS81AC7(t *testing.T) {
	s := newStreamServer(t, 25*time.Second)
	owner, _ := signUpAs(t, s.srv, "มายด์")
	friend, _ := signUpAs(t, s.srv, "บอส")
	base, _ := newStreamClub(t, s, owner, friend)
	ci := checkIn(t, owner, base, "วิ่งแล้ว")
	checkInItem := mustActivities(t, owner, base+"/activities").Items[0].ID

	conn := openStream(t, owner, base+"/stream", "")
	conn.want(t, "1", "ready")
	mustReact(t, friend, base, ci, models.ReactionFire)
	ev := conn.want(t, "2", "reaction.set")
	var data map[string]string
	if err := json.Unmarshal([]byte(ev.Data), &data); err != nil {
		t.Fatal(err)
	}
	itemID := data["activityId"]
	if data["checkInId"] != ci || data["memberId"] == "" || itemID == "" || data["checkInActivityId"] != checkInItem {
		t.Fatalf("event data = %v, want the check-in, who, the reaction's item and the check-in's item", data)
	}
	var item activityBody
	if st, code := send(t, owner, http.MethodGet, base+"/activities/"+itemID, "", nil, &item); st != 200 {
		t.Fatalf("item: %d %s", st, code)
	}
	if item.Type != "reaction" || item.Actor.DisplayName != "บอส" || item.Reaction == nil || item.Reaction.Emoji != models.ReactionFire ||
		item.Reaction.CheckInID != ci || item.Reaction.Owner.DisplayName != "มายด์" || !item.Reaction.Owner.IsMe {
		t.Fatalf("item = %+v, want บอส's 🔥 on มายด์'s check-in (mine)", item)
	}

	// Changing the emoji edits the same item.
	mustReact(t, friend, base, ci, models.ReactionClap)
	ev = conn.want(t, "3", "reaction.set")
	if !strings.Contains(ev.Data, `"activityId":"`+itemID+`"`) {
		t.Fatalf("event %s, want the same item %s", ev.Data, itemID)
	}
	// My own reaction to my check-in: an event without a reaction item.
	mustReact(t, owner, base, ci, models.ReactionHeart)
	ev = conn.want(t, "4", "reaction.set")
	if strings.Contains(ev.Data, `"activityId"`) || !strings.Contains(ev.Data, `"checkInActivityId":"`+checkInItem+`"`) {
		t.Fatalf("event %s, want only the check-in's item", ev.Data)
	}

	// What the events pointed at, fetched one by one, equals the refreshed feed.
	var one activityBody
	send(t, owner, http.MethodGet, base+"/activities/"+checkInItem, "", nil, &one)
	feed := mustActivities(t, owner, base+"/activities")
	var fromFeed *activityBody
	for i := range feed.Items {
		if feed.Items[i].ID == checkInItem {
			fromFeed = &feed.Items[i]
		}
	}
	if fromFeed == nil {
		t.Fatal("the check-in's item is not in the feed")
	}
	a, _ := json.Marshal(one)
	b, _ := json.Marshal(fromFeed)
	if string(a) != string(b) {
		t.Fatalf("item by id %s\nitem in feed %s", a, b)
	}
	got := fromFeed.Reactions
	if len(got) != 2 || got[0].Emoji != models.ReactionClap || got[0].Members[0].DisplayName != "บอส" || got[0].Members[0].IsMe ||
		got[1].Emoji != models.ReactionHeart || !got[1].Members[0].IsMe || fromFeed.MyReaction == nil || *fromFeed.MyReaction != models.ReactionHeart {
		t.Fatalf("reactions = %+v mine %v, want 👏 by บอส and ❤️ by me", got, fromFeed.MyReaction)
	}

	// Taking it back removes the item and says which.
	if _, st, _ := deleteReaction(t, friend, base, ci); st != 200 {
		t.Fatal("delete failed")
	}
	ev = conn.want(t, "5", "reaction.deleted")
	if !strings.Contains(ev.Data, `"activityId":"`+itemID+`"`) {
		t.Fatalf("event %s, want the removed item %s", ev.Data, itemID)
	}
	if st, code := send(t, owner, http.MethodGet, base+"/activities/"+itemID, "", nil, nil); st != 404 || code != "ACTIVITY_NOT_FOUND" {
		t.Fatalf("removed item: %d %s, want 404 ACTIVITY_NOT_FOUND", st, code)
	}
	// Nothing more: the repeat and the delete of nothing are silent.
	mustReact(t, owner, base, ci, models.ReactionHeart)
	deleteReaction(t, friend, base, ci)
	select {
	case ev := <-conn.events:
		t.Fatalf("extra event %+v", ev)
	case <-time.After(150 * time.Millisecond):
	}
}
