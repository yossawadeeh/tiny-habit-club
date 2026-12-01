package handler_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"tiny-habit-club/api/internal/handler"
	"tiny-habit-club/api/internal/usecase"
	"tiny-habit-club/api/routers"
	"tiny-habit-club/api/shared/response"
)

type fakeHealthRepo struct{ err error }

func (f fakeHealthRepo) Ping(context.Context) error { return f.err }

func serveHealth(t *testing.T, pingErr error) (*httptest.ResponseRecorder, response.Envelope) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	r := gin.New()
	routers.RegisterHealthRoutes(r, handler.NewHealthHandler(usecase.NewHealthUsecase(fakeHealthRepo{err: pingErr})))
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/health", nil))
	var env response.Envelope
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("invalid JSON %q: %v", rec.Body.String(), err)
	}
	return rec, env
}

func TestHealthOK(t *testing.T) {
	rec, env := serveHealth(t, nil)
	if rec.Code != http.StatusOK || !env.Success {
		t.Fatalf("got %d %+v, want 200 success", rec.Code, env)
	}
}

func TestHealthDatabaseDown(t *testing.T) {
	rec, env := serveHealth(t, errors.New("connection refused"))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503", rec.Code)
	}
	if env.Success || env.Error == nil || env.Error.Code != "DB_UNAVAILABLE" {
		t.Fatalf("envelope = %+v, want DB_UNAVAILABLE", env)
	}
	if got := rec.Body.String(); strings.Contains(got, "connection refused") {
		t.Fatalf("internal error leaked to client: %s", got)
	}
}
