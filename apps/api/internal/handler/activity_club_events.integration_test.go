//go:build integration

package handler_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"
)

// Joining, editing the club, setting and cancelling a goal, leaving and
// removal each add one feed item and one stream event, named by activityId
// (task 022, US-9.1 AC1, RT-S2). The event and the item come from the same
// transaction as the change, so what the feed shows after a refresh is what
// the stream said.
func TestMemberAndClubEventsReachTheFeedAndTheStreamUS91AC1(t *testing.T) {
	s := newStreamServer(t, 25*time.Second)
	owner, _ := signUpAs(t, s.srv, "มายด์")
	friend, _ := signUpAs(t, s.srv, "บอส")
	base, _ := newStreamClub(t, s, owner, nil)
	ownerID, friendID := myID(t, s, owner), myID(t, s, friend)
	var club struct {
		InviteToken string `json:"inviteToken"`
	}
	if st, code := send(t, owner, http.MethodGet, base, "", nil, &club); st != 200 {
		t.Fatalf("club: %d %s", st, code)
	}
	stream := openStream(t, owner, base+"/stream", "")
	stream.want(t, "0", "ready")

	// Each step makes one event; the item it names is the newest in the feed.
	seq := 0
	step := func(do func(), typ, memberID, itemType string) activityBody {
		t.Helper()
		do()
		seq++
		ev := stream.want(t, string(rune('0'+seq)), typ)
		var data map[string]string
		if err := json.Unmarshal([]byte(ev.Data), &data); err != nil {
			t.Fatal(err)
		}
		if data["memberId"] != memberID || data["activityId"] == "" {
			t.Fatalf("%s data %v, want memberId %s and an activityId", typ, data, memberID)
		}
		var item activityBody
		if st, code := send(t, owner, http.MethodGet, base+"/activities/"+data["activityId"], "", nil, &item); st != 200 {
			t.Fatalf("item %s: %d %s", data["activityId"], st, code)
		}
		if item.Type != itemType {
			t.Fatalf("item type %s, want %s", item.Type, itemType)
		}
		if top := mustActivities(t, owner, base+"/activities").Items[0]; top.ID != item.ID {
			t.Fatalf("newest item %s, want the one the event named (%s)", top.ID, item.ID)
		}
		return item
	}
	do := func(method, url, body string) func() {
		return func() {
			c := owner
			if strings.HasSuffix(url, "/join") || strings.HasSuffix(url, "/leave") {
				c = friend
			}
			if st, code := send(t, c, method, url, "application/json", strings.NewReader(body), nil); st != 200 {
				t.Fatalf("%s %s: %d %s", method, url, st, code)
			}
		}
	}

	joined := step(do(http.MethodPost, s.srv.URL+"/api/invites/"+club.InviteToken+"/join", ""),
		"member.joined", friendID, "member_joined")
	if joined.Actor.DisplayName != "บอส" || joined.Actor.HasLeft {
		t.Fatalf("join item actor = %+v", joined.Actor)
	}
	// Joining again changes nothing: no item, no event.
	do(http.MethodPost, s.srv.URL+"/api/invites/"+club.InviteToken+"/join", "")()
	before := len(mustActivities(t, owner, base+"/activities").Items)

	edited := step(do(http.MethodPatch, base, `{"name":"วิ่งเย็น","description":"","emoji":"🚴"}`),
		"club.updated", ownerID, "club_updated")
	if strings.Join(edited.ChangedFields, ",") != "name,emoji" {
		t.Fatalf("changedFields = %v, want name,emoji", edited.ChangedFields)
	}
	// Saving the same values again: no item (checked with the count below).
	do(http.MethodPatch, base, `{"name":"วิ่งเย็น","description":"","emoji":"🚴"}`)()

	// The club is "daily" (newStreamClub): a weekly goal starts next week.
	pending := step(do(http.MethodPut, base+"/goal", `{"goalType":"weekly","goalTarget":3}`),
		"club.updated", ownerID, "goal_pending")
	if pending.Goal == nil || pending.Goal.Type != "weekly" || pending.Goal.Target != 3 || pending.Goal.EffectiveFrom == nil {
		t.Fatalf("pending goal = %+v", pending.Goal)
	}
	canceled := step(do(http.MethodPut, base+"/goal", `{"goalType":"daily","goalTarget":1}`),
		"club.updated", ownerID, "goal_canceled")
	if canceled.Goal == nil || canceled.Goal.Type != "daily" || canceled.Goal.EffectiveFrom != nil {
		t.Fatalf("cancel goal = %+v", canceled.Goal)
	}
	left := step(do(http.MethodPost, base+"/leave", ""), "member.left", friendID, "member_left")
	if left.Actor.DisplayName != "บอส" {
		t.Fatalf("left item actor = %+v", left.Actor)
	}
	step(func() {
		if st, code := send(t, friend, http.MethodPost, s.srv.URL+"/api/invites/"+club.InviteToken+"/join", "", nil, nil); st != 200 {
			t.Fatalf("rejoin: %d %s", st, code)
		}
	}, "member.joined", friendID, "member_joined")
	removed := step(func() {
		if st, code := send(t, owner, http.MethodDelete, base+"/members/"+friendID, "", nil, nil); st != 200 {
			t.Fatalf("remove: %d %s", st, code)
		}
	}, "member.removed", friendID, "member_removed")
	if removed.Actor.DisplayName != "บอส" {
		t.Fatalf("removed item actor = %+v", removed.Actor)
	}

	// 2 joins, 1 edit, 2 goal items, 1 leave, 1 removal; the pending-goal item stays after the cancel.
	feed := mustActivities(t, owner, base+"/activities")
	var got []string
	for _, it := range feed.Items {
		got = append(got, it.Type)
	}
	want := "member_removed,member_joined,member_left,goal_canceled,goal_pending,club_updated,member_joined"
	if strings.Join(got, ",") != want {
		t.Fatalf("feed = %v\nwant %s", got, want)
	}
	if before != 1 {
		t.Fatalf("a second join added items: %d before the edit, want 1", before)
	}
}
