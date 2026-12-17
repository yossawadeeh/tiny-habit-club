package main

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"tiny-habit-club/api/internal/usecase"
)

type fakeAdmin struct{ known string }

func (f fakeAdmin) ResetPassword(_ context.Context, email string) (string, error) {
	if email != f.known {
		return "", usecase.ErrUserNotFound
	}
	return "Temp2345abcd", nil
}

func TestResetPasswordPrintsTheTemporaryPasswordOnce(t *testing.T) {
	var out bytes.Buffer
	if err := resetPassword(context.Background(), fakeAdmin{known: "mind@x.com"}, "mind@x.com", &out); err != nil {
		t.Fatal(err)
	}
	if strings.Count(out.String(), "Temp2345abcd") != 1 {
		t.Fatalf("output = %q", out.String())
	}
}

func TestResetPasswordUnknownEmailIsAnError(t *testing.T) {
	var out bytes.Buffer
	err := resetPassword(context.Background(), fakeAdmin{known: "mind@x.com"}, "nobody@x.com", &out)
	if err == nil || !strings.Contains(err.Error(), "nobody@x.com") || out.Len() != 0 {
		t.Fatalf("err = %v, out = %q: want an error and nothing printed", err, out.String())
	}
}
