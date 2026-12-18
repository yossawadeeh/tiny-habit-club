//go:build integration

package handler_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/cookiejar"
	"strings"
	"testing"

	"tiny-habit-club/api/infrastructure/config"
	"tiny-habit-club/api/infrastructure/database"
	"tiny-habit-club/api/internal/repository"
	"tiny-habit-club/api/internal/usecase"
	"tiny-habit-club/api/shared/utils"
)

// US-12.1 end to end on Postgres: the admin's reset signs out the old
// session, the temporary password logs in, and every other API is refused
// until the user sets a new password.
func TestAdminPasswordResetEndToEndUS121(t *testing.T) {
	srv := newProfileServer(t)
	cfg, err := config.NewConfig()
	if err != nil {
		t.Fatal(err)
	}
	db, err := database.Open(cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() }) // else every test leaks a pool
	admin := usecase.NewAdminUsecase(repository.NewUserRepository(db), utils.NewSystemClock())
	email := "it-reset-" + utils.NewPublicID() + "@x.com"
	newClient := func() *http.Client { jar, _ := cookiejar.New(nil); return &http.Client{Jar: jar} }
	post := func(c *http.Client, method, path, body string) (int, string) {
		req, _ := http.NewRequest(method, srv.URL+path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		res, err := c.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		var b struct {
			Error *struct{ Code string } `json:"error"`
		}
		_ = json.NewDecoder(res.Body).Decode(&b) // some answers have no body
		code := ""
		if b.Error != nil {
			code = b.Error.Code
		}
		return res.StatusCode, code
	}

	old := newClient()
	if st, _ := post(old, http.MethodPost, "/api/auth/register",
		`{"email":"`+email+`","password":"password1","passwordConfirm":"password1","displayName":"มายด์"}`); st != 201 {
		t.Fatalf("register: %d", st)
	}
	temp, err := admin.ResetPassword(context.Background(), email)
	if err != nil {
		t.Fatal(err)
	}
	if st, code := post(old, http.MethodPatch, "/api/profile", `{"displayName":"มายด์"}`); st != 401 || code != "UNAUTHENTICATED" {
		t.Fatalf("old session after reset: %d %s (AC3)", st, code)
	}
	if st, _ := post(newClient(), http.MethodPost, "/api/auth/login", `{"email":"`+email+`","password":"password1"}`); st != 401 {
		t.Fatalf("old password: %d", st)
	}

	me := newClient()
	if st, _ := post(me, http.MethodPost, "/api/auth/login", `{"email":"`+email+`","password":"`+temp+`"}`); st != 200 {
		t.Fatalf("login with the temporary password: %d", st)
	}
	if st, code := post(me, http.MethodPatch, "/api/profile", `{"displayName":"มายด์"}`); st != 403 || code != "PASSWORD_CHANGE_REQUIRED" {
		t.Fatalf("other API before the change: %d %s (AC4)", st, code)
	}
	if st, _ := post(me, http.MethodGet, "/api/auth/me", ""); st != 200 {
		t.Fatalf("me: %d", st)
	}
	if st, code := post(me, http.MethodPut, "/api/auth/password",
		`{"currentPassword":"`+temp+`","newPassword":"password2","newPasswordConfirm":"password2"}`); st != 200 {
		t.Fatalf("change password: %d %s", st, code)
	}
	if st, _ := post(me, http.MethodPatch, "/api/profile", `{"displayName":"มายด์"}`); st != 200 {
		t.Fatalf("after the change: %d", st)
	}
	if _, err := admin.ResetPassword(context.Background(), "nobody-"+utils.NewPublicID()+"@x.com"); err != usecase.ErrUserNotFound {
		t.Fatalf("unknown email: %v", err)
	}
}
