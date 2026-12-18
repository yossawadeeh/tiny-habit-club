package handler

import (
	"net/http/httptest"
	"testing"

	"tiny-habit-club/api/infrastructure/config"
)

// CORS_ORIGINS may be written with a trailing slash: the handler's own check
// and the library's OriginPatterns must both accept the origin all the same.
func TestSocketOriginsAreNormalizedOnce(t *testing.T) {
	h := NewClubSocketHandler(nil, &config.Config{CORSOrigins: []string{"https://app.example/", " https://b.example "}})
	if len(h.origins) != 2 || h.origins[0] != "https://app.example" || h.origins[1] != "https://b.example" {
		t.Fatalf("origins = %q", h.origins)
	}
	for _, tc := range []struct {
		origin string
		ok     bool
	}{
		{"", true},                        // not a browser
		{"http://api.example:8080", true}, // same host
		{"https://app.example", true},     // listed (with a trailing slash in the config)
		{"https://B.example", true},       // host is case-insensitive
		{"http://app.example", false},     // other scheme
		{"https://evil.example", false},   // not listed
		{"null", false},                   // sandboxed page
	} {
		r := httptest.NewRequest("GET", "http://api.example:8080/api/clubs/c/ws", nil)
		if tc.origin != "" {
			r.Header.Set("Origin", tc.origin)
		}
		if got := h.originAllowed(r); got != tc.ok {
			t.Errorf("origin %q allowed = %v, want %v", tc.origin, got, tc.ok)
		}
	}
}
