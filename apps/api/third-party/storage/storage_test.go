package storage_test

import (
	"context"
	"encoding/xml"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"

	"tiny-habit-club/api/infrastructure/config"
	"tiny-habit-club/api/third-party/storage"
)

func TestNewS3StorageRequiresBucket(t *testing.T) {
	if _, err := storage.NewS3Storage(&config.Config{}); err == nil {
		t.Fatal("expected error without STORAGE_BUCKET")
	}
}

// fakeS3 answers S3 DeleteObjects: keys starting with "fail/" come back in
// <Error>, the rest in <Deleted>. It records how many keys each call carried.
func fakeS3(t *testing.T) (storage.Storage, func() []int) {
	t.Helper()
	var mu sync.Mutex
	var batches []int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || !r.URL.Query().Has("delete") {
			http.Error(w, "unexpected "+r.Method+" "+r.URL.String(), http.StatusBadRequest)
			return
		}
		var req struct {
			Objects []struct{ Key string } `xml:"Object"`
		}
		if err := xml.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		mu.Lock()
		batches = append(batches, len(req.Objects))
		mu.Unlock()
		var b strings.Builder
		b.WriteString(`<?xml version="1.0" encoding="UTF-8"?><DeleteResult xmlns="http://s3.amazonaws.com/doc/2006-03-01/">`)
		for _, o := range req.Objects {
			if strings.HasPrefix(o.Key, "fail/") {
				fmt.Fprintf(&b, "<Error><Key>%s</Key><Code>AccessDenied</Code><Message>denied</Message></Error>", o.Key)
			} else {
				fmt.Fprintf(&b, "<Deleted><Key>%s</Key></Deleted>", o.Key)
			}
		}
		b.WriteString("</DeleteResult>")
		w.Header().Set("Content-Type", "application/xml")
		_, _ = w.Write([]byte(b.String()))
	}))
	t.Cleanup(srv.Close)
	st, err := storage.NewS3Storage(&config.Config{Storage: config.StorageConfig{
		Endpoint: srv.URL, Region: "us-east-1", Bucket: "b", AccessKey: "k", SecretKey: "s", UsePathStyle: true,
	}})
	if err != nil {
		t.Fatal(err)
	}
	return st, func() []int {
		mu.Lock()
		defer mu.Unlock()
		return slices.Clone(batches)
	}
}

func TestDeleteManySendsAtMost1000KeysPerCall(t *testing.T) {
	st, batches := fakeS3(t)
	keys := make([]string, 2001)
	for i := range keys {
		keys[i] = fmt.Sprintf("checkins/%d.jpg", i)
	}
	failed, err := st.DeleteMany(context.Background(), keys)
	if err != nil || len(failed) != 0 {
		t.Fatalf("failed=%v err=%v", failed, err)
	}
	if got := batches(); !slices.Equal(got, []int{1000, 1000, 1}) {
		t.Fatalf("batches = %v, want [1000 1000 1]", got)
	}
}

func TestDeleteManyReportsTheKeysS3Refused(t *testing.T) {
	st, _ := fakeS3(t)
	failed, err := st.DeleteMany(context.Background(), []string{"ok/1.jpg", "fail/2.jpg", "ok/3.jpg", "fail/4.jpg"})
	if err != nil {
		t.Fatal(err)
	}
	want := []storage.DeleteFailure{{Key: "fail/2.jpg", Reason: "AccessDenied: denied"}, {Key: "fail/4.jpg", Reason: "AccessDenied: denied"}}
	if !slices.Equal(failed, want) {
		t.Fatalf("failed = %v, want %v", failed, want)
	}
}

func TestDeleteManyReportsEveryKeyOfACallThatFailed(t *testing.T) {
	st, batches := fakeS3(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	keys := []string{"a.jpg", "b.jpg"}
	failed, err := st.DeleteMany(ctx, keys)
	if err == nil || len(failed) != 2 || failed[0].Key != "a.jpg" || failed[1].Key != "b.jpg" ||
		!strings.Contains(failed[0].Reason, "context canceled") {
		t.Fatalf("failed=%v err=%v, want every key with the call's error and an error", failed, err)
	}
	if len(batches()) != 0 {
		t.Fatal("a cancelled context still reached S3")
	}
	if failed, err := st.DeleteMany(context.Background(), nil); err != nil || failed != nil {
		t.Fatalf("no keys: failed=%v err=%v", failed, err)
	}
}
