package usecase_test

import (
	"context"
	"encoding/json"
	"strconv"
	"testing"

	"tiny-habit-club/api/internal/usecase"
	"tiny-habit-club/api/models"
)

// Task 022: member and club changes write a feed item and a stream event in
// the same Record as the change (US-9.1 AC1, RT-S2).

// itemsOf returns the club's feed rows oldest first.
func itemsOf(a *fakeActivities, clubID uint) []models.Activity {
	a.mu.Lock()
	defer a.mu.Unlock()
	var out []models.Activity
	for _, r := range a.rows {
		if r.ClubID == clubID {
			out = append(out, r)
		}
	}
	return out
}

func typesOf(items []models.Activity) []string {
	out := make([]string, 0, len(items))
	for _, a := range items {
		out = append(out, a.Type)
	}
	return out
}

func dataOfItem(t *testing.T, a models.Activity) models.ActivityData {
	t.Helper()
	var d models.ActivityData
	if err := json.Unmarshal(a.Data, &d); err != nil {
		t.Fatalf("data %q: %v", a.Data, err)
	}
	return d
}

// streamOf returns the stream events of a club and the data of each.
func streamOf(t *testing.T, p *streamParts) ([]models.ClubStreamEvent, []map[string]string) {
	t.Helper()
	evs := p.log.all()
	datas := make([]map[string]string, 0, len(evs))
	for _, ev := range evs {
		var m map[string]string
		if err := json.Unmarshal(ev.Payload, &m); err != nil {
			t.Fatal(err)
		}
		datas = append(datas, m)
	}
	return evs, datas
}

func wantTypes(t *testing.T, got []models.Activity, want ...string) {
	t.Helper()
	if g := typesOf(got); len(g) != len(want) {
		t.Fatalf("feed types = %v, want %v", g, want)
	} else {
		for i := range g {
			if g[i] != want[i] {
				t.Fatalf("feed types = %v, want %v", g, want)
			}
		}
	}
}

// wantLastEvent checks the latest stream event: its type, whose it is and
// that it names the feed item.
func wantLastEvent(t *testing.T, p *streamParts, typ, memberID string, item models.Activity) {
	t.Helper()
	evs, datas := streamOf(t, p)
	if len(evs) == 0 {
		t.Fatal("no stream event")
	}
	last, data := evs[len(evs)-1], datas[len(datas)-1]
	if last.Type != typ || data["memberId"] != memberID || data["activityId"] != strconv.Itoa(int(item.ID)) {
		t.Fatalf("event %s %v, want %s of %s with activityId %d", last.Type, data, typ, memberID, item.ID)
	}
}

// --- joining (US-4.3, E13) ---------------------------------------------

func newJoinEnv(t *testing.T) (*clubEnv, string, uint, string) {
	t.Helper()
	e := newClubEnv(t)
	c, err := e.uc.Create(context.Background(), 7, validClub())
	if err != nil {
		t.Fatal(err)
	}
	return e, c.Club.PublicID, c.Club.ID, c.Club.InviteToken
}

func TestJoiningAddsOneItemAndAStreamEventUS91(t *testing.T) {
	e, _, clubDBID, token := newJoinEnv(t)
	if _, err := e.uc.Join(context.Background(), 9, token); err != nil {
		t.Fatal(err)
	}
	items := itemsOf(e.acts, clubDBID)
	wantTypes(t, items, models.ActivityMemberJoined)
	a := items[0]
	if a.ActorID != 9 || !a.CreatedAt.Equal(e.clock.Now()) || a.CheckInID != nil {
		t.Fatalf("item = %+v, want actor 9 at the server clock", a)
	}
	wantLastEvent(t, e.parts, models.StreamMemberJoined, "u9", a)
}

