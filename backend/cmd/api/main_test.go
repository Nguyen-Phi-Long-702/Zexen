package main

import (
	"bytes"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"zexen/internal/config"
)

const policy = `{"version":"unreviewed","upload_allowed":false,"playback_allowed":false,"lease_ttl_seconds":60}`

func TestConfig(t *testing.T) {
	t.Setenv("PORT", "10000")
	t.Setenv("SUPABASE_URL", "https://example.supabase.co")
	t.Setenv("SUPABASE_SECRET_KEY", "sb_secret_dummy")
	cfg, err := config.Load()
	if err != nil || cfg.Addr != "0.0.0.0:10000" || cfg.Key == "" {
		t.Fatal("valid settings rejected")
	}
	for _, url := range []string{"", "http://other.supabase.co", "https://other.supabase.co/path", "https://a.supabase.co@evil.invalid"} {
		t.Setenv("SUPABASE_URL", url)
		if cfg, _ := config.Load(); cfg.Key != "" {
			t.Fatal("unsafe origin")
		}
	}
	t.Setenv("PORT", "65536")
	if _, err := config.Load(); err == nil {
		t.Fatal("invalid port")
	}
}

func TestProbes(t *testing.T) {
	var logs bytes.Buffer
	old := slog.Default()
	defer slog.SetDefault(old)
	slog.SetDefault(slog.New(slog.NewJSONHandler(&logs, nil)))
	const key = "dummy-credential"
	const diagnostic = "private-sql"
	var calls atomic.Int32
	db := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.Method != "POST" || r.URL.Path != "/rest/v1/rpc/get_runtime_policy" ||
			r.Header.Get("apikey") != key || r.Header.Get("Authorization") != "" {
			t.Error("wrong RPC boundary")
		}
		_, _ = io.WriteString(w, policy)
	}))
	defer db.Close()
	probe := func(cfg config.Config, path string, status int, want string) {
		t.Helper()
		r := httptest.NewRequest("GET", "/api/v1/"+path, nil)
		r.Header.Set("Authorization", key)
		w := httptest.NewRecorder()
		server(cfg).Handler.ServeHTTP(w, r)
		body := w.Body.String()
		cache := "no-store"
		if strings.HasPrefix(path, "uploads/") || path == "feed" || path == "feed/popular" {
			cache = "private, no-store"
		}
		if w.Code != status || w.Header().Get("Cache-Control") != cache ||
			!strings.Contains(body, want) || strings.Contains(body, key) || strings.Contains(body, diagnostic) {
			t.Fatalf("%s: expected %d and safe envelope, got %d", path, status, w.Code)
		}
		if status >= 400 && !strings.Contains(body, `"request_id":"`) {
			t.Error("missing request id")
		}
	}
	cfg := config.Config{URL: db.URL, Key: key}
	upload := httptest.NewRequest("POST", "/api/v1/videos/upload", nil)
	denied := httptest.NewRecorder()
	server(cfg).Handler.ServeHTTP(denied, upload)
	if denied.Code != 401 || denied.Header().Get("Cache-Control") != "private, no-store" || !strings.Contains(denied.Body.String(), "INVALID_TOKEN") {
		t.Fatal("anonymous upload")
	}
	probe(cfg, "health", 200, `{"status":"ok"}`)
	probe(cfg, "uploads/24a7162f-1720-4726-a5f4-d58519d1e434", 401, "INVALID_TOKEN")
	probe(cfg, "missing", 404, "NOT_FOUND")
	probe(cfg, "feed", 401, "INVALID_TOKEN")
	probe(cfg, "feed/popular", 401, "INVALID_TOKEN")
	probe(cfg, "ready?x=a", 422, "VALIDATION_ERROR")
	probe(config.Config{URL: db.URL}, "ready", 503, "SERVICE_UNAVAILABLE")
	if calls.Load() != 0 {
		t.Fatal("unexpected dependency access")
	}
	probe(cfg, "ready", 200, `{"status":"ready","runtime_policy":`+policy+"}")
	if calls.Load() != 1 {
		t.Fatal("expected exactly one RPC")
	}
	review := strings.ReplaceAll(strings.Replace(policy, "unreviewed", "24a7162f-1720-4726-a5f4-d58519d1e434", 1), "false", "true")
	reviewed := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, review)
	}))
	defer reviewed.Close()
	probe(config.Config{URL: reviewed.URL, Key: key}, "ready", 200, review)
	for _, tc := range []struct {
		status int
		body   string
	}{
		{401, diagnostic}, {500, policy}, {302, ""}, {200, `{"error":"private-sql"}`},
		{200, "{}"}, {200, "{"}, {200, policy + "{}"}, {200, strings.Replace(policy, "false", "true", 1)},
		{200, strings.Replace(policy, "unreviewed", "invalid", 1)},
		{200, policy + strings.Repeat(" ", (2<<20)+1-len(policy))},
	} {
		bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Location", db.URL)
			w.WriteHeader(tc.status)
			_, _ = io.WriteString(w, tc.body)
		}))
		probe(config.Config{URL: bad.URL, Key: key}, "ready", 503, "SERVICE_UNAVAILABLE")
		bad.Close()
	}
	db.Close()
	probe(cfg, "ready", 503, "SERVICE_UNAVAILABLE")
	if strings.Contains(logs.String(), key) || strings.Contains(logs.String(), diagnostic) {
		t.Fatal("sensitive log")
	}
	t.Log(logs.String())
}

