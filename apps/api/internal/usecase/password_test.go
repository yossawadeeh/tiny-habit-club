package usecase_test

import (
	"context"
	"errors"
	"testing"

	"tiny-habit-club/api/internal/usecase"
	"tiny-habit-club/api/shared/events"
)

func signedInTwice(t *testing.T, e *authEnv) (current, other *usecase.AuthResult) {
	t.Helper()
	e.register(t, "mind@x.com", "password1")
	ctx := context.Background()
	var err error
	if current, err = e.uc.Login(ctx, usecase.LoginInput{Email: "mind@x.com", Password: "password1"}); err != nil {
		t.Fatal(err)
	}
	if other, err = e.uc.Login(ctx, usecase.LoginInput{Email: "mind@x.com", Password: "password1"}); err != nil {
		t.Fatal(err)
	}
	return current, other
}

func principalOf(t *testing.T, e *authEnv, r *usecase.AuthResult) usecase.ChangePasswordInput {
	t.Helper()
	p, err := e.uc.Authenticate(context.Background(), r.AccessToken)
	if err != nil {
		t.Fatal(err)
	}
	return usecase.ChangePasswordInput{UserID: p.UserID, SessionID: p.SessionID}
}

func TestChangePasswordRequiresTheCurrentPassword(t *testing.T) {
	e := newAuthEnv(t)
	current, _ := signedInTwice(t, e)
	in := principalOf(t, e, current)
	in.CurrentPassword, in.NewPassword, in.NewPasswordConfirm = "wrong-pass", "new-password", "new-password"

	err := e.uc.ChangePassword(context.Background(), in)
	wantCode(t, err, "CURRENT_PASSWORD_WRONG")
	if _, err := e.uc.Login(context.Background(), usecase.LoginInput{Email: "mind@x.com", Password: "password1"}); err != nil {
		t.Fatalf("old password must still work after a rejected change: %v", err)
	}
}

func TestChangePasswordUsesSignUpRules(t *testing.T) {
	e := newAuthEnv(t)
	current, _ := signedInTwice(t, e)
	in := principalOf(t, e, current)
	in.CurrentPassword = "password1"

	in.NewPassword, in.NewPasswordConfirm = "short", "short"
	wantCode(t, e.uc.ChangePassword(context.Background(), in), "PASSWORD_LENGTH")
	in.NewPassword, in.NewPasswordConfirm = "new-password", "other-password"
	wantCode(t, e.uc.ChangePassword(context.Background(), in), "PASSWORD_MISMATCH")
}

func TestChangePasswordSignsOutOtherDevicesOnly(t *testing.T) {
	e := newAuthEnv(t)
	ctx := context.Background()
	current, other := signedInTwice(t, e)
	in := principalOf(t, e, current)
	in.CurrentPassword, in.NewPassword, in.NewPasswordConfirm = "password1", "new-password", "new-password"

	var revoked []string
	e.revocations.Subscribe(func(ev events.SessionsRevoked) { revoked = append(revoked, ev.SessionPublicIDs...) })

	if err := e.uc.ChangePassword(ctx, in); err != nil {
		t.Fatal(err)
	}
	if _, err := e.uc.Authenticate(ctx, current.AccessToken); err != nil {
		t.Fatalf("current session must keep working (US-1.3 AC2): %v", err)
	}
	if _, err := e.uc.Authenticate(ctx, other.AccessToken); !errors.Is(err, usecase.ErrUnauthenticated) {
		t.Fatalf("other device must be signed out: %v", err)
	}
	if _, err := e.uc.Refresh(ctx, other.RefreshToken); !errors.Is(err, usecase.ErrUnauthenticated) {
		t.Fatalf("other device must not refresh: %v", err)
	}
	// register() created a third session; it and "other" are revoked, "current" is not.
	if len(revoked) != 2 {
		t.Fatalf("published %d revoked sessions, want 2", len(revoked))
	}
	if _, err := e.uc.Login(ctx, usecase.LoginInput{Email: "mind@x.com", Password: "new-password"}); err != nil {
		t.Fatalf("new password must work: %v", err)
	}
	if _, err := e.uc.Login(ctx, usecase.LoginInput{Email: "mind@x.com", Password: "password1"}); err == nil {
		t.Fatal("old password must stop working")
	}
}
