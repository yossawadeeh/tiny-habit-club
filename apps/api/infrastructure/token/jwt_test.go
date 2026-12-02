package token

import (
	"strings"
	"testing"
	"time"
)

const secret = "test-secret-at-least-32-characters-long"

func TestIssueThenParseReturnsTheSession(t *testing.T) {
	j := newJWTIssuer(secret, 15*time.Minute)
	tok, err := j.IssueAccess("01SESSION")
	if err != nil {
		t.Fatal(err)
	}
	sid, err := j.ParseAccess(tok)
	if err != nil || sid != "01SESSION" {
		t.Fatalf("parse = %q %v", sid, err)
	}
}

func TestExpiredTokenIsRejected(t *testing.T) {
	j := newJWTIssuer(secret, -time.Second) // already expired when issued
	tok, _ := j.IssueAccess("01SESSION")
	if _, err := j.ParseAccess(tok); err == nil {
		t.Fatal("expired token accepted")
	}
}

func TestTokenFromAnotherSecretIsRejected(t *testing.T) {
	other := newJWTIssuer(strings.Repeat("x", 40), time.Minute)
	tok, _ := other.IssueAccess("01SESSION")
	if _, err := newJWTIssuer(secret, time.Minute).ParseAccess(tok); err == nil {
		t.Fatal("token signed with another secret accepted")
	}
}

func TestGarbageIsRejected(t *testing.T) {
	j := newJWTIssuer(secret, time.Minute)
	for _, tok := range []string{"", "not-a-jwt", "a.b.c"} {
		if _, err := j.ParseAccess(tok); err == nil {
			t.Fatalf("%q accepted", tok)
		}
	}
}