func TestDependencyTimeout(t *testing.T) {
	db := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		select {
		case <-r.Context().Done():
		case <-time.After(6 * time.Second):
			_, _ = io.WriteString(w, policy)
		}
	}))
	defer db.Close()
	w := httptest.NewRecorder()
	start := time.Now()
	server(config.Config{URL: db.URL, Key: "dummy"}).Handler.ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/ready", nil))
	if d := time.Since(start); w.Code != 503 || d < 2900*time.Millisecond || d > 5*time.Second {
		t.Fatalf("got %d in %v", w.Code, d)
	}
}

func TestSessionRoutes(t *testing.T) {
	h := server(config.Config{}).Handler
	const body = `{"session_id":"11111111-1111-4111-8111-111111111111","refresh_token":"secret"}`
	for _, tc := range []struct {
		path, data string
		want       int
	}{
		{"logout", "", 401},
		{"logout", "{}", 422},
		{"refresh", body, 503},
		{"refresh", body+"{}", 400},
		{"refresh", strings.Replace(body, "refresh_token", "Refresh_token", 1), 422},
		{"refresh", strings.Replace(body, "\"secret\"", "null", 1), 422},
		{"refresh", strings.Replace(body, "\"secret\"", "4", 1), 422},
		{"refresh", body[:len(body)-1]+`,"refresh_token":"extra"}`, 422},
		{"refresh", body[:len(body)-1]+`,"notice_version":"old"}`, 422},
		{"refresh", body[:len(body)-1]+`,"provider":"EMAIL"}`, 422},
		{"refresh?who=me", body, 422},
		{"refresh?"+strings.Repeat("a", 4097), body, 414},
		{"refresh", body+strings.Repeat(" ", 65536-len(body)), 503},
		{"refresh", body+strings.Repeat(" ", 65537-len(body)), 413},
	} {
		r := httptest.NewRequest("POST", "/api/v1/auth/"+tc.path, strings.NewReader(tc.data))
		w := httptest.NewRecorder()
		h.ServeHTTP(sessionWriter{w}, r)
		if w.Code != tc.want || !strings.Contains(w.Body.String(), "request_id") ||
			strings.Contains(w.Body.String(), "secret") || w.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("expected %d got %d", tc.want, w.Code)
		}
	}
}

type sessionWriter struct{ *httptest.ResponseRecorder }

func (sessionWriter) SetReadDeadline(time.Time) error { return nil }
