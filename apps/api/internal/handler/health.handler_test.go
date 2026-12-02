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

	"tiny-habit-club/api/internal/engine"
	"tiny-habit-club/api/internal/handler"
	"tiny-habit-club/api/internal/usecase"
	"tiny-habit-club/api/routers"
)

type fakeHealthRepo struct{ err error }

func (f fakeHealthRepo) Ping(context.Context) error { return f.err }

// envelope is banana's response shape (engine/base).
type envelope struct {
	APIVersion string `json:"apiVersion"`
	Data       *struct {
		Item json.RawMessage `json:"item"`
	} `json:"data"`
	Error *struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func serveHealth(t *testing.T, pingErr error) (*httptest.ResponseRecorder, envelope) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	r := engine.New()
	r.UseDefaultErrors()
	routers.RegisterHealthRoutes(r, handler.NewHealthHandler(usecase.NewHealthUsecase(fakeHealthRepo{err: pingErr})))
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/health", nil))
	var env envelope
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("invalid JSON %q: %v", rec.Body.String(), err)
	}
	return rec, env
}

func TestHealthOK(t *testing.T) {
	rec, env := serveHealth(t, nil)
	if rec.Code != http.StatusOK || env.APIVersion == "" || env.Data == nil {
		t.Fatalf("got %d %s", rec.Code, rec.Body.String())
	}
	var item struct{ Status, Database string }
	_ = json.Unmarshal(env.Data.Item, &item)
	if item.Database != "ok" {
		t.Fatalf("item = %+v", item)
	}
}

func TestHealthDatabaseDown(t *testing.T) {
	rec, env := serveHealth(t, errors.New("connection refused"))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503", rec.Code)
	}
	if env.Error == nil || env.Error.Code != "DB_UNAVAILABLE" || env.Error.Message != "เชื่อมต่อฐานข้อมูลไม่ได้" {
		t.Fatalf("envelope = %s", rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), "connection refused") {
		t.Fatalf("internal error leaked to client: %s", rec.Body.String())
	}
}

func TestUnknownRouteAndWrongMethodUseTheEnvelope(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := engine.New()
	r.UseDefaultErrors()
	routers.RegisterHealthRoutes(r, handler.NewHealthHandler(usecase.NewHealthUsecase(fakeHealthRepo{})))
	for _, c := range []struct {
		method, path string
		status       int
		code         string
	}{
		{http.MethodGet, "/nope", http.StatusNotFound, "ENDPOINT_NOT_FOUND"},
		{http.MethodPost, "/health", http.StatusMethodNotAllowed, "METHOD_NOT_ALLOW"},
	} {
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest(c.method, c.path, nil))
		if rec.Code != c.status || !strings.Contains(rec.Body.String(), c.code) {
			t.Fatalf("%s %s = %d %s", c.method, c.path, rec.Code, rec.Body.String())
		}
	}
}
