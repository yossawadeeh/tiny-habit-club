//go:build integration

package repository_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"gorm.io/gorm"

	"tiny-habit-club/api/internal/repo"
	"tiny-habit-club/api/internal/repository"
	"tiny-habit-club/api/models"
	"tiny-habit-club/api/shared/utils"
)

func newClub(ownerID uint, day time.Time) (*models.Club, *models.ClubGoal) {
	now := time.Now()
	return &models.Club{PublicID: utils.NewPublicID(), Name: "c", Emoji: "🌱", OwnerID: ownerID, InviteToken: utils.NewPublicID(), StartDate: day, CreatedAt: now, UpdatedAt: now},
		&models.ClubGoal{GoalType: models.GoalWeekly, Target: 3, EffectiveFrom: day, CreatedAt: now}
}

func TestClubCreateListAndGoalSelection(t *testing.T) {
	db := openMigratedDB(t)
	users := repository.NewUserRepository(db)
	clubs := repository.NewClubRepository(db)
	ctx := context.Background()
	u := newUser("club-" + utils.NewPublicID() + "@x.com")
	if err := users.Create(ctx, u); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		db.Exec("DELETE FROM clubs WHERE owner_id = ?", u.ID)
		db.Delete(&models.User{}, u.ID)
	})

	day := time.Date(2026, 11, 25, 0, 0, 0, 0, time.UTC)
	c, g := newClub(u.ID, day)
	if err := clubs.CreateForOwner(ctx, c, g, time.Now(), 20); err != nil {
		t.Fatal(err)
	}
	// a pending goal starting Sunday 29 Nov
	if err := db.Create(&models.ClubGoal{ClubID: c.ID, GoalType: models.GoalDaily, Target: 1, EffectiveFrom: day.AddDate(0, 0, 4), CreatedAt: time.Now()}).Error; err != nil {
		t.Fatal(err)
	}

	list, err := clubs.ListForUser(ctx, u.ID, day)
	if err != nil || len(list) != 1 {
		t.Fatalf("list = %v %v", list, err)
	}
	s := list[0]
	if s.Role != models.RoleOwner || s.MemberCount != 1 || s.Goal.GoalType != models.GoalWeekly {
		t.Fatalf("summary = %+v", s)
	}
	if s.PendingGoal == nil || s.PendingGoal.GoalType != models.GoalDaily {
		t.Fatalf("pending goal = %+v", s.PendingGoal)
	}
	onSunday, err := clubs.FindForMember(ctx, c.PublicID, u.ID, day.AddDate(0, 0, 4))
	if err != nil || onSunday.Goal.GoalType != models.GoalDaily || onSunday.PendingGoal != nil {
		t.Fatalf("on Sunday the new goal is in force: %+v %v", onSunday, err)
	}
	if _, err := clubs.FindForMember(ctx, c.PublicID, u.ID+999999, day); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("non-member: %v", err)
	}
}

func TestClubLimitHoldsUnderConcurrentCreates(t *testing.T) {
	db := openMigratedDB(t)
	users := repository.NewUserRepository(db)
	clubs := repository.NewClubRepository(db)
	ctx := context.Background()
	u := newUser("race-" + utils.NewPublicID() + "@x.com")
	if err := users.Create(ctx, u); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		db.Exec("DELETE FROM clubs WHERE owner_id = ?", u.ID)
		db.Delete(&models.User{}, u.ID)
	})
	day := time.Date(2026, 11, 25, 0, 0, 0, 0, time.UTC)

	const limit, attempts = 3, 8
	var wg sync.WaitGroup
	errs := make(chan error, attempts)
	for i := 0; i < attempts; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c, g := newClub(u.ID, day)
			errs <- clubs.CreateForOwner(ctx, c, g, time.Now(), limit)
		}()
	}
	wg.Wait()
	close(errs)
	ok, limited := 0, 0
	for err := range errs {
		switch {
		case err == nil:
			ok++
		case errors.Is(err, repository.ErrMembershipLimit):
			limited++
		default:
			t.Fatalf("unexpected: %v", err)
		}
	}
	if ok != limit || limited != attempts-limit {
		t.Fatalf("ok=%d limited=%d, want %d and %d", ok, limited, limit, attempts-limit)
	}
}

