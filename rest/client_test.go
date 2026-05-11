package rest

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/faizan2786/link"
)

func newTestServer(t *testing.T) (*httptest.Server, *link.Shortener) {
	t.Helper()

	// Use a discard logger to keep test output clean
	lg := slog.New(slog.NewTextHandler(io.Discard, nil))

	sh := link.NewShortener("")

	mux := http.NewServeMux()
	mux.HandleFunc("GET /", HealthCheckHandler)
	mux.HandleFunc("POST /shorten", ShortenHandler(lg, sh))
	mux.HandleFunc("GET /resolve/{key}", ResolveHandler(lg, sh))
	mux.HandleFunc("PUT /update/{key}", UpdateHandler(lg, sh))

	ts := httptest.NewServer(mux)
	return ts, sh
}

func TestClient(t *testing.T) {
	ts, sh := newTestServer(t)
	defer ts.Close()

	client := NewClient(ts.URL, ClientOptions{})
	ctx := context.Background()

	t.Run("HealthCheck", func(t *testing.T) {
		if err := client.HealthCheck(ctx); err != nil {
			t.Errorf("HealthCheck() error = %v; want nil", err)
		}
	})

	t.Run("Shorten and Resolve", func(t *testing.T) {
		// 1. Shorten
		targetURL := "http://example.com"
		customKey := link.Key("mycustomkey")
		ln := link.Link{RawURL: targetURL, Key: customKey}

		key, err := client.Shorten(ctx, ln)
		if err != nil {
			t.Fatalf("Shorten() error = %v; want nil", err)
		}
		if key != customKey {
			t.Errorf("Shorten() key = %v; want %v", key, customKey)
		}

		// 2. Resolve
		resolved, err := client.Resolve(ctx, key)
		if err != nil {
			t.Fatalf("Resolve() error = %v; want nil", err)
		}
		if resolved.RawURL != targetURL {
			t.Errorf("Resolve() link URL = %v; want %v", resolved.RawURL, targetURL)
		}
	})

	t.Run("Update", func(t *testing.T) {
		key := link.Key("updatekey")
		// Manually seed the shortener since we are testing the Client's Update method
		sh.Shorten(link.Link{RawURL: "http://old.com", Key: key})

		newURL := "http://new.com"
		err := client.Update(ctx, key, link.Link{RawURL: newURL})
		if err != nil {
			t.Fatalf("Update() error = %v; want nil", err)
		}

		// Verify update worked by resolving
		resolved, _ := sh.Resolve(key)
		if resolved.RawURL != newURL {
			t.Errorf("Resolve after Update: link URL = %v; want %v", resolved.RawURL, newURL)
		}
	})

	t.Run("Resolve Non-Existent", func(t *testing.T) {
		_, err := client.Resolve(ctx, "nonexistent")
		if err == nil {
			t.Error("Resolve() error = nil; want non-nil for missing key")
		}
	})
}
