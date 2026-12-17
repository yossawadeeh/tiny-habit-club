package usecase_test

import (
	"context"
	"strconv"
	"testing"
	"time"

	"go.uber.org/zap"

	"tiny-habit-club/api/internal/repository"
	"tiny-habit-club/api/internal/usecase"
	"tiny-habit-club/api/models"
	"tiny-habit-club/api/shared/utils"
)

// Task 023: reactions to check-ins (F8, BR-R, US-9.1 AC1, RT-S2).

type reactionEnv struct {
	ce        *clubEnv
	clubID    string
	clubDBID  uint
	checkIns  *fakeCheckIns
	acts      *fakeActivities
	reactions *fakeReactions
	parts     *streamParts
	checkInUC usecase.CheckInUsecase
	activity  usecase.ActivityUsecase
	uc        usecase.ReactionUsecase
}

const (
	reactOwner  = 7
	reactFriend = 8
	reactThird  = 9
)

// newReactionEnv: user 7 owns a weekly club made on Wed 25 Nov 2026 (23:30
// Bangkok); users 8 and 9 joined it.
func newReactionEnv(t *testing.T) *reactionEnv {
	t.Helper()
	ce := newClubEnv(t)
	club, err := ce.uc.Create(context.Background(), reactOwner, validClub())
	if err != nil {
		t.Fatal(err)
	}
	for _, u := range []uint{reactFriend, reactThird} {
		if _, err := ce.uc.Join(context.Background(), u, club.Club.InviteToken); err != nil {
			t.Fatal(err)
		}
	}
	e := &reactionEnv{ce: ce, clubID: club.Club.PublicID, clubDBID: club.Club.ID, checkIns: newFakeCheckIns(), parts: newStreamParts(ce.clock)}
	e.reactions = newFakeReactions(e.checkIns)
	e.acts = newFakeActivities(e.checkIns, ce.clubs)
	e.acts.reactions = e.reactions
	e.build(t, ce.clubs, e.checkIns)
	return e
}

// build wires the usecases over the given club and check-in stores (tests
// wrap them to change things at a chosen moment).
func (e *reactionEnv) build(t *testing.T, clubs repository.ClubRepository, checkIns repository.CheckInRepository) {
	t.Helper()
	st := newFakeStorage()
	e.checkInUC = usecase.NewCheckInUsecase(testConfig(t), clubs, checkIns, e.acts, newFakeFiles(e.checkIns), st, e.ce.clock, zap.NewNop(), e.parts.events)
	e.activity = usecase.NewActivityUsecase(clubs, e.acts, e.reactions, st)
	e.uc = usecase.NewReactionUsecase(clubs, checkIns, e.reactions, e.acts, e.parts.events, e.ce.clock)
}