func TestReplacePendingGoalKeepsHistoryAndOnlyOnePending(t *testing.T) {
	db := openMigratedDB(t)
	users := repository.NewUserRepository(db)
	clubs := repository.NewClubRepository(db)
	ctx := context.Background()
	u := newUser("goal-" + utils.NewPublicID() + "@x.com")
	if err := users.Create(ctx, u); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		db.Exec("DELETE FROM clubs WHERE owner_id = ?", u.ID)
		db.Delete(&models.User{}, u.ID)
	})
	today := time.Date(2026, 11, 25, 0, 0, 0, 0, time.UTC)
	c, g := newClub(u.ID, today.AddDate(0, 0, -10))
	if err := clubs.CreateForOwner(ctx, c, g, time.Now(), 20); err != nil {
		t.Fatal(err)
	}
	sunday := today.AddDate(0, 0, 4)
	for _, target := range []int{5, 6} {
		pg := &models.ClubGoal{GoalType: models.GoalWeekly, Target: target, EffectiveFrom: sunday, CreatedAt: time.Now()}
		if err := clubs.ReplacePendingGoal(ctx, c.ID, today, pg); err != nil {
			t.Fatalf("replace with %d: %v", target, err)
		}
	}
	var goals []models.ClubGoal
	db.Where("club_id = ?", c.ID).Order("effective_from").Find(&goals)
	if len(goals) != 2 || goals[0].Target != 3 || goals[1].Target != 6 {
		t.Fatalf("goals = %+v, want original + one pending (6)", goals)
	}
	if err := clubs.ReplacePendingGoal(ctx, c.ID, today, nil); err != nil {
		t.Fatal(err)
	}
	var n int64
	db.Model(&models.ClubGoal{}).Where("club_id = ?", c.ID).Count(&n)
	if n != 1 {
		t.Fatalf("after cancel %d goals, want 1 (history kept, pending removed)", n)
	}
}

func TestConcurrentJoinsNeverExceedTheMemberLimit(t *testing.T) {
	db := openMigratedDB(t)
	users := repository.NewUserRepository(db)
	clubs := repository.NewClubRepository(db)
	ctx := context.Background()
	mk := func(prefix string) *models.User {
		u := newUser(prefix + utils.NewPublicID() + "@x.com")
		if err := users.Create(ctx, u); err != nil {
			t.Fatal(err)
		}
		return u
	}
	owner := mk("own-")
	var joiners []*models.User
	for i := 0; i < 6; i++ {
		joiners = append(joiners, mk("join-"))
	}
	t.Cleanup(func() {
		db.Exec("DELETE FROM clubs WHERE owner_id = ?", owner.ID)
		db.Delete(&models.User{}, owner.ID)
		for _, u := range joiners {
			db.Delete(&models.User{}, u.ID)
		}
	})
	day := time.Date(2026, 11, 25, 0, 0, 0, 0, time.UTC)
	c, g := newClub(owner.ID, day)
	c.InviteToken = utils.NewPublicID()
	if err := clubs.CreateForOwner(ctx, c, g, time.Now(), 20); err != nil {
		t.Fatal(err)
	}

	const maxMembers = 2 // owner + exactly 1 slot left
	var wg sync.WaitGroup
	errs := make(chan error, len(joiners))
	for _, u := range joiners {
		wg.Add(1)
		go func(id uint) {
			defer wg.Done()
			errs <- clubs.Join(ctx, c.ID, id, c.InviteToken, time.Now(), maxMembers, 20)
		}(u.ID)
	}
	wg.Wait()
	close(errs)
	ok, full := 0, 0
	for err := range errs {
		switch {
		case err == nil:
			ok++
		case errors.Is(err, repository.ErrClubFull):
			full++
		default:
			t.Fatalf("unexpected: %v", err)
		}
	}
	if ok != 1 || full != len(joiners)-1 {
		t.Fatalf("ok=%d full=%d: only one may take the last slot (US-4.3 AC8)", ok, full)
	}
	var n int64
	db.Model(&models.ClubMember{}).Where("club_id = ? AND left_at IS NULL", c.ID).Count(&n)
	if n != maxMembers {
		t.Fatalf("members = %d, want %d", n, maxMembers)
	}
}

func TestInviteTokenLookupAndReset(t *testing.T) {
	db := openMigratedDB(t)
	users := repository.NewUserRepository(db)
	clubs := repository.NewClubRepository(db)
	ctx := context.Background()
	u := newUser("inv-" + utils.NewPublicID() + "@x.com")
	if err := users.Create(ctx, u); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		db.Exec("DELETE FROM clubs WHERE owner_id = ?", u.ID)
		db.Delete(&models.User{}, u.ID)
	})
	day := time.Date(2026, 11, 25, 0, 0, 0, 0, time.UTC)
	c, g := newClub(u.ID, day)
	c.InviteToken = "tok-" + utils.NewPublicID()
	if err := clubs.CreateForOwner(ctx, c, g, time.Now(), 20); err != nil {
		t.Fatal(err)
	}
	if s, err := clubs.FindByInviteToken(ctx, c.InviteToken, day); err != nil || s.Club.ID != c.ID || s.MemberCount != 1 {
		t.Fatalf("lookup: %+v %v", s, err)
	}
	if err := clubs.SetInviteToken(ctx, c.ID, "new-"+c.InviteToken, time.Now()); err != nil {
		t.Fatal(err)
	}
	if _, err := clubs.FindByInviteToken(ctx, c.InviteToken, day); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("old token still works: %v", err)
	}
}

