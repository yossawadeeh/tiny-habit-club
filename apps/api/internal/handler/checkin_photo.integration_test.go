//go:build integration

package handler_test

import (
	"bytes"
	"encoding/json"
	"image"
	"image/png"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/cookiejar"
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

// Full HTTP stack for check-in photos: real Postgres + MinIO (ADR 0004).
func newCheckInPhotoServer(t *testing.T) (*httptest.Server, *gorm.DB) {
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
	routers.RegisterCheckInRoutes(r, handler.NewCheckInHandler(usecase.NewCheckInUsecase(cfg, clubs, repository.NewCheckInRepository(db), repository.NewActivityRepository(db), files, st, clock, zap.NewNop(), testEventLog(db, users, clock))), requireAuth)
	routers.RegisterFileRoutes(r, handler.NewFileHandler(usecase.NewFileUsecase(cfg, files, limits, st, clock, zap.NewNop())), requireAuth)
	srv := httptest.NewServer(r)
	t.Cleanup(srv.Close)
	return srv, db.Gorm()
}

// signUp registers a new user. The client doesn't follow redirects, so the
// test sees the photo route's 302 itself.
func signUp(t *testing.T, srv *httptest.Server, name string) *http.Client {
	t.Helper()
	jar, _ := cookiejar.New(nil)
	c := &http.Client{Jar: jar, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	email := "it-photo-" + utils.NewPublicID() + "@x.com"
	res, err := c.Post(srv.URL+"/api/auth/register", "application/json",
		strings.NewReader(`{"email":"`+email+`","password":"password1","passwordConfirm":"password1","displayName":"`+name+`"}`))
	if err != nil || res.StatusCode != 201 {
		t.Fatalf("register: %v %v", res.StatusCode, err)
	}
	res.Body.Close()
	return c
}

type photoEnvelope struct {
	Data struct {
		Item json.RawMessage `json:"item"`
	} `json:"data"`
	Error *struct{ Code string } `json:"error"`
}

func send(t *testing.T, c *http.Client, method, url, ctype string, body io.Reader, out any) (int, string) {
	t.Helper()
	req, _ := http.NewRequest(method, url, body)
	if ctype != "" {
		req.Header.Set("Content-Type", ctype)
	}
	res, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var env photoEnvelope
	_ = json.NewDecoder(res.Body).Decode(&env)
	if out != nil && env.Data.Item != nil {
		if err := json.Unmarshal(env.Data.Item, out); err != nil {
			t.Fatal(err)
		}
	}
	code := ""
	if env.Error != nil {
		code = env.Error.Code
	}
	return res.StatusCode, code
}

func multipartFileWith(t *testing.T, name string, data []byte, purpose string) (*bytes.Buffer, string) {
	t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	_ = w.WriteField("purpose", purpose)
	fw, err := w.CreateFormFile("file", name)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = fw.Write(data)
	_ = w.Close()
	return &buf, w.FormDataContentType()
}

func TestCheckInPhotoEndToEnd(t *testing.T) {
	srv, db := newCheckInPhotoServer(t)
	owner := signUp(t, srv, "มายด์")
	friend := signUp(t, srv, "บอส")
	outsider := signUp(t, srv, "คนนอก")

	var club struct {
		ID          string `json:"id"`
		InviteToken string `json:"inviteToken"`
	}
	if st, code := send(t, owner, http.MethodPost, srv.URL+"/api/clubs", "application/json",
		strings.NewReader(`{"name":"วิ่งเช้า","emoji":"🏃","goalType":"daily","goalTarget":1}`), &club); st != 201 {
		t.Fatalf("create club: %d %s", st, code)
	}
	t.Cleanup(func() { db.Exec("DELETE FROM clubs WHERE public_id = ?", club.ID) })
	if st, code := send(t, friend, http.MethodPost, srv.URL+"/api/invites/"+club.InviteToken+"/join", "", nil, nil); st != 200 && st != 201 {
		t.Fatalf("join: %d %s", st, code)
	}

	var pngBuf bytes.Buffer
	_ = png.Encode(&pngBuf, image.NewRGBA(image.Rect(0, 0, 2000, 1500)))
	body, ctype := multipartFileWith(t, "run.png", pngBuf.Bytes(), "checkin")
	var file struct {
		ID     string `json:"id"`
		Width  int    `json:"width"`
		Height int    `json:"height"`
	}
	if st, code := send(t, owner, http.MethodPost, srv.URL+"/api/files", ctype, body, &file); st != 201 || file.Width != 1280 || file.Height != 960 {
		t.Fatalf("upload: %d %s %+v", st, code, file)
	}

	// Someone else can't attach my file.
	if st, code := send(t, friend, http.MethodPost, srv.URL+"/api/clubs/"+club.ID+"/check-ins", "application/json",
		strings.NewReader(`{"fileId":"`+file.ID+`"}`), nil); st != 400 || code != "CHECKIN_FILE_INVALID" {
		t.Fatalf("friend attaching my file: %d %s", st, code)
	}

	var ci struct {
		ID       string `json:"id"`
		HasPhoto bool   `json:"hasPhoto"`
	}
	if st, code := send(t, owner, http.MethodPost, srv.URL+"/api/clubs/"+club.ID+"/check-ins", "application/json",
		strings.NewReader(`{"message":"วิ่งแล้ว","fileId":"`+file.ID+`"}`), &ci); st != 201 || !ci.HasPhoto {
		t.Fatalf("check in with photo: %d %s %+v", st, code, ci)
	}
	photo := srv.URL + "/api/clubs/" + club.ID + "/check-ins/" + ci.ID + "/photo"

	// A member is redirected to a 60-second presigned URL that serves the JPEG.
	res, err := friend.Get(photo)
	if err != nil || res.StatusCode != http.StatusFound || res.Header.Get("Cache-Control") != "no-store" {
		t.Fatalf("member photo: %v %v %q", res.StatusCode, err, res.Header.Get("Cache-Control"))
	}
	res.Body.Close()
	loc := res.Header.Get("Location")
	if !strings.Contains(loc, "X-Amz-Expires=60") {
		t.Fatalf("location = %q, want a 60-second presigned URL", loc)
	}
	img, err := http.Get(loc)
	if err != nil || img.StatusCode != 200 {
		t.Fatalf("fetch photo: %v %v", img.StatusCode, err)
	}
	raw, _ := io.ReadAll(img.Body)
	img.Body.Close()
	if cfg, format, err := image.DecodeConfig(bytes.NewReader(raw)); err != nil || format != "jpeg" || cfg.Width != 1280 {
		t.Fatalf("stored photo = %s %d %v", format, cfg.Width, err)
	}
	// The bucket stays private: the object without a signature is refused.
	plain := loc[:strings.Index(loc, "?")]
	if anon, _ := http.Get(plain); anon.StatusCode != http.StatusForbidden {
		t.Fatalf("unsigned GET = %d, want 403", anon.StatusCode)
	}

	// Outsiders, and members once they leave (E20), get 404.
	if st, code := send(t, outsider, http.MethodGet, photo, "", nil, nil); st != 404 || code != "CLUB_NOT_FOUND" {
		t.Fatalf("outsider: %d %s", st, code)
	}
	db.Exec(`UPDATE club_members SET left_at = now()
		WHERE left_at IS NULL AND club_id = (SELECT id FROM clubs WHERE public_id = ?)
		AND user_id <> (SELECT owner_id FROM clubs WHERE public_id = ?)`, club.ID, club.ID)
	if st, code := send(t, friend, http.MethodGet, photo, "", nil, nil); st != 404 || code != "CLUB_NOT_FOUND" {
		t.Fatalf("member who left: %d %s", st, code)
	}

	// Cancelling deletes the photo for good (US-6.3 AC2).
	if st, code := send(t, owner, http.MethodDelete, srv.URL+"/api/clubs/"+club.ID+"/check-ins/"+ci.ID, "", nil, nil); st != 200 {
		t.Fatalf("cancel: %d %s", st, code)
	}
	runCleanupFor(t, loc) // the worker's next round (task 032)
	if gone, _ := http.Get(loc); gone.StatusCode != http.StatusNotFound {
		t.Fatalf("photo still in storage after cancel: %d", gone.StatusCode)
	}
	var files int64
	db.Raw("SELECT count(*) FROM files WHERE public_id = ?", file.ID).Scan(&files)
	if files != 0 {
		t.Fatalf("files row still there after cancel")
	}
}