func TestJoiningAClubYouAreAlreadyInAddsNothingUS43AC4(t *testing.T) {
	e, _, clubDBID, token := newJoinEnv(t)
	ctx := context.Background()
	if _, err := e.uc.Join(ctx, 9, token); err != nil {
		t.Fatal(err)
	}
	events := len(e.parts.log.all())
	if _, err := e.uc.Join(ctx, 9, token); err != nil {
		t.Fatalf("second join: %v", err)
	}
	if _, err := e.uc.Join(ctx, 7, token); err != nil { // the owner opens their own link
		t.Fatalf("owner join: %v", err)
	}
	wantTypes(t, itemsOf(e.acts, clubDBID), models.ActivityMemberJoined)
	if n := len(e.parts.log.all()); n != events {
		t.Fatalf("stream events %d -> %d, a repeated join must add none", events, n)
	}
}

func TestJoinThatFailsAddsNothing(t *testing.T) {
	e, _, clubDBID, token := newJoinEnv(t)
	ctx := context.Background()
	if _, err := e.uc.Join(ctx, 9, "not-a-token"); err == nil {
		t.Fatal("join with a wrong link must fail")
	}
	e.clubs.mu.Lock()
	e.clubs.clubs[clubDBID].InviteToken = "reset-after-lookup"
	e.clubs.mu.Unlock()
	if _, err := e.uc.Join(ctx, 9, token); err == nil { // the old link
		t.Fatal("join with a reset link must fail")
	}
	if n := len(itemsOf(e.acts, clubDBID)); n != 0 || len(e.parts.log.all()) != 0 {
		t.Fatalf("items %d, events %d after failed joins, want none", n, len(e.parts.log.all()))
	}
}

func TestJoinThatLosesTheRaceWithDeleteIsInvalidInvite(t *testing.T) {
	e, _, clubDBID, token := newJoinEnv(t)
	e.parts.log.mu.Lock()
	e.parts.log.gone[clubDBID] = true
	e.parts.log.mu.Unlock()
	_, err := e.uc.Join(context.Background(), 9, token)
	wantAppError(t, err, usecase.ErrInviteInvalid)
	if n := len(itemsOf(e.acts, clubDBID)); n != 0 {
		t.Fatalf("items = %d, want none", n)
	}
}

func TestLeavingAndJoiningAgainAddsAnotherJoinE13(t *testing.T) {
	e := newMembershipEnv(t) // user 9 joined
	ctx := context.Background()
	if err := e.members.Leave(ctx, friendID, e.clubID); err != nil {
		t.Fatal(err)
	}
	if _, err := e.clubUC.Join(ctx, friendID, e.token); err != nil {
		t.Fatal(err)
	}
	items := itemsOf(e.acts, 1)
	wantTypes(t, items, models.ActivityMemberJoined, models.ActivityMemberLeft, models.ActivityMemberJoined)
	wantLastEvent(t, e.parts, models.StreamMemberJoined, "u9", items[2])
}

// --- leaving and removal (US-5.1 AC6, US-5.2 AC3) -----------------------

func TestLeavingAddsAnItemInTheSameChangeUS51AC6(t *testing.T) {
	e := newMembershipEnv(t)
	if err := e.members.Leave(context.Background(), friendID, e.clubID); err != nil {
		t.Fatal(err)
	}
	items := itemsOf(e.acts, 1)
	wantTypes(t, items, models.ActivityMemberJoined, models.ActivityMemberLeft)
	a := items[1]
	if a.ActorID != friendID || !a.CreatedAt.Equal(e.clock.Now()) {
		t.Fatalf("item = %+v, want actor %d at the server clock", a, friendID)
	}
	wantLastEvent(t, e.parts, models.StreamMemberLeft, "u9", a)
}