// joinRace is an owner's club plus a friend who is not in it yet.
type joinRace struct {
	db     *repo.DB
	clubs  repository.ClubRepository
	club   *models.Club
	friend *models.User
}

func newJoinRace(t *testing.T) joinRace {
	t.Helper()
	db := openMigratedDB(t)
	users := repository.NewUserRepository(db)
	ctx := context.Background()
	owner := newUser("own-" + utils.NewPublicID() + "@x.com")
	friend := newUser("join-" + utils.NewPublicID() + "@x.com")
	for _, u := range []*models.User{owner, friend} {
		if err := users.Create(ctx, u); err != nil {
			t.Fatal(err)
		}
	}
	t.Cleanup(func() {
		db.Exec("DELETE FROM clubs WHERE owner_id = ?", owner.ID)
		db.Delete(&models.User{}, []uint{owner.ID, friend.ID})
	})
	r := joinRace{db: db, clubs: repository.NewClubRepository(db), friend: friend}
	c, g := newClub(owner.ID, time.Date(2026, 11, 25, 0, 0, 0, 0, time.UTC))
	if err := r.clubs.CreateForOwner(ctx, c, g, time.Now(), 20); err != nil {
		t.Fatal(err)
	}
	r.club = c
	return r
}

// begin opens a transaction that is rolled back at the end of the test if it
// was not committed, so a failed test never leaves a lock behind.
func (r joinRace) begin(t *testing.T) *gorm.DB {
	t.Helper()
	tx := r.db.Begin()
	if tx.Error != nil {
		t.Fatal(tx.Error)
	}
	t.Cleanup(func() { tx.Rollback() })
	return tx
}

func (r joinRace) join(token string) <-chan error {
	done := make(chan error, 1)
	go func() {
		done <- r.clubs.Join(context.Background(), r.club.ID, r.friend.ID, token, time.Now(), 30, 20)
	}()
	return done
}

func (r joinRace) activeRows(t *testing.T) int64 {
	t.Helper()
	var n int64
	if err := r.db.Model(&models.ClubMember{}).
		Where("club_id = ? AND user_id = ? AND left_at IS NULL", r.club.ID, r.friend.ID).Count(&n).Error; err != nil {
		t.Fatal(err)
	}
	return n
}

func backendPID(t *testing.T, tx *gorm.DB) int {
	t.Helper()
	var pid int
	if err := tx.Raw("SELECT pg_backend_pid()").Scan(&pid).Error; err != nil {
		t.Fatal(err)
	}
	return pid
}

// waitBlockedBy polls pg_stat_activity until some backend is waiting on a lock
// that the backend holder holds, and returns that backend's pid. This proves
// the other side really is blocked rather than just slow.
func waitBlockedBy(t *testing.T, db *repo.DB, holder int) int {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		var pids []int
		if err := db.Raw(`SELECT pid FROM pg_stat_activity
			WHERE wait_event_type = 'Lock' AND ?::int = ANY(pg_blocking_pids(pid))`, holder).Scan(&pids).Error; err != nil {
			t.Fatal(err)
		}
		if len(pids) > 0 {
			return pids[0]
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("nothing got blocked on a lock held by backend %d", holder)
	return 0
}

// result waits for a call that was blocked to finish, failing fast on a hang.
func result(t *testing.T, done <-chan error, what string) error {
	t.Helper()
	select {
	case err := <-done:
		return err
	case <-time.After(5 * time.Second):
		t.Fatalf("%s still blocked 5s after the lock was released", what)
		return nil
	}
}

// A Join that started with the old link must not succeed once a reset that
// was holding the club row commits (US-4.2 AC1, US-5.2 AC4).
func TestJoinWaitingOnAResetFailsWithTheOldToken(t *testing.T) {
	r := newJoinRace(t)
	ctx := context.Background()
	oldToken := r.club.InviteToken

	// wrong token: not found, nothing joined
	if err := r.clubs.Join(ctx, r.club.ID, r.friend.ID, "nope", time.Now(), 30, 20); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("wrong token err = %v, want ErrNotFound", err)
	}

	reset := r.begin(t)
	if err := reset.Exec("UPDATE clubs SET invite_token = ? WHERE id = ?", utils.NewPublicID(), r.club.ID).Error; err != nil {
		t.Fatal(err)
	}
	done := r.join(oldToken)
	waitBlockedBy(t, r.db, backendPID(t, reset))
	if err := reset.Commit().Error; err != nil {
		t.Fatal(err)
	}
	if err := result(t, done, "join"); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("join with the reset token err = %v, want ErrNotFound", err)
	}
	var n int64
	r.db.Model(&models.ClubMember{}).Where("club_id = ? AND user_id = ?", r.club.ID, r.friend.ID).Count(&n)
	if n != 0 {
		t.Fatalf("friend joined with a reset link (%d rows)", n)
	}
}

