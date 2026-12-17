package usecase_test

import (
	"context"
	"testing"

	"tiny-habit-club/api/internal/usecase"
	"tiny-habit-club/api/shared/utils"
)

// US-12.1 AC3–AC4: a random temporary password, every session signed out,
// and the user must set a new password right after logging in with it.
func TestAdminResetPasswordUS121(t *testing.T) {
	e := newAuthEnv(t)
	ctx := context.Background()
	old := e.register(t, "mind@x.com", "old-password-1")
	admin := usecase.NewAdminUsecase(e.users, e.clock)

	temp, err := admin.ResetPassword(ctx, "  MIND@x.com ")
	if err != nil {
		t.Fatal(err)
	}
	if n := utils.RuneCount(temp); n < 12 || n > 72 {
		t.Fatalf("temporary password %q: %d characters", temp, n)
	}
	if again, _ := admin.ResetPassword(ctx, "mind@x.com"); again == temp {
		t.Fatal("temporary passwords must be random")
	}
	temp, _ = admin.ResetPassword(ctx, "mind@x.com")
	if _, err := e.uc.Authenticate(ctx, old.AccessToken); err == nil {
		t.Fatal("the session from before the reset must be signed out (AC3)")
	}
	if _, err := e.uc.Login(ctx, usecase.LoginInput{Email: "mind@x.com", Password: "old-password-1"}); err == nil {
		t.Fatal("the old password must stop working")
	}
	res, err := e.uc.Login(ctx, usecase.LoginInput{Email: "mind@x.com", Password: temp})
	if err != nil {
		t.Fatalf("login with the temporary password: %v", err)
	}
	p, err := e.uc.Authenticate(ctx, res.AccessToken)
	if err != nil || !p.MustChangePassword || !res.User.MustChangePassword {
		t.Fatalf("principal %+v (%v): must change the password first (AC4)", p, err)
	}

	err = e.uc.ChangePassword(ctx, usecase.ChangePasswordInput{UserID: p.UserID, SessionID: p.SessionID,
		CurrentPassword: temp, NewPassword: temp, NewPasswordConfirm: temp})
	wantCode(t, err, "PASSWORD_SAME_AS_TEMPORARY")
	if p, _ := e.uc.Authenticate(ctx, res.AccessToken); !p.MustChangePassword {
		t.Fatal("keeping the temporary password must not lift the requirement")
	}

	if err := e.uc.ChangePassword(ctx, usecase.ChangePasswordInput{UserID: p.UserID, SessionID: p.SessionID,
		CurrentPassword: temp, NewPassword: "new-password-1", NewPasswordConfirm: "new-password-1"}); err != nil {
		t.Fatal(err)
	}
	if p, err := e.uc.Authenticate(ctx, res.AccessToken); err != nil || p.MustChangePassword {
		t.Fatalf("after the change: %+v %v, want a normal session", p, err)
	}
}

func TestAdminResetPasswordUnknownEmail(t *testing.T) {
	e := newAuthEnv(t)
	_, err := usecase.NewAdminUsecase(e.users, e.clock).ResetPassword(context.Background(), "nobody@x.com")
	wantCode(t, err, "USER_NOT_FOUND")
}
