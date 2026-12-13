//go:build integration

package handler_test

import (
	"bytes"
	"image"
	"image/png"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestDeleteClubEndToEndUS53E21(t *testing.T) {
	srv, db := newMembershipServer(t)
	owner := signUp(t, srv, "มายด์")
	friend := signUp(t, srv, "บอส")
	outsider := signUp(t, srv, "คนนอก")

	var club struct {
		ID          string `json:"id"`
		InviteToken string `json:"inviteToken"`
	}
	if st, code := send(t, owner, http.MethodPost, srv.URL+"/api/clubs", "application/json",
		strings.NewReader(`{"name":"วิ่งเช้า 3 กม.","emoji":"🏃","goalType":"daily","goalTarget":1}`), &club); st != 201 {
		t.Fatalf("create club: %d %s", st, code)
	}
	t.Cleanup(func() { db.Exec("DELETE FROM clubs WHERE public_id = ?", club.ID) })
	base := srv.URL + "/api/clubs/" + club.ID
	invite := srv.URL + "/api/invites/" + club.InviteToken
	if st, code := send(t, friend, http.MethodPost, invite+"/join", "", nil, nil); st != 200 {
		t.Fatalf("join: %d %s", st, code)
	}

	// A check-in with a photo by each member.
	var photoURLs []string
	var fileIDs []string
	for _, c := range []*http.Client{owner, friend} {
		var pngBuf bytes.Buffer
		_ = png.Encode(&pngBuf, image.NewRGBA(image.Rect(0, 0, 40, 30)))
		body, ctype := multipartFileWith(t, "run.png", pngBuf.Bytes(), "checkin")
		var file struct {
			ID string `json:"id"`
		}
		if st, code := send(t, c, http.MethodPost, srv.URL+"/api/files", ctype, body, &file); st != 201 {
			t.Fatalf("upload: %d %s", st, code)
		}
		var ci struct {
			ID string `json:"id"`
		}
		if st, code := send(t, c, http.MethodPost, base+"/check-ins", "application/json",
			strings.NewReader(`{"fileId":"`+file.ID+`"}`), &ci); st != 201 {
			t.Fatalf("check-in: %d %s", st, code)
		}
		res, err := c.Get(base + "/check-ins/" + ci.ID + "/photo")
		if err != nil || res.StatusCode != http.StatusFound {
			t.Fatalf("photo: %v %v", res.StatusCode, err)
		}
		res.Body.Close()
		photoURLs = append(photoURLs, res.Header.Get("Location"))
		fileIDs = append(fileIDs, file.ID)
	}
	objectStatus := func(url string) int {
		res, err := http.Get(url)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		return res.StatusCode
	}
	for _, u := range photoURLs {
		if st := objectStatus(u); st != http.StatusOK {
			t.Fatalf("photo object before delete: %d", st)
		}
	}

	del := func(c *http.Client, body string) (int, string) {
		return send(t, c, http.MethodDelete, base, "application/json", strings.NewReader(body), nil)
	}
	// [C #39] the typed name must match; only the owner may delete (PRD 10).
	if st, code := del(owner, `{"name":"วิ่งเช้า 3 กม"}`); st != 400 || code != "CLUB_DELETE_NAME_MISMATCH" {
		t.Fatalf("wrong name: %d %s", st, code)
	}
	if st, code := del(owner, `{}`); st != 400 || code != "CLUB_DELETE_NAME_MISMATCH" {
		t.Fatalf("no name: %d %s", st, code)
	}
	if st, code := del(friend, `{"name":"วิ่งเช้า 3 กม."}`); st != 403 || code != "CLUB_OWNER_ONLY" {
		t.Fatalf("member: %d %s", st, code)
	}
	if st, code := del(outsider, `{"name":"วิ่งเช้า 3 กม."}`); st != 404 || code != "CLUB_NOT_FOUND" {
		t.Fatalf("outsider: %d %s", st, code)
	}
	if st, code := send(t, owner, http.MethodGet, base, "", nil, nil); st != 200 {
		t.Fatalf("club gone after refused deletes: %d %s", st, code)
	}

	if st, code := del(owner, `{"name":"  วิ่งเช้า 3 กม.  "}`); st != 200 {
		t.Fatalf("delete: %d %s", st, code)
	}

	var left int64
	db.Raw(`SELECT (SELECT count(*) FROM clubs WHERE public_id = ?)
		+ (SELECT count(*) FROM files WHERE public_id IN ?)`, club.ID, fileIDs).Scan(&left)
	if left != 0 {
		t.Fatalf("%d club/file rows left", left)
	}
	// E21: the photos are gone from storage too, deleted in the background
	// right after the response.
	for _, u := range photoURLs {
		deadline := time.Now().Add(10 * time.Second)
		st := objectStatus(u)
		for st != http.StatusNotFound && time.Now().Before(deadline) {
			time.Sleep(50 * time.Millisecond)
			st = objectStatus(u)
		}
		if st != http.StatusNotFound {
			t.Fatalf("photo object after delete: %d, want 404", st)
		}
	}
	for _, c := range []*http.Client{owner, friend} {
		if st, code := send(t, c, http.MethodGet, base, "", nil, nil); st != 404 || code != "CLUB_NOT_FOUND" {
			t.Fatalf("club after delete: %d %s", st, code)
		}
		var mine []struct{ ID string }
		if st := sendList(t, c, srv.URL+"/api/clubs", &mine); st != 200 || len(mine) != 0 {
			t.Fatalf("my clubs after delete: %d %+v", st, mine)
		}
	}
	if st, code := del(owner, `{"name":"วิ่งเช้า 3 กม."}`); st != 404 || code != "CLUB_NOT_FOUND" {
		t.Fatalf("delete again: %d %s", st, code)
	}
	// The old invite link shows "ลิงก์นี้ใช้ไม่ได้".
	if st, code := send(t, outsider, http.MethodGet, invite, "", nil, nil); st != 404 || code != "INVITE_INVALID" {
		t.Fatalf("invite preview: %d %s", st, code)
	}
	if st, code := send(t, outsider, http.MethodPost, invite+"/join", "", nil, nil); st != 404 || code != "INVITE_INVALID" {
		t.Fatalf("invite join: %d %s", st, code)
	}
}