// Remove member with "reset the link" (US-5.2 AC4) while the removed member
// joins again with the old link: whichever takes the club row first, the
// member must end up out of the club.
func TestRemovedMemberCannotRejoinWithTheOldLinkDuringRemove(t *testing.T) {
	newMember := func(t *testing.T) joinRace {
		r := newJoinRace(t)
		if err := r.clubs.Join(context.Background(), r.club.ID, r.friend.ID, r.club.InviteToken, time.Now(), 30, 20); err != nil {
			t.Fatal(err)
		}
		return r
	}
	wantJoinRefused := func(t *testing.T, err error) {
		t.Helper()
		if !errors.Is(err, repository.ErrNotFound) && !errors.Is(err, repository.ErrAlreadyMember) {
			t.Fatalf("join with the old link err = %v, want ErrNotFound or ErrAlreadyMember", err)
		}
	}

	t.Run("remove holds the club row first", func(t *testing.T) {
		r := newMember(t)
		oldToken := r.club.InviteToken
		now := time.Now()
		// the statements of membershipRepository.Remove, held open
		rm := r.begin(t)
		res := rm.Exec("UPDATE club_members SET left_at = ? WHERE club_id = ? AND user_id = ? AND left_at IS NULL AND role = ?",
			now, r.club.ID, r.friend.ID, models.RoleMember)
		if res.Error != nil || res.RowsAffected != 1 {
			t.Fatalf("leave: %v rows=%d", res.Error, res.RowsAffected)
		}
		if err := rm.Exec("UPDATE clubs SET invite_token = ?, updated_at = ? WHERE id = ?", utils.NewPublicID(), now, r.club.ID).Error; err != nil {
			t.Fatal(err)
		}
		done := r.join(oldToken)
		waitBlockedBy(t, r.db, backendPID(t, rm))
		if err := rm.Commit().Error; err != nil {
			t.Fatal(err)
		}
		wantJoinRefused(t, result(t, done, "join"))
		if n := r.activeRows(t); n != 0 {
			t.Fatalf("removed member is still active (%d rows)", n)
		}
	})

	t.Run("join holds the club row first", func(t *testing.T) {
		r := newMember(t)
		oldToken := r.club.InviteToken
		newToken := utils.NewPublicID()
		// Join locks the club row and then the user row: holding the user row
		// parks Join right after it has taken the club row.
		hold := r.begin(t)
		if err := hold.Exec("SELECT id FROM users WHERE id = ? FOR UPDATE", r.friend.ID).Error; err != nil {
			t.Fatal(err)
		}
		joined := r.join(oldToken)
		joinPID := waitBlockedBy(t, r.db, backendPID(t, hold))

		removed := make(chan error, 1)
		go func() {
			removed <- repository.NewMembershipRepository(r.db).Remove(context.Background(), r.club.ID, r.friend.ID, time.Now(), newToken)
		}()
		waitBlockedBy(t, r.db, joinPID) // Remove waits for the club row Join holds
		if err := hold.Commit().Error; err != nil {
			t.Fatal(err)
		}
		wantJoinRefused(t, result(t, joined, "join"))
		if err := result(t, removed, "remove"); err != nil {
			t.Fatalf("remove: %v", err)
		}
		if n := r.activeRows(t); n != 0 {
			t.Fatalf("removed member is still active (%d rows)", n)
		}
		var token string
		r.db.Model(&models.Club{}).Select("invite_token").Where("id = ?", r.club.ID).Scan(&token)
		if token != newToken {
			t.Fatalf("invite token = %q, want the reset one", token)
		}
	})
}

