//go:build integration

package repository_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"tiny-habit-club/api/internal/repository"
	"tiny-habit-club/api/models"
	"tiny-habit-club/api/shared/utils"
)

func TestDeleteClubRemovesEveryRowOfTheClubOnlyUS53(t *testing.T) {
	db := openMigratedDB(t)
	users := repository.NewUserRepository(db)
	clubs := repository.NewClubRepository(db)
	checkIns := repository.NewCheckInRepository(db)
	files := repository.NewFileRepository(db)
	members := repository.NewMembershipRepository(db)
	ctx := context.Background()
	owner := newUser("delete-o-" + utils.NewPublicID() + "@x.com")
	friend := newUser("delete-f-" + utils.NewPublicID() + "@x.com")
	for _, u := range []*models.User{owner, friend} {
		if err := users.Create(ctx, u); err != nil {
			t.Fatal(err)
		}
	}
	t.Cleanup(func() {
		db.Exec("DELETE FROM clubs WHERE owner_id = ?", owner.ID)
		db.Delete(&models.User{}, []uint{owner.ID, friend.ID})
	})

	day := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	at := time.Date(2026, 11, 2, 3, 0, 0, 0, time.UTC)
	doomed, g := newClub(owner.ID, day)
	if err := clubs.CreateForOwner(ctx, doomed, g, at, 20); err != nil {
		t.Fatal(err)
	}
	kept, kg := newClub(owner.ID, day)
	if err := clubs.CreateForOwner(ctx, kept, kg, at, 20); err != nil {
		t.Fatal(err)
	}
	for _, c := range []*models.Club{doomed, kept} {
		if err := clubs.Join(ctx, c.ID, friend.ID, c.InviteToken, at, 30, 20); err != nil {
			t.Fatal(err)
		}
	}
	pending := &models.ClubGoal{GoalType: models.GoalWeekly, Target: 5, EffectiveFrom: day.AddDate(0, 0, 7), CreatedAt: at}
	if err := clubs.ReplacePendingGoal(ctx, doomed.ID, day, pending); err != nil {
		t.Fatal(err)
	}

	photo := func(owner uint) *models.File {
		f := &models.File{PublicID: utils.NewPublicID(), OwnerID: owner, Purpose: models.FilePurposeCheckIn,
			StorageKey: "checkins/" + utils.NewPublicID() + ".jpg", ContentType: "image/jpeg", SizeBytes: 10, Width: 1, Height: 1, CreatedAt: at}
		if err := files.Create(ctx, f); err != nil {
			t.Fatal(err)
		}
		return f
	}
	checkIn := func(clubID, userID uint, f *models.File) {
		ci := &models.CheckIn{PublicID: utils.NewPublicID(), ClubID: clubID, UserID: userID, CheckDate: day, CreatedAt: at}
		if f != nil {
			ci.FileID = &f.ID
		}
		if _, _, err := checkIns.CreateOnce(ctx, ci); err != nil {
			t.Fatal(err)
		}
	}
	ownersPhoto, friendsPhoto, keptPhoto, unused := photo(owner.ID), photo(friend.ID), photo(owner.ID), photo(owner.ID)
	checkIn(doomed.ID, owner.ID, ownersPhoto)
	checkIn(doomed.ID, friend.ID, friendsPhoto)
	checkIn(kept.ID, owner.ID, keptPhoto)
	checkIn(kept.ID, friend.ID, nil)
	// Stream replay log rows of both clubs (task 020) and feed items (task 021).
	streamLog := repository.NewClubStreamEventRepository(db)
	feed := repository.NewActivityRepository(db)
	for _, c := range []*models.Club{doomed, kept} {
		if _, err := streamLog.Append(ctx, c.ID, models.StreamCheckInCreated, []byte(`{}`), at); err != nil {
			t.Fatal(err)
		}
		ci, err := checkIns.FindOnDate(ctx, c.ID, owner.ID, day)
		if err != nil {
			t.Fatal(err)
		}
		if err := feed.Create(ctx, &models.Activity{ClubID: c.ID, ActorID: owner.ID, Type: models.ActivityCheckIn, CheckInID: &ci.ID, CreatedAt: at}); err != nil {
			t.Fatal(err)
		}
	}

	// Reactions with their feed items (task 023): the friend reacted to the owner's check-in.
	reactions := repository.NewReactionRepository(db)
	for _, c := range []*models.Club{doomed, kept} {
		ci, err := checkIns.FindOnDate(ctx, c.ID, owner.ID, day)
		if err != nil {
			t.Fatal(err)
		}
		r := &models.Reaction{CheckInID: ci.ID, UserID: friend.ID, Emoji: models.ReactionFire, CreatedAt: at, UpdatedAt: at}
		if err := reactions.Upsert(ctx, r); err != nil {
			t.Fatal(err)
		}
		if err := feed.Create(ctx, &models.Activity{ClubID: c.ID, ActorID: friend.ID, Type: models.ActivityReaction,
			CheckInID: &ci.ID, ReactionID: &r.ID, CreatedAt: at}); err != nil {
			t.Fatal(err)
		}
	}

	// A chat message in each club (task 040).
	chat := repository.NewChatRepository(db)
	for _, c := range []*models.Club{doomed, kept} {
		if err := chat.Append(ctx, &models.ChatMessage{ClubID: c.ID, UserID: friend.ID,
			ClientMsgID: utils.NewPublicID(), Body: "สวัสดี", CreatedAt: at}); err != nil {
			t.Fatal(err)
		}
	}

	photoKeys := []string{ownersPhoto.StorageKey, friendsPhoto.StorageKey}
	t.Cleanup(func() { db.Gorm().Exec("DELETE FROM storage_deletions WHERE storage_key IN ?", photoKeys) })

	// A rolled back delete queues nothing (task 032: same transaction).
	errRollback := errors.New("rollback")
	if err := db.InTx(ctx, func(ctx context.Context) error {
		if err := members.DeleteClub(ctx, doomed.ID, at); err != nil {
			return err
		}
		return errRollback
	}); !errors.Is(err, errRollback) {
		t.Fatalf("rolled back delete = %v", err)
	}
	outbox := repository.NewStorageDeletionRepository(db)
	if rows, _ := outbox.Pending(ctx, photoKeys); len(rows) != 0 {
		t.Fatalf("outbox rows after a rollback: %+v", rows)
	}

	if err := members.DeleteClub(ctx, doomed.ID, at); err != nil {
		t.Fatal(err)
	}
	rows, err := outbox.Pending(ctx, photoKeys)
	if err != nil || len(rows) != 2 || rows[0].Reason != models.DeletionClubDeleted || !rows[0].NextAttemptAt.Equal(at) {
		t.Fatalf("outbox = %+v (%v), want both photos of the deleted club queued (E21)", rows, err)
	}
	count := func(table, where string, args ...any) int64 {
		var n int64
		db.Gorm().Table(table).Where(where, args...).Count(&n)
		return n
	}
	for table, n := range map[string]int64{
		"clubs":              count("clubs", "id = ?", doomed.ID),
		"club_members":       count("club_members", "club_id = ?", doomed.ID),
		"club_goals":         count("club_goals", "club_id = ?", doomed.ID),
		"check_ins":          count("check_ins", "club_id = ?", doomed.ID),
		"files":              count("files", "id IN ?", []uint{ownersPhoto.ID, friendsPhoto.ID}),
		"club_stream_events": count("club_stream_events", "club_id = ?", doomed.ID),
		"activities":         count("activities", "club_id = ?", doomed.ID),
		"reactions":          count("reactions", "check_in_id IN (SELECT id FROM check_ins WHERE club_id = ?)", doomed.ID),
		"chat_messages":      count("chat_messages", "club_id = ?", doomed.ID),
	} {
		if n != 0 {
			t.Errorf("%d rows left in %s", n, table)
		}
	}
	// The other club and an upload no check-in uses are not touched.
	if count("club_members", "club_id = ?", kept.ID) != 2 || count("check_ins", "club_id = ?", kept.ID) != 2 ||
		count("files", "id IN ?", []uint{keptPhoto.ID, unused.ID}) != 2 ||
		count("club_stream_events", "club_id = ?", kept.ID) != 1 || count("activities", "club_id = ?", kept.ID) != 2 ||
		count("reactions", "check_in_id IN (SELECT id FROM check_ins WHERE club_id = ?)", kept.ID) != 1 ||
		count("chat_messages", "club_id = ?", kept.ID) != 1 {
		t.Fatal("deleted rows of another club or an unused upload")
	}

	if err := members.DeleteClub(ctx, doomed.ID, at); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("second delete = %v, want ErrNotFound", err)
	}

	// A write that waited on the club row while it was deleted fails on the
	// club_id foreign key: the caller learns the club is gone, not a 500.
	late := &models.CheckIn{PublicID: utils.NewPublicID(), ClubID: doomed.ID, UserID: friend.ID, CheckDate: day.AddDate(0, 0, 1), CreatedAt: at}
	if _, _, err := checkIns.CreateOnce(ctx, late); !errors.Is(err, repository.ErrClubGone) {
		t.Fatalf("check-in into a deleted club = %v, want ErrClubGone", err)
	}
	goal := &models.ClubGoal{GoalType: models.GoalWeekly, Target: 4, EffectiveFrom: day.AddDate(0, 0, 14), CreatedAt: at}
	if err := clubs.ReplacePendingGoal(ctx, doomed.ID, day, goal); !errors.Is(err, repository.ErrClubGone) {
		t.Fatalf("pending goal for a deleted club = %v, want ErrClubGone", err)
	}
	// A photo whose files row was swept meanwhile is not a 500 either.
	swept := &models.CheckIn{PublicID: utils.NewPublicID(), ClubID: kept.ID, UserID: friend.ID, CheckDate: day.AddDate(0, 0, 2), CreatedAt: at}
	missingFile := uint(1 << 40)
	swept.FileID = &missingFile
	if _, _, err := checkIns.CreateOnce(ctx, swept); !errors.Is(err, repository.ErrFileGone) {
		t.Fatalf("check-in with a deleted file row = %v, want ErrFileGone", err)
	}
	// Any other foreign-key violation is not mistaken for it.
	stranger := &models.CheckIn{PublicID: utils.NewPublicID(), ClubID: kept.ID, UserID: 1 << 40, CheckDate: day, CreatedAt: at}
	if _, _, err := checkIns.CreateOnce(ctx, stranger); err == nil || errors.Is(err, repository.ErrClubGone) {
		t.Fatalf("check-in by a missing user = %v, want a plain error", err)
	}
}
