package middlewares_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"tiny-habit-club/api/internal/engine"
	apperror "tiny-habit-club/api/shared/error"
	"tiny-habit-club/api/shared/middlewares"
	"tiny-habit-club/api/shared/utils"
)

// fakeAuth accepts exactly one token and returns a fixed principal.
type fakeAuth struct{}

func (fakeAuth) Authenticate(_ context.Context, token string) (utils.Principal, error) {
	switch token {
	case "good":
		return utils.Principal{UserID: 7, SessionPublicID: "01SESSION"}, nil
	case "revoked":
		return utils.Principal{}, apperror.Unauthorized("UNAUTHENTICATED", "กรุณาเข้าสู่ระบบ")
	default:
		return utils.Principal{}, apperror.Unauthorized("UNAUTHENTICATED", "กรุณาเข้าสู่ระบบ")
	}
}

func server(mw engine.HandlerFunc) *engine.Engine {
	gin.SetMode(gin.TestMode)
	r := engine.New()
	r.GET("/x", mw, func(c *engine.Context) {
		p, ok := middlewares.PrincipalFrom(c)
		if !ok {
			c.String(http.StatusOK, "guest")
			return
		}
		c.String(http.StatusOK, "user=%d", p.UserID)
	})
	return r
}

func call(r *engine.Engine, cookie string, header string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	if cookie != "" {
		req.AddCookie(&http.Cookie{Name: "thc_access", Value: cookie})
	}
	if header != "" {
		req.Header.Set("Authorization", "Bearer "+header)
	}
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec
}

func TestRequireAuthReadsTheCookie(t *testing.T) {
	r := server(engine.HandlerFunc(middlewares.NewRequireAuth(fakeAuth{})))
	if rec := call(r, "good", ""); rec.Code != 200 || rec.Body.String() != "user=7" {
		t.Fatalf("valid cookie: %d %s", rec.Code, rec.Body.String())
	}
	for name, rec := range map[string]*httptest.ResponseRecorder{
		"no cookie":             call(r, "", ""),
		"revoked session":       call(r, "revoked", ""),
		"bad token":             call(r, "forged", ""),
		"bearer header ignored": call(r, "", "good"),
	} {
		if rec.Code != http.StatusUnauthorized || !strings.Contains(rec.Body.String(), "UNAUTHENTICATED") {
			t.Fatalf("%s: %d %s", name, rec.Code, rec.Body.String())
		}
	}
}

func TestOptionalAuthLetsGuestsThrough(t *testing.T) {
	r := server(engine.HandlerFunc(middlewares.NewOptionalAuth(fakeAuth{})))
	if rec := call(r, "", ""); rec.Code != 200 || rec.Body.String() != "guest" {
		t.Fatalf("guest: %d %s", rec.Code, rec.Body.String())
	}
	if rec := call(r, "forged", ""); rec.Body.String() != "guest" {
		t.Fatalf("bad token should be treated as guest: %s", rec.Body.String())
	}
	if rec := call(r, "good", ""); rec.Body.String() != "user=7" {
		t.Fatalf("signed in: %s", rec.Body.String())
	}
}

// mustChangeAuth signs in a user who logged in with an admin's temporary
// password (US-12.1 AC4).
type mustChangeAuth struct{}

func (mustChangeAuth) Authenticate(context.Context, string) (utils.Principal, error) {
	return utils.Principal{UserID: 7, MustChangePassword: true}, nil
}

func TestRequireAuthBlocksEverythingButPasswordChangeUntilItIsDone(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := engine.New()
	mw := engine.HandlerFunc(middlewares.NewRequireAuth(mustChangeAuth{}))
	ok := func(c *engine.Context) { c.String(http.StatusOK, "ok") }
	r.GET("/api/auth/me", mw, ok)
	r.PUT("/api/auth/password", mw, ok)
	r.GET("/api/clubs", mw, ok)
	r.GET("/api/clubs/:clubId/progress", mw, ok)
	do := func(method, path string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, nil)
		req.AddCookie(&http.Cookie{Name: "thc_access", Value: "x"})
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		return rec
	}
	for _, path := range []string{"/api/clubs", "/api/clubs/abc/progress"} {
		if rec := do(http.MethodGet, path); rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), "PASSWORD_CHANGE_REQUIRED") {
			t.Fatalf("%s: %d %s, want 403 PASSWORD_CHANGE_REQUIRED", path, rec.Code, rec.Body.String())
		}
	}
	if rec := do(http.MethodGet, "/api/auth/me"); rec.Code != 200 {
		t.Fatalf("me: %d", rec.Code)
	}
	if rec := do(http.MethodPut, "/api/auth/password"); rec.Code != 200 {
		t.Fatalf("change password: %d", rec.Code)
	}
}