// The batched Home list (task 029) gives every club exactly what the single
// club summary gives: member count, goal in force, pending goal, my check-in.
func TestListForUserMatchesFindForMember(t *testing.T) {
	db := openMigratedDB(t)
	users := repository.NewUserRepository(db)
	clubs := repository.NewClubRepository(db)
	checkIns := repository.NewCheckInRepository(db)
	ctx := context.Background()
	me := newUser("batch-" + utils.NewPublicID() + "@x.com")
	friend := newUser("batch-f-" + utils.NewPublicID() + "@x.com")
	for _, u := range []*models.User{me, friend} {
		if err := users.Create(ctx, u); err != nil {
			t.Fatal(err)
		}
	}
	t.Cleanup(func() {
		db.Exec("DELETE FROM clubs WHERE owner_id IN ?", []uint{me.ID, friend.ID})
		db.Delete(&models.User{}, []uint{me.ID, friend.ID})
	})
	day := time.Date(2026, 11, 25, 0, 0, 0, 0, time.UTC)
	var mine []*models.Club
	for i := 0; i < 3; i++ {
		c, g := newClub(me.ID, day.AddDate(0, 0, -i))
		g.EffectiveFrom = day.AddDate(0, 0, -i)
		if err := clubs.CreateForOwner(ctx, c, g, time.Now(), 20); err != nil {
			t.Fatal(err)
		}
		mine = append(mine, c)
	}
	// club 0: a friend and a pending goal · club 1: my check-in today · club 2: an older goal replaced
	if err := db.Gorm().Create(&models.ClubMember{ClubID: mine[0].ID, UserID: friend.ID, Role: models.RoleMember, JoinedAt: time.Now()}).Error; err != nil {
		t.Fatal(err)
	}
	if err := clubs.ReplacePendingGoal(ctx, mine[0].ID, day, &models.ClubGoal{GoalType: models.GoalDaily, Target: 1, EffectiveFrom: day.AddDate(0, 0, 4), CreatedAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := checkIns.CreateOnce(ctx, &models.CheckIn{PublicID: utils.NewPublicID(), ClubID: mine[1].ID, UserID: me.ID, CheckDate: day, CreatedAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	if err := db.Gorm().Create(&models.ClubGoal{ClubID: mine[2].ID, GoalType: models.GoalMonthly, Target: 10, EffectiveFrom: day.AddDate(0, 0, -1), CreatedAt: time.Now()}).Error; err != nil {
		t.Fatal(err)
	}

	// club 1: the friend joined and left (must not be counted) · club 2: the friend checked in today (must not show as mine)
	left := time.Now()
	if err := db.Gorm().Create(&models.ClubMember{ClubID: mine[1].ID, UserID: friend.ID, Role: models.RoleMember, JoinedAt: left.Add(-time.Hour), LeftAt: &left}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Gorm().Create(&models.ClubMember{ClubID: mine[2].ID, UserID: friend.ID, Role: models.RoleMember, JoinedAt: time.Now()}).Error; err != nil {
		t.Fatal(err)
	}
	if _, _, err := checkIns.CreateOnce(ctx, &models.CheckIn{PublicID: utils.NewPublicID(), ClubID: mine[2].ID, UserID: friend.ID, CheckDate: day, CreatedAt: time.Now()}); err != nil {
		t.Fatal(err)
	}

	list, err := clubs.ListForUser(ctx, me.ID, day)
	if err != nil || len(list) != 3 {
		t.Fatalf("list = %d %v", len(list), err)
	}
	for i, got := range list {
		want, err := clubs.FindForMember(ctx, got.Club.PublicID, me.ID, day)
		if err != nil {
			t.Fatal(err)
		}
		if got.Club.ID != want.Club.ID || got.Role != want.Role || !got.JoinedAt.Equal(want.JoinedAt) ||
			got.MemberCount != want.MemberCount || got.Goal.ID != want.Goal.ID ||
			(got.PendingGoal == nil) != (want.PendingGoal == nil) || (got.PendingGoal != nil && got.PendingGoal.ID != want.PendingGoal.ID) ||
			(got.MyCheckIn == nil) != (want.MyCheckIn == nil) || (got.MyCheckIn != nil && got.MyCheckIn.ID != want.MyCheckIn.ID) {
			t.Fatalf("club %d: list %+v\nwant %+v", i, got, *want)
		}
	}
	if list[0].MemberCount != 2 || list[0].PendingGoal == nil || list[1].MyCheckIn == nil || list[2].Goal.GoalType != models.GoalMonthly ||
		list[1].MemberCount != 1 || list[2].MyCheckIn != nil {
		t.Fatalf("setup not reflected: %+v", list)
	}
}
