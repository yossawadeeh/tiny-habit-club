//go:build integration

package storage_test

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"tiny-habit-club/api/infrastructure/config"
	"tiny-habit-club/api/third-party/storage"
)

// Runs the real aws-sdk-go-v2 client against the MinIO service from
// docker-compose (STORAGE_* in .env). MinIO enforces signatures, so these tests
// also cover BR-L "photos are visible only through short-lived presigned URLs".
// The smoke test against real AWS S3 is still needed before a demo (ADR 0001).
func newMinIO(t *testing.T) (storage.Storage, config.StorageConfig) {
	t.Helper()
	cfg, err := config.NewConfig()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Storage.Endpoint == "" {
		t.Fatal("STORAGE_ENDPOINT is empty: integration tests need MinIO from docker compose")
	}
	st, err := storage.NewS3Storage(cfg)
	if err != nil {
		t.Fatal(err)
	}
	return st, cfg.Storage
}

// uniqueKey keeps runs independent, since the bucket outlives a test run.
func uniqueKey(t *testing.T) string {
	return fmt.Sprintf("it/%s/%d.jpg", strings.ReplaceAll(t.Name(), "/", "_"), time.Now().UnixNano())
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
	st, _ := newMinIO(t)
	ctx := context.Background()
	key := uniqueKey(t)

	if err := st.Put(ctx, key, []byte("jpeg-bytes"), "image/jpeg"); err != nil {
		t.Fatal(err)
	}
	url, err := st.PresignGet(ctx, key, 15*time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if status, body := get(t, url); status != http.StatusOK || body != "jpeg-bytes" {
		t.Fatalf("presigned GET = %d %q", status, body)
	}

	if err := st.Delete(ctx, key); err != nil {
		t.Fatal(err)
	}
	if status, _ := get(t, url); status != http.StatusNotFound {
		t.Fatalf("after delete GET = %d, want 404", status)
	}
	if err := st.Delete(ctx, key); err != nil {
		t.Fatalf("deleting a missing key must not fail: %v", err)
	}
}

// BR-L: the bucket is private; an object cannot be read without a signature.
func TestBucketIsPrivate(t *testing.T) {
	st, sc := newMinIO(t)
	ctx := context.Background()
	key := uniqueKey(t)
	if err := st.Put(ctx, key, []byte("secret"), "image/jpeg"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Delete(ctx, key) })

	unsigned := strings.TrimRight(sc.Endpoint, "/") + "/" + sc.Bucket + "/" + key
	if status, body := get(t, unsigned); status != http.StatusForbidden {
		t.Fatalf("unsigned GET = %d %q, want 403", status, body)
	}
}

// BR-L: presigned URLs are short-lived; an expired one is refused.
func TestExpiredPresignedURLIsRefused(t *testing.T) {
	st, _ := newMinIO(t)
	ctx := context.Background()
	key := uniqueKey(t)
	if err := st.Put(ctx, key, []byte("secret"), "image/jpeg"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Delete(ctx, key) })

	url, err := st.PresignGet(ctx, key, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(2 * time.Second)
	if status, body := get(t, url); status != http.StatusForbidden {
		t.Fatalf("expired presigned GET = %d %q, want 403", status, body)
	}
}

// E21: deleting a club removes its photos in batches (S3 DeleteObjects).
func TestDeleteManyAgainstMinIO(t *testing.T) {
	st, _ := newMinIO(t)
	ctx := context.Background()
	base := uniqueKey(t)
	keys := make([]string, 1003) // two calls: 1000 + 3
	var urls []string
	for i := range keys {
		keys[i] = fmt.Sprintf("%s/%d.jpg", base, i)
	}
	sem := make(chan struct{}, 16)
	errs := make(chan error, len(keys))
	for _, k := range keys {
		sem <- struct{}{}
		go func() {
			defer func() { <-sem }()
			errs <- st.Put(ctx, k, []byte("x"), "image/jpeg")
		}()
	}
	for range keys {
		if err := <-errs; err != nil {
			t.Fatal(err)
		}
	}
	for _, k := range []string{keys[0], keys[999], keys[1002]} {
		url, err := st.PresignGet(ctx, k, time.Minute)
		if err != nil {
			t.Fatal(err)
		}
		if status, _ := get(t, url); status != http.StatusOK {
			t.Fatalf("before delete GET = %d", status)
		}
		urls = append(urls, url)
	}

	failed, err := st.DeleteMany(ctx, append(keys, base+"/missing.jpg"))
	if err != nil || len(failed) != 0 {
		t.Fatalf("failed=%d err=%v", len(failed), err)
	}
	for _, url := range urls {
		if status, _ := get(t, url); status != http.StatusNotFound {
			t.Fatalf("after delete GET = %d, want 404", status)
		}
	}
}
