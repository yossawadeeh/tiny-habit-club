//go:build integration

package handler_test

import (
	"bytes"
	"encoding/json"
	"image"
	"image/jpeg"
	"net/http"
	"net/http/cookiejar"
	"strings"
	"testing"

	"tiny-habit-club/api/shared/utils"
)

// Every image upload takes files up to 10 MB and refuses anything bigger with
// the same Thai message, and a refused file leaves nothing behind (task 071,
// [C #71], F2 AC5, US-6.1 AC1.2).

// jpegOfSize is a real, tiny JPEG padded to n bytes with bytes after EOI,
// which decoders ignore: it is a valid image that is exactly n bytes.
func jpegOfSize(t *testing.T, n int) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 300, 200)), nil); err != nil {
		t.Fatal(err)
	}
	if buf.Len() > n {
		t.Fatalf("base image is %d bytes, want <= %d", buf.Len(), n)
	}
	return append(buf.Bytes(), make([]byte, n-buf.Len())...)
}

const tooLargeText = "ไฟล์ต้องมีขนาดไม่เกิน 10 MB"

type apiError struct {
	Error *struct{ Code, Message string } `json:"error"`
}

func TestAvatarUploadLimitIsTenMegabytes(t *testing.T) {
	srv := newProfileServer(t)
	jar, _ := cookiejar.New(nil)
	client := &http.Client{Jar: jar}
	res, err := client.Post(srv.URL+"/api/auth/register", "application/json",
		strings.NewReader(`{"email":"it-limit-`+utils.NewPublicID()+`@x.com","password":"password1","passwordConfirm":"password1","displayName":"มายด์"}`))
	if err != nil || res.StatusCode != 201 {
		t.Fatalf("register: %v %v", res.StatusCode, err)
	}
	put := func(data []byte) (int, string, string) {
		body, ctype := multipartFile(t, "me.jpg", data)
		req, _ := http.NewRequest(http.MethodPut, srv.URL+"/api/profile/avatar", body)
		req.Header.Set("Content-Type", ctype)
		res, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		var e apiError
		_ = json.NewDecoder(res.Body).Decode(&e)
		res.Body.Close()
		if e.Error == nil {
			return res.StatusCode, "", ""
		}
		return res.StatusCode, e.Error.Code, e.Error.Message
	}

	if st, code, _ := put(jpegOfSize(t, utils.MaxImageBytes)); st != 200 {
		t.Fatalf("exactly 10 MB: %d %s, want 200", st, code)
	}
	// 10 MB + 1 gets through the body limit and is refused by the usecase;
	// 12 MB is cut off by the body limit itself. Same answer.
	for _, n := range []int{utils.MaxImageBytes + 1, 12 << 20} {
		st, code, msg := put(jpegOfSize(t, n))
		if st != 400 || code != "AVATAR_TOO_LARGE" || msg != tooLargeText {
			t.Fatalf("%d bytes: %d %s %q, want 400 AVATAR_TOO_LARGE %q", n, st, code, msg, tooLargeText)
		}
	}
}

func TestCheckInPhotoUploadLimitIsTenMegabytes(t *testing.T) {
	srv, db := newCheckInPhotoServer(t)
	c := signUp(t, srv, "มายด์")
	up := func(data []byte) (int, string, string) {
		body, ctype := multipartFileWith(t, "run.jpg", data, "checkin")
		req, _ := http.NewRequest(http.MethodPost, srv.URL+"/api/files", body)
		req.Header.Set("Content-Type", ctype)
		res, err := c.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		var e apiError
		_ = json.NewDecoder(res.Body).Decode(&e)
		res.Body.Close()
		if e.Error == nil {
			return res.StatusCode, "", ""
		}
		return res.StatusCode, e.Error.Code, e.Error.Message
	}
	var before int64
	db.Raw("SELECT count(*) FROM files").Scan(&before)

	if st, code, _ := up(jpegOfSize(t, utils.MaxImageBytes)); st != 201 {
		t.Fatalf("exactly 10 MB: %d %s, want 201", st, code)
	}
	for _, n := range []int{utils.MaxImageBytes + 1, 12 << 20} {
		st, code, msg := up(jpegOfSize(t, n))
		if st != 400 || code != "PHOTO_TOO_LARGE" || msg != tooLargeText {
			t.Fatalf("%d bytes: %d %s %q, want 400 PHOTO_TOO_LARGE %q", n, st, code, msg, tooLargeText)
		}
	}
	// Only the accepted one was stored (the refused ones left no row).
	var after int64
	db.Raw("SELECT count(*) FROM files").Scan(&after)
	if after != before+1 {
		t.Fatalf("files rows %d -> %d, want exactly one new row", before, after)
	}
}
