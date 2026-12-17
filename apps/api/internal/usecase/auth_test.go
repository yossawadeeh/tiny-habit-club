package usecase_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"tiny-habit-club/api/infrastructure/config"
	"tiny-habit-club/api/internal/usecase"
	apperror "tiny-habit-club/api/shared/error"
	"tiny-habit-club/api/shared/events"
	"tiny-habit-club/api/shared/utils"
)

type authEnv struct {
	uc          usecase.AuthUsecase
	clock       *utils.FixedClock
	users       *fakeUsers
	sessions    *fakeSessions
	attempts    *fakeAttempts
	revocations *events.SessionRevocations
}

func newAuthEnv(t *testing.T) *authEnv {
	t.Helper()
	cfg, err := config.FromEnv(func(k string) string {
		if k == "APP_ENV" {
			return "test"
		}
		return ""
	})
	if err != nil {
		t.Fatal(err)
	}
	env := &authEnv{
		clock:       &utils.FixedClock{T: time.Date(2026, 11, 25, 7, 0, 0, 0, time.UTC)},
		users:       newFakeUsers(),
		sessions:    newFakeSessions(),
		attempts:    newFakeAttempts(),
		revocations: events.NewSessionRevocations(),
	}
	env.uc, err = usecase.NewAuthUsecase(cfg, env.users, env.sessions, env.attempts, env.clock, env.revocations, fakeTokens{clock: env.clock, key: "test-key"})
	if err != nil {
		t.Fatal(err)
	}
	env.users.sessions = env.sessions
	return env
}

func (e *authEnv) register(t *testing.T, email, password string) *usecase.AuthResult {
	t.Helper()
	res, err := e.uc.Register(context.Background(), usecase.RegisterInput{
		Email: email, Password: password, PasswordConfirm: password, DisplayName: "มายด์",
	})
	if err != nil {
		t.Fatalf("register %s: %v", email, err)
	}
	return res
}

func wantCode(t *testing.T, err error, code string) {
	t.Helper()
	ae, ok := apperror.As(err)
	if !ok || ae.Code != code {
		t.Fatalf("got error %v, want code %s", err, code)
	}
}

func TestRegisterSignsInRightAway(t *testing.T) {
	e := newAuthEnv(t)
	res := e.register(t, "  Mind@X.com ", "password1")
	if res.User.Email != "mind@x.com" {
		t.Fatalf("email stored as %q, want normalized mind@x.com", res.User.Email)
	}
	if res.AccessToken == "" || res.RefreshToken == "" {
		t.Fatal("register must sign the user in (US-1.1 AC5)")
	}
	if _, err := e.uc.Authenticate(context.Background(), res.AccessToken); err != nil {
		t.Fatalf("new session should authenticate: %v", err)
	}
	if strings.Contains(e.users.byID[res.User.ID].PasswordHash, "password1") {
		t.Fatal("password must be stored hashed")
	}
}

func TestRegisterRejectsDuplicateEmailIgnoringCase(t *testing.T) {
	e := newAuthEnv(t)
	e.register(t, "mind@x.com", "password1")
	_, err := e.uc.Register(context.Background(), usecase.RegisterInput{
		Email: "Mind@X.com", Password: "password2", PasswordConfirm: "password2", DisplayName: "อีกคน",
	})
	wantCode(t, err, "EMAIL_TAKEN")
	if ae, _ := apperror.As(err); ae.Message != "Email นี้ถูกใช้แล้ว" {
		t.Fatalf("message = %q, want PRD text", ae.Message)
	}
}

func TestRegisterPasswordLengthBoundaries(t *testing.T) {
	cases := []struct {
		chars int
		ok    bool
	}{{7, false}, {8, true}, {72, true}, {73, false}}
	for _, c := range cases {
		e := newAuthEnv(t)
		pw := strings.Repeat("ก", c.chars) // Thai: 3 bytes per character
		_, err := e.uc.Register(context.Background(), usecase.RegisterInput{
			Email: "a@x.com", Password: pw, PasswordConfirm: pw, DisplayName: "a",
		})
		if c.ok && err != nil {
			t.Fatalf("%d chars: unexpected error %v", c.chars, err)
		}
		if !c.ok {
			wantCode(t, err, "PASSWORD_LENGTH")
		}
	}
}

func TestRegisterValidatesInput(t *testing.T) {
	e := newAuthEnv(t)
	ctx := context.Background()
	_, err := e.uc.Register(ctx, usecase.RegisterInput{Email: "not-an-email", Password: "password1", PasswordConfirm: "password1", DisplayName: "a"})
	wantCode(t, err, "EMAIL_INVALID")
	_, err = e.uc.Register(ctx, usecase.RegisterInput{Email: "a@x.com", Password: "password1", PasswordConfirm: "password2", DisplayName: "a"})
	wantCode(t, err, "PASSWORD_MISMATCH")
	_, err = e.uc.Register(ctx, usecase.RegisterInput{Email: "a@x.com", Password: "password1", PasswordConfirm: "password1", DisplayName: "   "})
	wantCode(t, err, "DISPLAY_NAME_LENGTH")
	_, err = e.uc.Register(ctx, usecase.RegisterInput{Email: "a@x.com", Password: "password1", PasswordConfirm: "password1", DisplayName: strings.Repeat("🏃‍♀️", 31)})
	wantCode(t, err, "DISPLAY_NAME_LENGTH")
}

