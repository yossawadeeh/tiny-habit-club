//go:build integration

package handler_test

import (
	"bytes"
	"encoding/json"
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"tiny-habit-club/api/infrastructure/config"
	"tiny-habit-club/api/infrastructure/database"
	"tiny-habit-club/api/infrastructure/token"
	"tiny-habit-club/api/internal/engine"
	"tiny-habit-club/api/internal/handler"
	"tiny-habit-club/api/internal/repository"
	"tiny-habit-club/api/internal/usecase"
	"tiny-habit-club/api/routers"
	"tiny-habit-club/api/shared/events"
	"tiny-habit-club/api/shared/middlewares"
	"tiny-habit-club/api/shared/utils"
	"tiny-habit-club/api/third-party/storage"
)

// newMembershipServer is the full HTTP stack (real Postgres + MinIO) with the
// club, check-in, file and membership routes.
func newMembershipServer(t *testing.T) (*httptest.Server, *gorm.DB) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	cfg, err := config.NewConfig()
	if err != nil {
		t.Fatal(err)
	}
	if err := database.Migrate(cfg, "up"); err != nil {
		t.Fatal(err)
	}
	db, err := database.Open(cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() }) // else every test leaks a pool
	st, err := storage.NewS3Storage(cfg)
	if err != nil {
		t.Fatal(err)
	}
	clock := utils.NewSystemClock()
	users := repository.NewUserRepository(db)
	limits := repository.NewRateLimitRepository(db)
	clubs := repository.NewClubRepository(db)
	files := repository.NewFileRepository(db)
	auth, err := usecase.NewAuthUsecase(cfg, users, repository.NewSessionRepository(db), repository.NewLoginAttemptRepository(db), clock, events.NewSessionRevocations(), token.NewTokenIssuer(cfg))
	if err != nil {
		t.Fatal(err)
	}
	profile := usecase.NewProfileUsecase(users, limits, st, clock, zap.NewNop())
	requireAuth := middlewares.NewRequireAuth(auth)
	r := engine.New()
	routers.RegisterAuthRoutes(r, handler.NewAuthHandler(auth, profile, cfg), requireAuth)
	progress := usecase.NewProgressUsecase(cfg, clubs, repository.NewProgressRepository(db), st, clock)
	routers.RegisterClubRoutes(r, handler.NewClubHandler(usecase.NewClubUsecase(cfg, clubs, limits, clock, testEventLog(db, users, clock), repository.NewActivityRepository(db)), progress), requireAuth, middlewares.NewOptionalAuth(auth))
	routers.RegisterProgressRoutes(r, handler.NewProgressHandler(progress), requireAuth)
	eventLog := testEventLog(db, users, clock)
	routers.RegisterCheckInRoutes(r, handler.NewCheckInHandler(usecase.NewCheckInUsecase(cfg, clubs, repository.NewCheckInRepository(db), repository.NewActivityRepository(db), files, st, clock, zap.NewNop(), eventLog)), requireAuth)
	routers.RegisterFileRoutes(r, handler.NewFileHandler(usecase.NewFileUsecase(cfg, files, limits, st, clock, zap.NewNop())), requireAuth)
	routers.RegisterMembershipRoutes(r, handler.NewMembershipHandler(usecase.NewMembershipUsecase(cfg, clubs, repository.NewMembershipRepository(db), repository.NewActivityRepository(db), st, clock, zap.NewNop(), eventLog, events.NewClubAccess())), requireAuth)
	srv := httptest.NewServer(r)
	t.Cleanup(srv.Close)
	return srv, db.Gorm()
}