func (e *reactionEnv) checkIn(t *testing.T, userID uint) *models.CheckIn {
	t.Helper()
	c, _, err := e.checkInUC.Create(context.Background(), userID, e.clubID, usecase.CreateCheckInInput{Message: "วิ่งแล้ว"})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func (e *reactionEnv) react(t *testing.T, userID uint, c *models.CheckIn, emoji string) *usecase.ReactionSummary {
	t.Helper()
	s, err := e.uc.Set(context.Background(), userID, e.clubID, c.PublicID, emoji)
	if err != nil {
		t.Fatalf("user %d reacting %s: %v", userID, emoji, err)
	}
	return s
}

func (e *reactionEnv) lastEvent(t *testing.T) (models.ClubStreamEvent, map[string]string) {
	t.Helper()
	evs, datas := streamOf(t, e.parts)
	if len(evs) == 0 {
		t.Fatal("no stream event")
	}
	return evs[len(evs)-1], datas[len(datas)-1]
}

func (e *reactionEnv) reactionItems() []models.Activity {
	var out []models.Activity
	for _, a := range itemsOf(e.acts, e.clubDBID) {
		if a.Type == models.ActivityReaction {
			out = append(out, a)
		}
	}
	return out
}

func (e *reactionEnv) leave(userID uint) {
	e.ce.clubs.mu.Lock()
	defer e.ce.clubs.mu.Unlock()
	now := e.ce.clock.Now()
	for _, m := range e.ce.clubs.members {
		if m.ClubID == e.clubDBID && m.UserID == userID && m.LeftAt == nil {
			m.LeftAt = &now
		}
	}
}

func id(n uint) string { return strconv.Itoa(int(n)) }

// --- BR-R: one reaction per member per check-in --------------------------

func TestFirstReactionMakesOneRowOneItemAndAStreamEventBRRUS91(t *testing.T) {
	e := newReactionEnv(t)
	c := e.checkIn(t, reactFriend)
	checkInItem := e.acts.rows[len(e.acts.rows)-1]
	s := e.react(t, reactOwner, c, models.ReactionFire)
	if e.reactions.count() != 1 || s.Mine != models.ReactionFire || len(s.Groups) != 1 ||
		s.Groups[0].Emoji != models.ReactionFire || len(s.Groups[0].Members) != 1 || !s.Groups[0].Members[0].IsMe {
		t.Fatalf("rows=%d summary=%+v, want one 🔥 by me", e.reactions.count(), s)
	}
	items := e.reactionItems()
	if len(items) != 1 {
		t.Fatalf("reaction items = %d, want 1", len(items))
	}
	a := items[0]
	if a.ActorID != reactOwner || a.ClubID != e.clubDBID || a.CheckInID == nil || *a.CheckInID != c.ID ||
		a.ReactionID == nil || !a.CreatedAt.Equal(e.ce.clock.Now()) {
		t.Fatalf("item = %+v, want the owner's reaction to check-in %d at the server clock", a, c.ID)
	}
	ev, data := e.lastEvent(t)
	if ev.Type != models.StreamReactionSet || data["checkInId"] != c.PublicID || data["memberId"] != "u7" ||
		data["activityId"] != id(a.ID) || data["checkInActivityId"] != id(checkInItem.ID) {
		t.Fatalf("event %s %v, want reaction.set naming the check-in, the reactor, item %d and the check-in's item %d",
			ev.Type, data, a.ID, checkInItem.ID)
	}
}

func TestChangingTheEmojiKeepsOneRowAndOneItemBRRUS91(t *testing.T) {
	e := newReactionEnv(t)
	c := e.checkIn(t, reactFriend)
	e.react(t, reactOwner, c, models.ReactionFire)
	before := e.reactionItems()[0]
	s := e.react(t, reactOwner, c, models.ReactionClap)
	if e.reactions.count() != 1 || s.Mine != models.ReactionClap || len(s.Groups) != 1 || s.Groups[0].Emoji != models.ReactionClap {
		t.Fatalf("rows=%d summary=%+v, want one 👏", e.reactions.count(), s)
	}
	items := e.reactionItems()
	if len(items) != 1 || items[0].ID != before.ID || *items[0].ReactionID != *before.ReactionID {
		t.Fatalf("items = %+v, want the same single item %d edited in place", items, before.ID)
	}
	ev, data := e.lastEvent(t)
	if ev.Type != models.StreamReactionSet || data["activityId"] != id(before.ID) {
		t.Fatalf("event %s %v, want reaction.set of the same item %d", ev.Type, data, before.ID)
	}
	// The feed shows the new emoji on that item.
	got, err := e.activity.Get(context.Background(), reactOwner, e.clubID, id(before.ID))
	if err != nil || got.Item.Reaction == nil || got.Item.Reaction.Emoji != models.ReactionClap {
		t.Fatalf("item %+v err %v, want 👏", got, err)
	}
}

func TestTheSameEmojiAgainChangesNothingBRR(t *testing.T) {
	e := newReactionEnv(t)
	c := e.checkIn(t, reactFriend)
	e.react(t, reactOwner, c, models.ReactionFire)
	events := len(e.parts.log.all())
	s := e.react(t, reactOwner, c, models.ReactionFire)
	if e.reactions.count() != 1 || len(e.reactionItems()) != 1 || len(e.parts.log.all()) != events || s.Mine != models.ReactionFire {
		t.Fatalf("rows=%d items=%d events=%d (was %d), want nothing new", e.reactions.count(), len(e.reactionItems()), len(e.parts.log.all()), events)
	}
}

func TestRemovingLeavesNoRowNoItemAndAStreamEventBRRUS91(t *testing.T) {
	e := newReactionEnv(t)
	c := e.checkIn(t, reactFriend)
	checkInItem := e.acts.rows[len(e.acts.rows)-1]
	e.react(t, reactOwner, c, models.ReactionFire)
	itemID := e.reactionItems()[0].ID
	s, err := e.uc.Remove(context.Background(), reactOwner, e.clubID, c.PublicID)
	if err != nil {
		t.Fatal(err)
	}
	if e.reactions.count() != 0 || len(e.reactionItems()) != 0 || s.Mine != "" || len(s.Groups) != 0 {
		t.Fatalf("rows=%d items=%d summary=%+v, want none", e.reactions.count(), len(e.reactionItems()), s)
	}
	ev, data := e.lastEvent(t)
	if ev.Type != models.StreamReactionDeleted || data["checkInId"] != c.PublicID || data["memberId"] != "u7" ||
		data["activityId"] != id(itemID) || data["checkInActivityId"] != id(checkInItem.ID) {
		t.Fatalf("event %s %v, want reaction.deleted of item %d", ev.Type, data, itemID)
	}
	// Taking back what is not there is not an error and says nothing.
	events := len(e.parts.log.all())
	if _, err := e.uc.Remove(context.Background(), reactOwner, e.clubID, c.PublicID); err != nil || len(e.parts.log.all()) != events {
		t.Fatalf("second remove: err %v, events %d (was %d), want none", err, len(e.parts.log.all()), events)
	}
}

func TestReactingAgainAfterRemovingMakesANewItemUS91(t *testing.T) {
	e := newReactionEnv(t)
	c := e.checkIn(t, reactFriend)
	e.react(t, reactOwner, c, models.ReactionFire)
	first := e.reactionItems()[0].ID
	if _, err := e.uc.Remove(context.Background(), reactOwner, e.clubID, c.PublicID); err != nil {
		t.Fatal(err)
	}
	e.react(t, reactOwner, c, models.ReactionFire)
	items := e.reactionItems()
	if len(items) != 1 || items[0].ID == first {
		t.Fatalf("items = %+v, want one new item, not %d again", items, first)
	}
}

func TestEmojiOutsideTheFiveIsRejectedAndTheHeartNeedsNoSelectorUS81AC2(t *testing.T) {
	e := newReactionEnv(t)
	c := e.checkIn(t, reactFriend)
	for _, bad := range []string{"", "😂", "👍", "🔥🔥", "fire", "❤️❤️", "\u00a0"} {
		_, err := e.uc.Set(context.Background(), reactOwner, e.clubID, c.PublicID, bad)
		wantCode(t, err, "REACTION_EMOJI_INVALID")
	}
	if e.reactions.count() != 0 || len(e.reactionItems()) != 0 {
		t.Fatalf("rows=%d items=%d, want none", e.reactions.count(), len(e.reactionItems()))
	}
	// ❤ without the emoji selector is the same heart.
	s := e.react(t, reactOwner, c, "❤")
	if s.Mine != models.ReactionHeart {
		t.Fatalf("mine = %q, want ❤️", s.Mine)
	}
	for _, ok := range models.ReactionEmojis {
		e.react(t, reactOwner, c, ok)
	}
	if e.reactions.count() != 1 {
		t.Fatalf("rows = %d, want 1 after trying all five", e.reactions.count())
	}
}

// --- own, old and left members' check-ins (US-8.1 AC4, AC5) --------------

func TestReactingToYourOwnCheckInMakesNoItemButTellsTheStreamUS81AC4(t *testing.T) {
	e := newReactionEnv(t)
	c := e.checkIn(t, reactFriend)
	checkInItem := e.acts.rows[len(e.acts.rows)-1]
	s := e.react(t, reactFriend, c, models.ReactionHeart)
	if e.reactions.count() != 1 || s.Mine != models.ReactionHeart || len(e.reactionItems()) != 0 {
		t.Fatalf("rows=%d items=%d summary=%+v, want a reaction and no item", e.reactions.count(), len(e.reactionItems()), s)
	}
	ev, data := e.lastEvent(t)
	if ev.Type != models.StreamReactionSet || data["checkInActivityId"] != id(checkInItem.ID) {
		t.Fatalf("event %s %v, want reaction.set with the check-in's item", ev.Type, data)
	}
	if _, has := data["activityId"]; has {
		t.Fatalf("event data %v has an activityId, want none for your own check-in", data)
	}
	// Changing and removing it make no item either.
	e.react(t, reactFriend, c, models.ReactionFire)
	if _, err := e.uc.Remove(context.Background(), reactFriend, e.clubID, c.PublicID); err != nil {
		t.Fatal(err)
	}
	if len(e.reactionItems()) != 0 || e.reactions.count() != 0 {
		t.Fatalf("items=%d rows=%d, want none", len(e.reactionItems()), e.reactions.count())
	}
	ev, data = e.lastEvent(t)
	if ev.Type != models.StreamReactionDeleted || data["checkInActivityId"] != id(checkInItem.ID) {
		t.Fatalf("event %s %v, want reaction.deleted with the check-in's item", ev.Type, data)
	}
}

func TestReactingToAnOldCheckInUS81AC5(t *testing.T) {
	e := newReactionEnv(t)
	old := &models.CheckIn{PublicID: utils.NewPublicID(), ClubID: e.clubDBID, UserID: reactFriend,
		CheckDate: time.Date(2026, 10, 25, 0, 0, 0, 0, time.UTC), CreatedAt: time.Date(2026, 10, 25, 1, 0, 0, 0, time.UTC)}
	if _, _, err := e.checkIns.CreateOnce(context.Background(), old); err != nil {
		t.Fatal(err)
	}
	e.react(t, reactOwner, old, models.ReactionMuscle)
	if e.reactions.count() != 1 || len(e.reactionItems()) != 1 {
		t.Fatalf("rows=%d items=%d, want a month-old check-in to take a reaction", e.reactions.count(), len(e.reactionItems()))
	}
}

func TestReactingToACheckInOfSomeoneWhoLeftUS81AC5BRM6(t *testing.T) {
	e := newReactionEnv(t)
	c := e.checkIn(t, reactFriend)
	e.leave(reactFriend)
	e.react(t, reactOwner, c, models.ReactionClap)
	items := e.reactionItems()
	if e.reactions.count() != 1 || len(items) != 1 {
		t.Fatalf("rows=%d items=%d, want the reaction to a leaver's check-in", e.reactions.count(), len(items))
	}
	got, err := e.activity.Get(context.Background(), reactOwner, e.clubID, id(items[0].ID))
	if err != nil || got.Item.Reaction == nil || got.Item.Reaction.OwnerName != "name8" || got.Item.Reaction.Emoji != models.ReactionClap {
		t.Fatalf("item %+v err %v, want the reaction to name8's check-in", got, err)
	}
}

// --- who can react (US-8.1, E12, BR-M6) ---------------------------------

func TestOnlyActiveMembersCanReactAndTheirReactionsStayWhenTheyLeaveBRM6(t *testing.T) {
	e := newReactionEnv(t)
	c := e.checkIn(t, reactFriend)
	ctx := context.Background()
	// Not a member at all.
	_, err := e.uc.Set(ctx, 99, e.clubID, c.PublicID, models.ReactionFire)
	wantCode(t, err, "CLUB_NOT_FOUND")
	_, err = e.uc.Remove(ctx, 99, e.clubID, c.PublicID)
	wantCode(t, err, "CLUB_NOT_FOUND")
	// A member who reacted and then left: their reaction stays, they can't change it.
	e.react(t, reactThird, c, models.ReactionFire)
	e.leave(reactThird)
	_, err = e.uc.Set(ctx, reactThird, e.clubID, c.PublicID, models.ReactionClap)
	wantCode(t, err, "CLUB_NOT_FOUND")
	_, err = e.uc.Remove(ctx, reactThird, e.clubID, c.PublicID)
	wantCode(t, err, "CLUB_NOT_FOUND")
	if e.reactions.count() != 1 || e.reactions.rows[0].Emoji != models.ReactionFire {
		t.Fatalf("rows = %+v, want the leaver's 🔥 kept as it was", e.reactions.rows)
	}
}

func TestACheckInOfAnotherClubOrNoneIsNotFoundE12(t *testing.T) {
	e := newReactionEnv(t)
	// Another club of user 8 with its own check-in; user 7 is not in it.
	events := len(e.parts.log.all())
	other, err := e.ce.uc.Create(context.Background(), reactFriend, validClub())
	if err != nil {
		t.Fatal(err)
	}
	foreign := &models.CheckIn{PublicID: utils.NewPublicID(), ClubID: other.Club.ID, UserID: reactFriend,
		CheckDate: time.Date(2026, 11, 25, 0, 0, 0, 0, time.UTC), CreatedAt: e.ce.clock.Now()}
	if _, _, err := e.checkIns.CreateOnce(context.Background(), foreign); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	// Through a club the user is in, the other club's check-in does not exist.
	_, err = e.uc.Set(ctx, reactOwner, e.clubID, foreign.PublicID, models.ReactionFire)
	wantCode(t, err, "CHECKIN_NOT_FOUND")
	_, err = e.uc.Remove(ctx, reactOwner, e.clubID, foreign.PublicID)
	wantCode(t, err, "CHECKIN_NOT_FOUND")
	// Through the other club the user is not in: no club at all.
	_, err = e.uc.Set(ctx, reactOwner, other.Club.PublicID, foreign.PublicID, models.ReactionFire)
	wantCode(t, err, "CLUB_NOT_FOUND")
	// Nothing by that id.
	_, err = e.uc.Set(ctx, reactOwner, e.clubID, utils.NewPublicID(), models.ReactionFire)
	wantCode(t, err, "CHECKIN_NOT_FOUND")
	if e.reactions.count() != 0 || len(e.parts.log.all()) != events {
		t.Fatalf("rows=%d events=%d (was %d), want none and no event", e.reactions.count(), len(e.parts.log.all()), events)
	}
}

// leaves between the membership check and the lock: nothing is written (BR-M6).
type leavesMeanwhile struct {
	repository.ClubRepository
	after func()
}

func (l leavesMeanwhile) MemberClubID(ctx context.Context, publicID string, userID uint) (uint, error) {
	id, err := l.ClubRepository.MemberClubID(ctx, publicID, userID)
	if err == nil && l.after != nil {
		l.after()
	}
	return id, err
}

func TestLeavingWhileTheReactionWaitsForTheLockWritesNothingBRM6(t *testing.T) {
	e := newReactionEnv(t)
	c := e.checkIn(t, reactFriend)
	events := len(e.parts.log.all())
	e.build(t, leavesMeanwhile{ClubRepository: e.ce.clubs, after: func() {
		e.leave(reactThird)
	}}, e.checkIns)
	_, err := e.uc.Set(context.Background(), reactThird, e.clubID, c.PublicID, models.ReactionFire)
	wantCode(t, err, "CLUB_NOT_FOUND")
	if e.reactions.count() != 0 || len(e.reactionItems()) != 0 || len(e.parts.log.all()) != events {
		t.Fatalf("rows=%d items=%d events=%d (was %d), want nothing written", e.reactions.count(), len(e.reactionItems()), len(e.parts.log.all()), events)
	}
}

func TestCancellingTheCheckInWhileTheReactionWaitsWritesNothingE10(t *testing.T) {
	e := newReactionEnv(t)
	c := e.checkIn(t, reactFriend)
	events := len(e.parts.log.all())
	e.build(t, e.ce.clubs, &onceCancelled{CheckInRepository: e.checkIns, after: func() {
		if err := e.checkIns.Delete(context.Background(), c, e.ce.clock.Now()); err != nil {
			t.Error(err)
		}
	}})
	_, err := e.uc.Set(context.Background(), reactOwner, e.clubID, c.PublicID, models.ReactionFire)
	wantCode(t, err, "CHECKIN_NOT_FOUND")
	if e.reactions.count() != 0 || len(e.reactionItems()) != 0 || len(e.parts.log.all()) != events {
		t.Fatalf("rows=%d items=%d events=%d (was %d), want nothing written", e.reactions.count(), len(e.reactionItems()), len(e.parts.log.all()), events)
	}
}

// onceCancelled runs after once, right after the first lookup succeeds: the
// check-in is cancelled while the reaction waits for the club's lock.
type onceCancelled struct {
	repository.CheckInRepository
	after func()
	done  bool
}

func (o *onceCancelled) FindInClub(ctx context.Context, clubID uint, publicID string) (*models.CheckIn, error) {
	ci, err := o.CheckInRepository.FindInClub(ctx, clubID, publicID)
	if err == nil && !o.done {
		o.done = true
		o.after()
	}
	return ci, err
}

// --- the feed shows them (US-8.1 AC6, US-9.1) ---------------------------

func TestTheFeedShowsReactionsPerEmojiWithWhoAndMineUS81AC6(t *testing.T) {
	e := newReactionEnv(t)
	c := e.checkIn(t, reactFriend)
	e.react(t, reactOwner, c, models.ReactionFire)
	e.react(t, reactThird, c, models.ReactionFire)
	e.react(t, reactFriend, c, models.ReactionClap)
	ctx := context.Background()

	page, err := e.activity.List(ctx, reactOwner, e.clubID, "")
	if err != nil {
		t.Fatal(err)
	}
	var view *usecase.ActivityView
	for i := range page.Items {
		if page.Items[i].Item.Activity.Type == models.ActivityCheckIn {
			view = &page.Items[i]
		}
	}
	if view == nil {
		t.Fatal("no check-in item in the feed")
	}
	r := view.Reactions
	if r.Mine != models.ReactionFire || len(r.Groups) != 2 ||
		r.Groups[0].Emoji != models.ReactionFire || len(r.Groups[0].Members) != 2 ||
		r.Groups[0].Members[0].DisplayName != "name7" || !r.Groups[0].Members[0].IsMe ||
		r.Groups[0].Members[1].DisplayName != "name9" || r.Groups[0].Members[1].IsMe ||
		r.Groups[1].Emoji != models.ReactionClap || len(r.Groups[1].Members) != 1 {
		t.Fatalf("reactions = %+v, want 🔥 by name7 (me) and name9, 👏 by name8, mine 🔥", r)
	}
	// Someone else sees their own as mine.
	other, err := e.activity.Get(ctx, reactThird, e.clubID, id(view.Item.Activity.ID))
	if err != nil || other.Reactions.Mine != models.ReactionFire || other.Reactions.Groups[0].Members[1].DisplayName != "name9" || !other.Reactions.Groups[0].Members[1].IsMe {
		t.Fatalf("seen by 9: %+v err %v", other, err)
	}
	// Reaction items say who reacted to whose check-in with which emoji.
	var reactionViews int
	for _, v := range page.Items {
		if v.Item.Activity.Type != models.ActivityReaction {
			continue
		}
		reactionViews++
		if v.Item.Reaction == nil || v.Item.Reaction.OwnerName != "name8" || v.Item.Reaction.Emoji != models.ReactionFire ||
			v.Item.Reaction.CheckInPublicID != c.PublicID || len(v.Reactions.Groups) != 0 {
			t.Fatalf("reaction view = %+v", v)
		}
	}
	// 7 and 9 reacted to 8's check-in; 8's own reaction makes no item.
	if reactionViews != 2 {
		t.Fatalf("reaction items = %d, want 2", reactionViews)
	}
}