func TestRemovingAddsAnItemAboutTheRemovedMemberUS52AC3(t *testing.T) {
	e := newMembershipEnv(t)
	if _, err := e.members.Remove(context.Background(), e.ownerID, e.clubID, fakeUserPublicID(friendID), true); err != nil {
		t.Fatal(err)
	}
	items := itemsOf(e.acts, 1)
	wantTypes(t, items, models.ActivityMemberJoined, models.ActivityMemberRemoved)
	if items[1].ActorID != friendID {
		t.Fatalf("actor = %d, want the removed member %d", items[1].ActorID, friendID)
	}
	wantLastEvent(t, e.parts, models.StreamMemberRemoved, "u9", items[1])
}

func TestLeaveAndRemoveThatAreRefusedAddNothing(t *testing.T) {
	e := newMembershipEnv(t)
	ctx := context.Background()
	before := len(itemsOf(e.acts, 1))
	events := len(e.parts.log.all())
	if err := e.members.Leave(ctx, e.ownerID, e.clubID); err == nil { // the owner can't leave
		t.Fatal("owner left")
	}
	if _, err := e.members.Remove(ctx, friendID, e.clubID, fakeUserPublicID(e.ownerID), false); err == nil { // not the owner
		t.Fatal("member removed the owner")
	}
	if _, err := e.members.Remove(ctx, e.ownerID, e.clubID, fakeUserPublicID(thirdID), false); err == nil { // not in the club
		t.Fatal("removed someone who is not a member")
	}
	if n := len(itemsOf(e.acts, 1)); n != before || len(e.parts.log.all()) != events {
		t.Fatalf("items %d -> %d, events %d -> %d, want no change", before, n, events, len(e.parts.log.all()))
	}
}

// --- editing the club (US-3.2 AC1, US-9.1 AC1 [C #37]) -----------------

func newEditEnv(t *testing.T) (*clubEnv, string, uint) {
	t.Helper()
	e := newClubEnv(t)
	in := validClub()
	in.Description = "วิ่งทุกเช้า"
	c, err := e.uc.Create(context.Background(), 7, in)
	if err != nil {
		t.Fatal(err)
	}
	return e, c.Club.PublicID, c.Club.ID
}

func TestEditingOneFieldAddsOneItemNamingIt(t *testing.T) {
	cases := map[string]struct {
		in   usecase.UpdateClubInput
		want []string
	}{
		"name":        {usecase.UpdateClubInput{Name: "วิ่งเย็น", Description: "วิ่งทุกเช้า", Emoji: "🏃"}, []string{"name"}},
		"description": {usecase.UpdateClubInput{Name: "วิ่งเช้า 3 กม.", Description: "วิ่งทุกวัน", Emoji: "🏃"}, []string{"description"}},
		"emoji":       {usecase.UpdateClubInput{Name: "วิ่งเช้า 3 กม.", Description: "วิ่งทุกเช้า", Emoji: "📚"}, []string{"emoji"}},
		"description removed": {usecase.UpdateClubInput{Name: "วิ่งเช้า 3 กม.", Description: "  ", Emoji: "🏃"},
			[]string{"description"}},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			e, id, clubDBID := newEditEnv(t)
			if _, err := e.uc.UpdateInfo(context.Background(), 7, id, c.in); err != nil {
				t.Fatal(err)
			}
			items := itemsOf(e.acts, clubDBID)
			wantTypes(t, items, models.ActivityClubUpdated)
			d := dataOfItem(t, items[0])
			if len(d.Fields) != len(c.want) || d.Fields[0] != c.want[0] {
				t.Fatalf("fields = %v, want %v", d.Fields, c.want)
			}
			if items[0].ActorID != 7 {
				t.Fatalf("actor = %d, want the owner", items[0].ActorID)
			}
			wantLastEvent(t, e.parts, models.StreamClubUpdated, "u7", items[0])
		})
	}
}

