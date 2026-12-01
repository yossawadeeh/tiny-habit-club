package storage_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/johannesboyne/gofakes3"
	"github.com/johannesboyne/gofakes3/backend/s3mem"

	"tiny-habit-club/api/infrastructure/config"
	"tiny-habit-club/api/third-party/storage"
)

// Runs the real aws-sdk-go-v2 client against an in-process S3-compatible
// server (gofakes3). It checks the S3 protocol wiring; it is not a substitute
// for the smoke test against real AWS S3 (ADR 0001).
func newFakeS3(t *testing.T) (storage.Storage, *httptest.Server) {
	t.Helper()
	backend := s3mem.New()
	if err := backend.CreateBucket("test-bucket"); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(gofakes3.New(backend).Server())
	t.Cleanup(srv.Close)
	cfg := &config.Config{Storage: config.StorageConfig{
		Endpoint: srv.URL, Region: "ap-southeast-1", Bucket: "test-bucket",
		AccessKey: "test", SecretKey: "test", UsePathStyle: true,
	}}
	st, err := storage.NewS3Storage(cfg)
	if err != nil {
		t.Fatal(err)
	}
	return st, srv
}

func get(t *testing.T, url string) (int, string) {
	t.Helper()
	res, err := http.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	return res.StatusCode, string(b)
}

func TestPutPresignAndDelete(t *testing.T) {
	st, srv := newFakeS3(t)
	ctx := context.Background()
	key := "avatars/u1/a.jpg"

	if err := st.Put(ctx, key, []byte("jpeg-bytes"), "image/jpeg"); err != nil {
		t.Fatal(err)
	}
	url, err := st.PresignGet(ctx, key, 15*time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if status, body := get(t, url); status != 200 || body != "jpeg-bytes" {
		t.Fatalf("presigned GET = %d %q", status, body)
	}
	if status, _ := get(t, srv.URL+"/test-bucket/"+key+"?unsigned=1"); status == 200 {
		t.Log("note: gofakes3 does not enforce auth; private access is verified in the real-S3 smoke test")
	}

	if err := st.Delete(ctx, key); err != nil {
		t.Fatal(err)
	}
	if status, _ := get(t, url); status != 404 {
		t.Fatalf("after delete GET = %d, want 404", status)
	}
	if err := st.Delete(ctx, key); err != nil {
		t.Fatalf("deleting a missing key must not fail: %v", err)
	}
}

func TestNewS3StorageRequiresBucket(t *testing.T) {
	if _, err := storage.NewS3Storage(&config.Config{}); err == nil {
		t.Fatal("expected error without STORAGE_BUCKET")
	}
}
