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
	"github.com/johannesboyne/gofakes3"
	"github.com/johannesboyne/gofakes3/backend/s3mem"
	"go.uber.org/zap"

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

// Full HTTP stack: gin routes + real Postgres + in-process S3-compatible server.
func newProfileServer(t *testing.T) *httptest.Server {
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
	backend := s3mem.New()
	if err := backend.CreateBucket("it-bucket"); err != nil {
		t.Fatal(err)
	}
	s3srv := httptest.NewServer(gofakes3.New(backend).Server())
	t.Cleanup(s3srv.Close)
	cfg.Storage = config.StorageConfig{Endpoint: s3srv.URL, Region: "ap-southeast-1", Bucket: "it-bucket", AccessKey: "k", SecretKey: "s", UsePathStyle: true}
	st, err := storage.NewS3Storage(cfg)
	if err != nil {
		t.Fatal(err)
	}

	clock := utils.NewSystemClock()
	users := repository.NewUserRepository(db)
	auth, err := usecase.NewAuthUsecase(cfg, users, repository.NewSessionRepository(db), repository.NewLoginAttemptRepository(db), clock, events.NewSessionRevocations(), token.NewTokenIssuer(cfg))
	if err != nil {
		t.Fatal(err)
	}
	profile := usecase.NewProfileUsecase(users, repository.NewRateLimitRepository(db), st, clock, zap.NewNop())
	requireAuth := middlewares.NewRequireAuth(auth)
	r := engine.New()
	routers.RegisterAuthRoutes(r, handler.NewAuthHandler(auth, profile, cfg), requireAuth)
	routers.RegisterProfileRoutes(r, handler.NewProfileHandler(profile), requireAuth)
	srv := httptest.NewServer(r)
	t.Cleanup(srv.Close)
	return srv
}

type userBody struct {
	Data struct {
		Item struct {
			DisplayName string  `json:"displayName"`
			AvatarURL   *string `json:"avatarUrl"`
		} `json:"item"`
	} `json:"data"`
	Error *struct{ Code string } `json:"error"`
}

func decode(t *testing.T, res *http.Response) userBody {
	t.Helper()
	defer res.Body.Close()
	var b userBody
	if err := json.NewDecoder(res.Body).Decode(&b); err != nil {
		t.Fatal(err)
	}
	return b
}

func multipartFile(t *testing.T, name string, data []byte) (*bytes.Buffer, string) {
	t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	fw, err := w.CreateFormFile("file", name)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = fw.Write(data)
	_ = w.Close()
	return &buf, w.FormDataContentType()
}

func TestProfileAvatarEndToEnd(t *testing.T) {
	srv := newProfileServer(t)
	jar, _ := cookiejar.New(nil)
	client := &http.Client{Jar: jar}
	email := "it-avatar-" + utils.NewPublicID() + "@x.com"

	res, err := client.Post(srv.URL+"/api/auth/register", "application/json",
		strings.NewReader(`{"email":"`+email+`","password":"password1","passwordConfirm":"password1","displayName":"มายด์"}`))
	if err != nil || res.StatusCode != 201 {
		t.Fatalf("register: %v %v", res.StatusCode, err)
	}
	if b := decode(t, res); b.Data.Item.AvatarURL != nil {
		t.Fatal("new user should have no avatar")
	}

	var pngBuf bytes.Buffer
	_ = png.Encode(&pngBuf, image.NewRGBA(image.Rect(0, 0, 500, 300)))
	body, ctype := multipartFile(t, "me.png", pngBuf.Bytes())
	req, _ := http.NewRequest(http.MethodPut, srv.URL+"/api/profile/avatar", body)
	req.Header.Set("Content-Type", ctype)
	res, err = client.Do(req)
	if err != nil || res.StatusCode != 200 {
		t.Fatalf("upload: %v %v", res.StatusCode, err)
	}
	up := decode(t, res)
	if up.Data.Item.AvatarURL == nil || !strings.Contains(*up.Data.Item.AvatarURL, "X-Amz-Expires=900") {
		t.Fatalf("avatarUrl = %v, want a 15-minute presigned URL", up.Data.Item.AvatarURL)
	}

	img, err := http.Get(*up.Data.Item.AvatarURL)
	if err != nil || img.StatusCode != 200 {
		t.Fatalf("fetch avatar: %v %v", img.StatusCode, err)
	}
	raw, _ := io.ReadAll(img.Body)
	img.Body.Close()
	cfg, format, err := image.DecodeConfig(bytes.NewReader(raw))
	if err != nil || format != "jpeg" || cfg.Width != 256 || cfg.Height != 256 {
		t.Fatalf("stored avatar = %s %dx%d %v, want jpeg 256x256", format, cfg.Width, cfg.Height, err)
	}

	me := decode(t, mustGet(t, client, srv.URL+"/api/auth/me"))
	if me.Data.Item.AvatarURL == nil {
		t.Fatal("/me should include avatarUrl")
	}

	body, ctype = multipartFile(t, "photo.jpg", []byte("definitely not a jpeg"))
	req, _ = http.NewRequest(http.MethodPut, srv.URL+"/api/profile/avatar", body)
	req.Header.Set("Content-Type", ctype)
	res, _ = client.Do(req)
	if b := decode(t, res); res.StatusCode != 400 || b.Error == nil || b.Error.Code != "AVATAR_TYPE" {
		t.Fatalf("fake jpg: %d %+v", res.StatusCode, b.Error)
	}

	req, _ = http.NewRequest(http.MethodDelete, srv.URL+"/api/profile/avatar", nil)
	res, _ = client.Do(req)
	if b := decode(t, res); res.StatusCode != 200 || b.Data.Item.AvatarURL != nil {
		t.Fatalf("delete: %d %+v", res.StatusCode, b.Data.Item)
	}
	if gone, _ := http.Get(*up.Data.Item.AvatarURL); gone.StatusCode != 404 {
		t.Fatalf("old avatar still served: %d", gone.StatusCode)
	}
}

func TestProfileRoutesRequireLogin(t *testing.T) {
	srv := newProfileServer(t)
	req, _ := http.NewRequest(http.MethodPatch, srv.URL+"/api/profile", strings.NewReader(`{"displayName":"x"}`))
	req.Header.Set("Content-Type", "application/json")
	res, err := http.DefaultClient.Do(req)
	if err != nil || res.StatusCode != 401 {
		t.Fatalf("got %v %v, want 401", res.StatusCode, err)
	}
}

func mustGet(t *testing.T, c *http.Client, url string) *http.Response {
	t.Helper()
	res, err := c.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	return res
}