func TestEditingSeveralFieldsAtOnceAddsOneItemInFixedOrder(t *testing.T) {
	e, id, clubDBID := newEditEnv(t)
	_, err := e.uc.UpdateInfo(context.Background(), 7, id,
		usecase.UpdateClubInput{Name: "อ่านหนังสือ", Description: "วันละหน้า", Emoji: "📚"})
	if err != nil {
		t.Fatal(err)
	}
	items := itemsOf(e.acts, clubDBID)
	wantTypes(t, items, models.ActivityClubUpdated)
	if d := dataOfItem(t, items[0]); len(d.Fields) != 3 || d.Fields[0] != "name" || d.Fields[1] != "description" || d.Fields[2] != "emoji" {
		t.Fatalf("fields = %v, want [name description emoji]", d.Fields)
	}
	if n := len(e.parts.log.all()); n != 1 {
		t.Fatalf("stream events = %d, want 1 for one save", n)
	}
}

func TestSavingWithoutAChangeAddsNothing(t *testing.T) {
	e, id, clubDBID := newEditEnv(t)
	ctx := context.Background()
	same := usecase.UpdateClubInput{Name: "วิ่งเช้า 3 กม.", Description: "วิ่งทุกเช้า", Emoji: "🏃"}
	if _, err := e.uc.UpdateInfo(ctx, 7, id, same); err != nil {
		t.Fatal(err)
	}
	same.Name = "  วิ่งเช้า 3 กม. " // trimmed the same as the web: no change
	if _, err := e.uc.UpdateInfo(ctx, 7, id, same); err != nil {
		t.Fatal(err)
	}
	if n := len(itemsOf(e.acts, clubDBID)); n != 0 || len(e.parts.log.all()) != 0 {
		t.Fatalf("items %d, events %d after saves with no change, want none", n, len(e.parts.log.all()))
	}
}

func TestEditRefusedAddsNothing(t *testing.T) {
	e, id, clubDBID := newEditEnv(t)
	ctx := context.Background()
	e.clubs.addMember(clubDBID, 9)
	if _, err := e.uc.UpdateInfo(ctx, 9, id, usecase.UpdateClubInput{Name: "ของฉัน", Emoji: "🏃"}); err == nil {
		t.Fatal("a member edited the club")
	}
	if _, err := e.uc.UpdateInfo(ctx, 7, id, usecase.UpdateClubInput{Name: "", Emoji: "🏃"}); err == nil {
		t.Fatal("an empty name was saved")
	}
	if n := len(itemsOf(e.acts, clubDBID)); n != 0 || len(e.parts.log.all()) != 0 {
		t.Fatalf("items %d, events %d, want none", n, len(e.parts.log.all()))
	}
}

// --- goals (US-3.2 AC2, [C #37]) ---------------------------------------

// goalEnv is a weekly 3× club made on Wed 25 Nov 2026; a new goal starts on
// Sun 29 Nov.
func goalEnv(t *testing.T) (*clubEnv, string, uint) {
	t.Helper()
	e := newClubEnv(t)
	e.clock.T = at("2026-11-25", 9, 0)
	in := validClub()
	in.GoalType, in.GoalTarget = "weekly", 3
	c, err := e.uc.Create(context.Background(), 7, in)
	if err != nil {
		t.Fatal(err)
	}
	return e, c.Club.PublicID, c.Club.ID
}

func TestSettingANewGoalAddsAPendingItemUS32AC2(t *testing.T) {
	e, id, clubDBID := goalEnv(t)
	if _, err := e.uc.ChangeGoal(context.Background(), 7, id, "daily", 1); err != nil {
		t.Fatal(err)
	}
	items := itemsOf(e.acts, clubDBID)
	wantTypes(t, items, models.ActivityGoalPending)
	d := dataOfItem(t, items[0])
	if d.GoalType != "daily" || d.Target != 1 || d.EffectiveFrom != "2026-11-29" {
		t.Fatalf("data = %+v, want daily 1 from 2026-11-29", d)
	}
	if items[0].ActorID != 7 {
		t.Fatalf("actor = %d, want the owner", items[0].ActorID)
	}
	wantLastEvent(t, e.parts, models.StreamClubUpdated, "u7", items[0])
}