func TestDisplayNameCountsUserPerceivedCharacters(t *testing.T) {
	for _, name := range []string{strings.Repeat("🏃‍♀️", 30), strings.Repeat("ด์", 30), "  มายด์  "} {
		got, err := usecase.NormalizeDisplayName(name)
		if err != nil {
			t.Fatalf("%q should be valid: %v", name, err)
		}
		if got != strings.TrimSpace(name) {
			t.Fatalf("name not trimmed: %q", got)
		}
	}
}

func TestLoginWrongEmailAndWrongPasswordLookTheSame(t *testing.T) {
	e := newAuthEnv(t)
	e.register(t, "mind@x.com", "password1")
	_, errPw := e.uc.Login(context.Background(), usecase.LoginInput{Email: "mind@x.com", Password: "wrong-pass"})
	_, errEmail := e.uc.Login(context.Background(), usecase.LoginInput{Email: "nobody@x.com", Password: "password1"})
	a, _ := apperror.As(errPw)
	b, _ := apperror.As(errEmail)
	if a == nil || b == nil || a.Code != b.Code || a.Message != b.Message || a.Message != "Email หรือ Password ไม่ถูกต้อง" {
		t.Fatalf("errors differ or wrong text: %v / %v", errPw, errEmail)
	}
}

func TestLoginIsCaseInsensitiveOnEmail(t *testing.T) {
	e := newAuthEnv(t)
	e.register(t, "mind@x.com", "password1")
	if _, err := e.uc.Login(context.Background(), usecase.LoginInput{Email: "MIND@x.com", Password: "password1"}); err != nil {
		t.Fatalf("login: %v", err)
	}
}

func TestLoginLocksAfterFiveFailuresForFifteenMinutes(t *testing.T) {
	e := newAuthEnv(t)
	ctx := context.Background()
	e.register(t, "mind@x.com", "password1")
	bad := usecase.LoginInput{Email: "mind@x.com", Password: "wrong-pass"}
	good := usecase.LoginInput{Email: "mind@x.com", Password: "password1"}

	for i := 1; i <= 4; i++ {
		_, err := e.uc.Login(ctx, bad)
		wantCode(t, err, "INVALID_CREDENTIALS")
		e.clock.Advance(2 * time.Minute)
	}
	_, err := e.uc.Login(ctx, bad)
	wantCode(t, err, "LOGIN_LOCKED")

	e.clock.Advance(14 * time.Minute)
	_, err = e.uc.Login(ctx, good)
	wantCode(t, err, "LOGIN_LOCKED")
	if ae, _ := apperror.As(err); ae.Message != "ลองใหม่ได้ในอีก 1 นาที" {
		t.Fatalf("message = %q", ae.Message)
	}

	e.clock.Advance(time.Minute)
	if _, err := e.uc.Login(ctx, good); err != nil {
		t.Fatalf("after 15 minutes login should work: %v", err)
	}
}

func TestLoginFailuresOutsideWindowDoNotLock(t *testing.T) {
	e := newAuthEnv(t)
	ctx := context.Background()
	e.register(t, "mind@x.com", "password1")
	for i := 0; i < 5; i++ {
		_, err := e.uc.Login(ctx, usecase.LoginInput{Email: "mind@x.com", Password: "wrong-pass"})
		wantCode(t, err, "INVALID_CREDENTIALS")
		e.clock.Advance(4 * time.Minute) // 5 failures spread over 16+ minutes
	}
}

func TestSuccessfulLoginResetsFailureCount(t *testing.T) {
	e := newAuthEnv(t)
	ctx := context.Background()
	e.register(t, "mind@x.com", "password1")
	for i := 0; i < 4; i++ {
		_, _ = e.uc.Login(ctx, usecase.LoginInput{Email: "mind@x.com", Password: "wrong-pass"})
	}
	if _, err := e.uc.Login(ctx, usecase.LoginInput{Email: "mind@x.com", Password: "password1"}); err != nil {
		t.Fatal(err)
	}
	_, err := e.uc.Login(ctx, usecase.LoginInput{Email: "mind@x.com", Password: "wrong-pass"})
	wantCode(t, err, "INVALID_CREDENTIALS") // "ติดกัน" = consecutive: count restarted
}

func TestAuthenticateRejectsTamperedAndForeignTokens(t *testing.T) {
	e := newAuthEnv(t)
	res := e.register(t, "mind@x.com", "password1")
	ctx := context.Background()
	for _, tok := range []string{"", "garbage", res.AccessToken + "x"} {
		_, err := e.uc.Authenticate(ctx, tok)
		if !errors.Is(err, usecase.ErrUnauthenticated) {
			t.Fatalf("token %q: got %v, want UNAUTHENTICATED", tok, err)
		}
	}
	foreign, _ := fakeTokens{clock: e.clock, key: "another-key"}.IssueAccess("sid")
	if _, err := e.uc.Authenticate(ctx, foreign); !errors.Is(err, usecase.ErrUnauthenticated) {
		t.Fatalf("token signed with another secret accepted: %v", err)
	}
}