func TestLeaveClubEndToEnd(t *testing.T) {
	srv, db := newMembershipServer(t)
	owner := signUp(t, srv, "มายด์")
	friend := signUp(t, srv, "บอส")
	outsider := signUp(t, srv, "คนนอก")

	var club struct {
		ID          string `json:"id"`
		InviteToken string `json:"inviteToken"`
		MemberCount int    `json:"memberCount"`
	}
	if st, code := send(t, owner, http.MethodPost, srv.URL+"/api/clubs", "application/json",
		strings.NewReader(`{"name":"วิ่งเช้า","emoji":"🏃","goalType":"daily","goalTarget":1}`), &club); st != 201 {
		t.Fatalf("create club: %d %s", st, code)
	}
	t.Cleanup(func() { db.Exec("DELETE FROM clubs WHERE public_id = ?", club.ID) })
	base := srv.URL + "/api/clubs/" + club.ID
	join := srv.URL + "/api/invites/" + club.InviteToken + "/join"
	if st, code := send(t, friend, http.MethodPost, join, "", nil, nil); st != 200 {
		t.Fatalf("join: %d %s", st, code)
	}

	// The owner's check-in with a photo, which the friend can open while a member.
	var pngBuf bytes.Buffer
	_ = png.Encode(&pngBuf, image.NewRGBA(image.Rect(0, 0, 40, 30)))
	body, ctype := multipartFileWith(t, "run.png", pngBuf.Bytes(), "checkin")
	var file struct {
		ID string `json:"id"`
	}
	if st, code := send(t, owner, http.MethodPost, srv.URL+"/api/files", ctype, body, &file); st != 201 {
		t.Fatalf("upload: %d %s", st, code)
	}
	var ownerCI struct {
		ID string `json:"id"`
	}
	if st, code := send(t, owner, http.MethodPost, base+"/check-ins", "application/json",
		strings.NewReader(`{"fileId":"`+file.ID+`"}`), &ownerCI); st != 201 {
		t.Fatalf("owner check-in: %d %s", st, code)
	}
	photo := base + "/check-ins/" + ownerCI.ID + "/photo"
	if res, err := friend.Get(photo); err != nil || res.StatusCode != http.StatusFound {
		t.Fatalf("member photo: %v %v", res.StatusCode, err)
	}
	var friendCI struct {
		ID string `json:"id"`
	}
	if st, code := send(t, friend, http.MethodPost, base+"/check-ins", "application/json",
		strings.NewReader(`{"message":"วิ่งแล้ว"}`), &friendCI); st != 201 {
		t.Fatalf("friend check-in: %d %s", st, code)
	}

	// BR-M4: the owner can't leave. Outsiders get the same 404 as a missing club.
	if st, code := send(t, owner, http.MethodPost, base+"/leave", "", nil, nil); st != 403 || code != "CLUB_OWNER_CANNOT_LEAVE" {
		t.Fatalf("owner leave: %d %s", st, code)
	}
	if st, code := send(t, outsider, http.MethodPost, base+"/leave", "", nil, nil); st != 404 || code != "CLUB_NOT_FOUND" {
		t.Fatalf("outsider leave: %d %s", st, code)
	}

	if st, code := send(t, friend, http.MethodPost, base+"/leave", "", nil, nil); st != 200 {
		t.Fatalf("leave: %d %s", st, code)
	}
	if st, code := send(t, friend, http.MethodPost, base+"/leave", "", nil, nil); st != 404 || code != "CLUB_NOT_FOUND" {
		t.Fatalf("leave again: %d %s", st, code)
	}

	// US-5.1 AC3, E20: every route of the club is now 404, the photo included.
	for _, req := range []struct{ method, url string }{
		{http.MethodGet, base},
		{http.MethodGet, base + "/check-ins/today"},
		{http.MethodPost, base + "/check-ins"},
		{http.MethodGet, photo},
		{http.MethodPatch, base + "/check-ins/" + friendCI.ID},
		{http.MethodDelete, base + "/check-ins/" + friendCI.ID},
	} {
		var b *strings.Reader
		ct := ""
		if req.method == http.MethodPost || req.method == http.MethodPatch {
			b, ct = strings.NewReader(`{}`), "application/json"
		} else {
			b = strings.NewReader("")
		}
		if st, code := send(t, friend, req.method, req.url, ct, b, nil); st != 404 || code != "CLUB_NOT_FOUND" {
			t.Fatalf("%s %s after leaving: %d %s", req.method, req.url, st, code)
		}
	}
	var mine []struct{ ID string }
	if st := sendList(t, friend, srv.URL+"/api/clubs", &mine); st != 200 || len(mine) != 0 {
		t.Fatalf("my clubs after leaving: %d %+v", st, mine)
	}
	if st, code := send(t, owner, http.MethodGet, base, "", nil, &club); st != 200 || club.MemberCount != 1 {
		t.Fatalf("owner sees %d members (%d %s), want 1", club.MemberCount, st, code)
	}

	// BR-M6 / E13: the check-in stays; joining again with the link works and
	// yesterday (before the new join) can't be backdated.
	var kept int64
	db.Raw("SELECT count(*) FROM check_ins WHERE public_id = ?", friendCI.ID).Scan(&kept)
	if kept != 1 {
		t.Fatal("the check-in of the member who left is gone")
	}
	if st, code := send(t, friend, http.MethodPost, join, "", nil, nil); st != 200 {
		t.Fatalf("rejoin: %d %s", st, code)
	}
	var today struct {
		Yesterday struct {
			CanBackdate bool `json:"canBackdate"`
		} `json:"yesterday"`
	}
	if st, code := send(t, friend, http.MethodGet, base+"/check-ins/today", "", nil, &today); st != 200 || today.Yesterday.CanBackdate {
		t.Fatalf("today after rejoin: %d %s %+v", st, code, today)
	}
	if res, err := friend.Get(photo); err != nil || res.StatusCode != http.StatusFound {
		t.Fatalf("photo after rejoining: %v %v", res.StatusCode, err)
	}
}

// sendList GETs a list endpoint and decodes data.items into out.
func sendList(t *testing.T, c *http.Client, url string, out any) int {
	t.Helper()
	res, err := c.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var env struct {
		Data struct {
			Items json.RawMessage `json:"items"`
		} `json:"data"`
	}
	if err := json.NewDecoder(res.Body).Decode(&env); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(env.Data.Items, out); err != nil {
		t.Fatal(err)
	}
	return res.StatusCode
}

