//go:build integration

package repository_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"tiny-habit-club/api/internal/repository"
	"tiny-habit-club/api/models"
	"tiny-habit-club/api/shared/utils"
)

// US-12.1 AC3: the temporary password, the must-change flag and the revoked
// sessions are written together, or not at all.
func TestResetToTemporaryIsOneTransaction(t *testing.T) {
	db := openMigratedDB(t)
	users := repository.NewUserRepository(db)
	sessions := repository.NewSessionRepository(db)
	ctx := context.Background()
	u := newUser("reset-" + utils.NewPublicID() + "@x.com")
	if err := users.Create(ctx, u); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Delete(&models.User{}, u.ID) }) // sessions cascade
	now := time.Now()
	s := &models.Session{PublicID: utils.NewPublicID(), UserID: u.ID, RefreshTokenHash: utils.HashToken(utils.NewPublicID()), CreatedAt: now, LastUsedAt: now}
	if err := sessions.Create(ctx, s); err != nil {
		t.Fatal(err)
	}

	t.Run("revoke fails: password and flag stay as they were", func(t *testing.T) {
		// A trigger makes revoking this user's sessions fail inside the transaction.
		fn := "fail_revoke_" + utils.NewPublicID()
		mustExec(t, db.Exec(fmt.Sprintf(`CREATE FUNCTION %s() RETURNS trigger AS $$
			BEGIN IF NEW.user_id = %d THEN RAISE EXCEPTION 'revoke failed'; END IF; RETURN NEW; END
			$$ LANGUAGE plpgsql`, fn, u.ID)).Error)
		mustExec(t, db.Exec(fmt.Sprintf(`CREATE TRIGGER %s BEFORE UPDATE ON sessions FOR EACH ROW EXECUTE FUNCTION %s()`, fn, fn)).Error)
		defer func() {
			db.Exec(fmt.Sprintf(`DROP TRIGGER IF EXISTS %s ON sessions`, fn))
			db.Exec(fmt.Sprintf(`DROP FUNCTION IF EXISTS %s()`, fn))
		}()

		if err := users.ResetToTemporary(ctx, u.ID, "temp-hash", now.Add(time.Minute)); err == nil {
			t.Fatal("want the revoke error")
		}
		got, err := users.FindByID(ctx, u.ID)
		if err != nil {
			t.Fatal(err)
		}
		if got.PasswordHash != "x" || got.MustChangePassword {
			t.Fatalf("hash %q, must change %v: the failed reset must change nothing", got.PasswordHash, got.MustChangePassword)
		}
		if again, _ := sessions.FindByPublicID(ctx, s.PublicID); again.RevokedAt != nil {
			t.Fatal("the session must stay signed in")
		}
	})

	t.Run("success: all three change", func(t *testing.T) {
		if err := users.ResetToTemporary(ctx, u.ID, "temp-hash", now.Add(time.Minute)); err != nil {
			t.Fatal(err)
		}
		got, _ := users.FindByID(ctx, u.ID)
		if got.PasswordHash != "temp-hash" || !got.MustChangePassword {
			t.Fatalf("hash %q, must change %v", got.PasswordHash, got.MustChangePassword)
		}
		if again, _ := sessions.FindByPublicID(ctx, s.PublicID); again.RevokedAt == nil {
			t.Fatal("the session must be revoked")
		}
	})
}

func mustExec(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
