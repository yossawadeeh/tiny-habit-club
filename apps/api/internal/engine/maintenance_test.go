package engine

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestMaintenance(t *testing.T) {
	var on atomic.Bool
	r := New()
	r.Use(Maintenance(on.Load))
	r.GET("/x", func(c *Context) { c.Status(http.StatusOK) })

	get := func() *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest("GET", "/x", nil))
		return w
	}
	if w := get(); w.Code != 200 {
		t.Fatalf("off: %d", w.Code)
	}
	on.Store(true)
	if w := get(); w.Code != 503 || !strings.Contains(w.Body.String(), ErrServiceUnavailable) {
		t.Fatalf("on: %d %s", w.Code, w.Body)
	}
	if !IsMaintenanceMode("ma") || !IsMaintenanceMode("MAINTENANCE") || IsMaintenanceMode("production") {
		t.Fatal("IsMaintenanceMode")
	}
}