func TestRemoveMemberEndToEnd(t *testing.T) {
	srv, db := newMembershipServer(t)
	owner := signUp(t, srv, "มายด์")
	friend := signUp(t, srv, "จูน")
	other := signUp(t, srv, "ต้น")
	outsider := signUp(t, srv, "คนนอก")

	var club struct {
		ID          string `json:"id"`
		InviteToken string `json:"inviteToken"`
		MemberCount int    `json:"memberCount"`
	}
	if st, code := send(t, owner, http.MethodPost, srv.URL+"/api/clubs", "application/json",
		strings.NewReader(`{"name":"วิ่งเช้า","emoji":"🏃","goalType":"daily","goalTarget":1}`), &club); st != 201 {
		t.Fatalf("create club: %d %s", st, code)
	}
	t.Cleanup(func() { db.Exec("DELETE FROM clubs WHERE public_id = ?", club.ID) })
	base := srv.URL + "/api/clubs/" + club.ID
	oldToken := club.InviteToken
	for _, c := range []*http.Client{friend, other} {
		if st, code := send(t, c, http.MethodPost, srv.URL+"/api/invites/"+oldToken+"/join", "", nil, nil); st != 200 {
			t.Fatalf("join: %d %s", st, code)
		}
	}

	type member struct {
		ID          string  `json:"id"`
		DisplayName string  `json:"displayName"`
		AvatarURL   *string `json:"avatarUrl"`
		Role        string  `json:"role"`
		JoinedOn    string  `json:"joinedOn"`
		IsMe        bool    `json:"isMe"`
	}
	var list []member
	if st := sendList(t, owner, base+"/members", &list); st != 200 || len(list) != 3 {
		t.Fatalf("members: %d %+v", st, list)
	}
	if list[0].Role != "owner" || !list[0].IsMe || list[1].DisplayName != "จูน" || len(list[1].JoinedOn) != 10 {
		t.Fatalf("members = %+v", list)
	}
	ownerID, friendID := list[0].ID, list[1].ID
	if st, code := send(t, outsider, http.MethodGet, base+"/members", "", nil, nil); st != 404 || code != "CLUB_NOT_FOUND" {
		t.Fatalf("outsider list: %d %s", st, code)
	}

	del := func(c *http.Client, userID string, reset bool) (int, string) {
		q := "false"
		if reset {
			q = "true"
		}
		return send(t, c, http.MethodDelete, base+"/members/"+userID+"?resetInvite="+q, "", nil, &club)
	}
	if st, code := del(other, friendID, true); st != 403 || code != "CLUB_OWNER_ONLY" {
		t.Fatalf("member removes: %d %s", st, code)
	}
	if st, code := del(outsider, friendID, true); st != 404 || code != "CLUB_NOT_FOUND" {
		t.Fatalf("outsider removes: %d %s", st, code)
	}
	if st, code := del(owner, ownerID, true); st != 403 || code != "CLUB_CANNOT_REMOVE_OWNER" {
		t.Fatalf("owner removes self: %d %s", st, code)
	}

	if st, code := del(owner, friendID, true); st != 200 || club.MemberCount != 2 || club.InviteToken == oldToken {
		t.Fatalf("remove with reset: %d %s %+v", st, code, club)
	}
	if st, code := del(owner, friendID, true); st != 404 || code != "MEMBER_NOT_FOUND" {
		t.Fatalf("remove again: %d %s", st, code)
	}
	for _, url := range []string{base, base + "/check-ins/today", base + "/members"} {
		if st, code := send(t, friend, http.MethodGet, url, "", nil, nil); st != 404 || code != "CLUB_NOT_FOUND" {
			t.Fatalf("removed member GET %s: %d %s", url, st, code)
		}
	}
	// The reset killed the old link (US-4.2 AC1), the new one works.
	if st, code := send(t, friend, http.MethodPost, srv.URL+"/api/invites/"+oldToken+"/join", "", nil, nil); st != 404 || code != "INVITE_INVALID" {
		t.Fatalf("old link after reset: %d %s", st, code)
	}
	if st, code := send(t, friend, http.MethodPost, srv.URL+"/api/invites/"+club.InviteToken+"/join", "", nil, nil); st != 200 {
		t.Fatalf("new link: %d %s", st, code)
	}
	// Without reset the removed member can use the same link again (US-5.2 AC4).
	keep := club.InviteToken
	if st, code := del(owner, friendID, false); st != 200 || club.InviteToken != keep {
		t.Fatalf("remove without reset: %d %s %+v", st, code, club)
	}
	if st, code := send(t, friend, http.MethodPost, srv.URL+"/api/invites/"+keep+"/join", "", nil, nil); st != 200 {
		t.Fatalf("rejoin with the kept link: %d %s", st, code)
	}
}
