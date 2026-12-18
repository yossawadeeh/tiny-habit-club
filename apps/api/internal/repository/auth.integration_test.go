//go:build integration

package repository_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"tiny-habit-club/api/infrastructure/config"
	"tiny-habit-club/api/infrastructure/database"
	"tiny-habit-club/api/internal/repo"
	"tiny-habit-club/api/internal/repository"
	"tiny-habit-club/api/models"
	"tiny-habit-club/api/shared/utils"
)

// openMigratedDB returns a DB with all migrations applied. Each test cleans up
// the rows it creates, so tests stay independent.
func openMigratedDB(t *testing.T) *repo.DB {
	t.Helper()
	cfg, err := config.NewConfig()
	if err != nil {
		t.Fatal(err)
	}
	if err := database.Migrate(cfg, "up"); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	db, err := database.Open(cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() }) // else every test leaks a pool
	return db
}

func newUser(email string) *models.User {
	now := time.Now()
	return &models.User{
		PublicID: utils.NewPublicID(), Email: email, PasswordHash: "x", DisplayName: "t",
		PasswordChangedAt: now, CreatedAt: now, UpdatedAt: now,
	}
}

func TestUserEmailIsUniqueIgnoringCase(t *testing.T) {
	db := openMigratedDB(t)
	repo := repository.NewUserRepository(db)
	ctx := context.Background()
	email := "it-" + utils.NewPublicID() + "@x.com"
	t.Cleanup(func() { db.Where("email = ?", email).Delete(&models.User{}) })

	if err := repo.Create(ctx, newUser(email)); err != nil {
		t.Fatal(err)
	}
	err := repo.Create(ctx, newUser("IT-"+email[3:]))
	if !errors.Is(err, repository.ErrDuplicate) {
		t.Fatalf("got %v, want ErrDuplicate", err)
	}
	got, err := repo.FindByEmail(ctx, "IT-"+email[3:])
	if err != nil || got.Email != email {
		t.Fatalf("case-insensitive lookup: %v %+v", err, got)
	}
}

func TestLoginAttemptsCountAndLock(t *testing.T) {
	db := openMigratedDB(t)
	repo := repository.NewLoginAttemptRepository(db)
	ctx := context.Background()
	email := "lock-" + utils.NewPublicID() + "@x.com"
	t.Cleanup(func() {
		_ = repo.ClearFailures(ctx, email)
		_ = repo.ClearLock(ctx, email)
	})
	base := time.Date(2026, 11, 25, 7, 0, 0, 0, time.UTC)
	for i := 0; i < 3; i++ {
		if err := repo.RecordFailure(ctx, email, base.Add(time.Duration(i)*time.Minute)); err != nil {
			t.Fatal(err)
		}
	}
	n, err := repo.CountFailuresSince(ctx, email, base)
	if err != nil || n != 2 {
		t.Fatalf("count after base = %d %v, want 2 (strictly after)", n, err)
	}
	if until, err := repo.LockedUntil(ctx, email); err != nil || until != nil {
		t.Fatalf("no lock expected: %v %v", until, err)
	}
	lock := base.Add(15 * time.Minute)
	if err := repo.SetLock(ctx, email, lock); err != nil {
		t.Fatal(err)
	}
	if err := repo.SetLock(ctx, email, lock.Add(time.Minute)); err != nil {
		t.Fatalf("second SetLock must upsert: %v", err)
	}
	until, err := repo.LockedUntil(ctx, email)
	if err != nil || until == nil || !until.Equal(lock.Add(time.Minute)) {
		t.Fatalf("locked until = %v %v", until, err)
	}
}

func TestRevokeAllExceptKeepsOneSessionAndReturnsTheOthers(t *testing.T) {
	db := openMigratedDB(t)
	users := repository.NewUserRepository(db)
	sessions := repository.NewSessionRepository(db)
	ctx := context.Background()
	u := newUser("rev-" + utils.NewPublicID() + "@x.com")
	if err := users.Create(ctx, u); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Delete(&models.User{}, u.ID) }) // sessions cascade

	now := time.Now()
	var made []*models.Session
	for i := 0; i < 3; i++ {
		s := &models.Session{PublicID: utils.NewPublicID(), UserID: u.ID, RefreshTokenHash: utils.HashToken(utils.NewPublicID()), CreatedAt: now, LastUsedAt: now}
		if err := sessions.Create(ctx, s); err != nil {
			t.Fatal(err)
		}
		made = append(made, s)
	}
	ids, err := sessions.RevokeAllExcept(ctx, u.ID, made[0].ID, now)
	if err != nil {
		t.Fatal(err)
	}
	if len(ids) != 2 || !contains(ids, made[1].PublicID) || !contains(ids, made[2].PublicID) {
		t.Fatalf("revoked %v, want the two other sessions", ids)
	}
	kept, _ := sessions.FindByPublicID(ctx, made[0].PublicID)
	if kept.RevokedAt != nil {
		t.Fatal("kept session was revoked")
	}
	again, err := sessions.RevokeAllExcept(ctx, u.ID, made[0].ID, now)
	if err != nil || len(again) != 0 {
		t.Fatalf("second call should revoke nothing: %v %v", again, err)
	}
}

func contains(xs []string, x string) bool {
	for _, v := range xs {
		if v == x {
			return true
		}
	}
	return false
}