func TestSettingAnotherGoalOverThePendingOneAddsAnotherItemAndKeepsTheOld(t *testing.T) {
	e, id, clubDBID := goalEnv(t)
	ctx := context.Background()
	_, _ = e.uc.ChangeGoal(ctx, 7, id, "daily", 1)
	if _, err := e.uc.ChangeGoal(ctx, 7, id, "weekly", 5); err != nil {
		t.Fatal(err)
	}
	items := itemsOf(e.acts, clubDBID)
	wantTypes(t, items, models.ActivityGoalPending, models.ActivityGoalPending)
	if d := dataOfItem(t, items[0]); d.GoalType != "daily" {
		t.Fatalf("first item changed to %+v", d)
	}
	if d := dataOfItem(t, items[1]); d.GoalType != "weekly" || d.Target != 5 || d.EffectiveFrom != "2026-11-29" {
		t.Fatalf("second item = %+v", d)
	}
}

func TestSettingTheSamePendingGoalAgainAddsNothing(t *testing.T) {
	e, id, clubDBID := goalEnv(t)
	ctx := context.Background()
	_, _ = e.uc.ChangeGoal(ctx, 7, id, "daily", 1)
	if _, err := e.uc.ChangeGoal(ctx, 7, id, "daily", 1); err != nil {
		t.Fatal(err)
	}
	wantTypes(t, itemsOf(e.acts, clubDBID), models.ActivityGoalPending)
	if n := len(e.parts.log.all()); n != 1 {
		t.Fatalf("stream events = %d, want 1", n)
	}
}

func TestChangingBackToTheCurrentGoalAddsACancelItemAndKeepsThePendingOne(t *testing.T) {
	e, id, clubDBID := goalEnv(t)
	ctx := context.Background()
	_, _ = e.uc.ChangeGoal(ctx, 7, id, "daily", 1)
	if _, err := e.uc.ChangeGoal(ctx, 7, id, "weekly", 3); err != nil {
		t.Fatal(err)
	}
	items := itemsOf(e.acts, clubDBID)
	wantTypes(t, items, models.ActivityGoalPending, models.ActivityGoalCanceled) // the pending item stays
	d := dataOfItem(t, items[1])
	if d.GoalType != "weekly" || d.Target != 3 || d.EffectiveFrom != "" {
		t.Fatalf("cancel data = %+v, want the goal that stays: weekly 3", d)
	}
	wantLastEvent(t, e.parts, models.StreamClubUpdated, "u7", items[1])
}

func TestSettingTheCurrentGoalWhenNothingIsPendingAddsNothing(t *testing.T) {
	e, id, clubDBID := goalEnv(t)
	if _, err := e.uc.ChangeGoal(context.Background(), 7, id, "weekly", 3); err != nil {
		t.Fatal(err)
	}
	if n := len(itemsOf(e.acts, clubDBID)); n != 0 || len(e.parts.log.all()) != 0 {
		t.Fatalf("items %d, events %d, want none", n, len(e.parts.log.all()))
	}
}

func TestGoalChangeThatFailsAddsNothing(t *testing.T) {
	e, id, clubDBID := goalEnv(t)
	ctx := context.Background()
	if _, err := e.uc.ChangeGoal(ctx, 7, id, "weekly", 9); err == nil { // 9 a week is out of range
		t.Fatal("invalid goal accepted")
	}
	e.clubs.addMember(clubDBID, 9)
	if _, err := e.uc.ChangeGoal(ctx, 9, id, "daily", 1); err == nil { // not the owner
		t.Fatal("a member changed the goal")
	}
	if n := len(itemsOf(e.acts, clubDBID)); n != 0 || len(e.parts.log.all()) != 0 {
		t.Fatalf("items %d, events %d, want none", n, len(e.parts.log.all()))
	}
}
