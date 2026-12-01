package usecase_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"tiny-habit-club/api/internal/usecase"
	"tiny-habit-club/api/shared/events"
)

func TestRefreshIssuesNewAccessTokenAndSlidesExpiry(t *testing.T) {
	e := newAuthEnv(t)
	ctx := context.Background()
	res := e.register(t, "mind@x.com", "password1")

	// Used on day 6, then again 6 days later: still signed in (7 days from LAST use).
	e.clock.Advance(6 * 24 * time.Hour)
	r1, err := e.uc.Refresh(ctx, res.RefreshToken)
	if err != nil {
		t.Fatalf("day 6 refresh: %v", err)
	}
	if _, err := e.uc.Authenticate(ctx, r1.AccessToken); err != nil {
		t.Fatalf("new access token rejected: %v", err)
	}
	e.clock.Advance(6 * 24 * time.Hour)
	if _, err := e.uc.Refresh(ctx, res.RefreshToken); err != nil {
		t.Fatalf("day 12 refresh after use on day 6: %v", err)
	}
}

func TestSessionExpiresAfterSevenDaysWithoutUse(t *testing.T) {
	e := newAuthEnv(t)
	ctx := context.Background()
	res := e.register(t, "mind@x.com", "password1")

	e.clock.Advance(7*24*time.Hour + time.Second)
	if _, err := e.uc.Refresh(ctx, res.RefreshToken); !errors.Is(err, usecase.ErrUnauthenticated) {
		t.Fatalf("refresh after 7 idle days: got %v, want UNAUTHENTICATED", err)
	}
}

func TestAccessTokenExpiresAfterFifteenMinutes(t *testing.T) {
	e := newAuthEnv(t)
	res := e.register(t, "mind@x.com", "password1")
	e.clock.Advance(15*time.Minute + time.Second)
	if _, err := e.uc.Authenticate(context.Background(), res.AccessToken); !errors.Is(err, usecase.ErrUnauthenticated) {
		t.Fatalf("expired access token accepted: %v", err)
	}
}

func TestRefreshRejectsUnknownToken(t *testing.T) {
	e := newAuthEnv(t)
	for _, tok := range []string{"", "not-a-real-token"} {
		if _, err := e.uc.Refresh(context.Background(), tok); !errors.Is(err, usecase.ErrUnauthenticated) {
			t.Fatalf("token %q: got %v", tok, err)
		}
	}
}

func TestLogoutRevokesBothTokensImmediately(t *testing.T) {
	e := newAuthEnv(t)
	ctx := context.Background()
	res := e.register(t, "mind@x.com", "password1")

	if err := e.uc.Logout(ctx, res.AccessToken, res.RefreshToken); err != nil {
		t.Fatal(err)
	}
	if _, err := e.uc.Authenticate(ctx, res.AccessToken); !errors.Is(err, usecase.ErrUnauthenticated) {
		t.Fatalf("access token still works after logout: %v", err)
	}
	if _, err := e.uc.Refresh(ctx, res.RefreshToken); !errors.Is(err, usecase.ErrUnauthenticated) {
		t.Fatalf("refresh token still works after logout: %v", err)
	}
}

func TestLogoutWorksWithOnlyTheRefreshToken(t *testing.T) {
	e := newAuthEnv(t)
	ctx := context.Background()
	res := e.register(t, "mind@x.com", "password1")
	e.clock.Advance(20 * time.Minute) // access JWT already expired

	if err := e.uc.Logout(ctx, "", res.RefreshToken); err != nil {
		t.Fatal(err)
	}
	if _, err := e.uc.Refresh(ctx, res.RefreshToken); !errors.Is(err, usecase.ErrUnauthenticated) {
		t.Fatalf("session should be revoked: %v", err)
	}
}

func TestLogoutIsIdempotent(t *testing.T) {
	e := newAuthEnv(t)
	ctx := context.Background()
	res := e.register(t, "mind@x.com", "password1")
	for i := 0; i < 2; i++ {
		if err := e.uc.Logout(ctx, res.AccessToken, res.RefreshToken); err != nil {
			t.Fatalf("logout #%d: %v", i+1, err)
		}
	}
	if err := e.uc.Logout(ctx, "", ""); err != nil {
		t.Fatalf("logout without tokens: %v", err)
	}
}

func TestLogoutOnOneDeviceKeepsTheOtherSignedIn(t *testing.T) {
	e := newAuthEnv(t)
	ctx := context.Background()
	e.register(t, "mind@x.com", "password1")
	phone, err := e.uc.Login(ctx, usecase.LoginInput{Email: "mind@x.com", Password: "password1"})
	if err != nil {
		t.Fatal(err)
	}
	laptop, err := e.uc.Login(ctx, usecase.LoginInput{Email: "mind@x.com", Password: "password1"})
	if err != nil {
		t.Fatal(err)
	}
	if err := e.uc.Logout(ctx, phone.AccessToken, phone.RefreshToken); err != nil {
		t.Fatal(err)
	}
	if _, err := e.uc.Authenticate(ctx, laptop.AccessToken); err != nil {
		t.Fatalf("other device was signed out: %v", err)
	}
}

func TestLogoutPublishesTheRevokedSession(t *testing.T) {
	e := newAuthEnv(t)
	ctx := context.Background()
	res := e.register(t, "mind@x.com", "password1")
	p, err := e.uc.Authenticate(ctx, res.AccessToken)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	e.revocations.Subscribe(func(ev events.SessionsRevoked) { got = append(got, ev.SessionPublicIDs...) })

	if err := e.uc.Logout(ctx, res.AccessToken, res.RefreshToken); err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0] != p.SessionPublicID {
		t.Fatalf("published %v, want [%s] so real-time connections close (US-1.2 AC4)", got, p.SessionPublicID)
	}
}
