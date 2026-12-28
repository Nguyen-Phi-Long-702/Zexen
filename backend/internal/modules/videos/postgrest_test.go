//go:build integration

package videos

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/lestrrat-go/jwx/v2/jwa"
	"github.com/lestrrat-go/jwx/v2/jwk"
	"github.com/lestrrat-go/jwx/v2/jws"

	"zexen/internal/config"
	"zexen/internal/lib/cloudinary"
	"zexen/internal/middleware"
)

func TestPostgRESTUpload(t *testing.T) {
	crash := func(stage string) {
		if os.Getenv("KILL_STAGE") == stage {
			if err := syscall.Kill(os.Getpid(), syscall.SIGKILL); err != nil {
				panic("kill failed")
			}
		}
	}
	private, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	key, err := jwk.FromRaw(private)
	if err != nil || key.Set(jwk.KeyIDKey, "fixture") != nil || key.Set(jwk.AlgorithmKey, jwa.ES256) != nil {
		t.Fatal("fixture key")
	}
	pub, err := key.PublicKey()
	if err != nil {
		t.Fatal(err)
	}
	target, _ := url.Parse("http://127.0.0.1:3000")
	proxy := httputil.NewSingleHostReverseProxy(target)
	db := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/auth/v1/.well-known/jwks.json" {
			_ = json.NewEncoder(w).Encode(map[string]any{"keys": []jwk.Key{pub}})
			return
		}
		r.URL.Path = strings.TrimPrefix(r.URL.Path, "/rest/v1")
		r.Header.Set("Authorization", "Bearer "+os.Getenv("RUNNER_JWT"))
		proxy.ServeHTTP(w, r)
		if r.URL.Path == "/rpc/complete_upload" {
			crash("after_commit")
		}
	}))
	defer db.Close()
	raw, _ := json.Marshal(map[string]any{"iss": db.URL + "/auth/v1", "sub": fixtureID,
		"session_id": fixtureID, "exp": time.Now().Unix() + 60, "aud": "authenticated", "role": "authenticated"})
	token, err := jws.Sign(raw, jws.WithKey(jwa.ES256, key))
	if err != nil {
		t.Fatal(err)
	}
	cfg := config.Config{URL: db.URL, Key: "test", Publishable: "test", CloudName: "fixture", CloudKey: "test", CloudSecret: "test"}
	var calls atomic.Int32
	handler := uploadHandler(cfg, middleware.NewLimiter(), func(_ context.Context, _ config.Config, kind, id string, _ int64, src io.Reader, _ func()) (cloudinary.Asset, int64, error) {
		crash("reserved")
		calls.Add(1)
		n, err := io.Copy(io.Discard, src)
		crash("received")
		a := cloudinary.Asset{ID: id, Resource: kind, AssetID: kind, Version: 1, Bytes: n, Width: 360, Height: 640, Format: "jpg"}
		if kind == "video" {
			a.Video, a.Duration, a.Format = &cloudinary.Codec{Codec: "h264"}, 60, "mp4"
		}
		return a, n, err
	}, func(_ context.Context, _ string, v, c cloudinary.Asset) (cloudinary.Delivery, error) {
		const base = "https://res.cloudinary.com/fixture/"
		crash("before_commit")
		return cloudinary.Delivery{Video: base+"video/upload/fl_original/v1/"+v.ID+".mp4",
			Thumbnail: base+"image/upload/fl_original/v1/"+c.ID+".jpg"}, nil
	})
	for _, want := range []int{201,200,400,409,422} {
		order := "hashtags caption thumbnail video"
		if want == 400 {
			order += " other"
		}
		req := fixture(t, order)
		if id := os.Getenv("CRASH_ID"); id != "" {
			req.Header.Set("Idempotency-Key", id)
		}
		req.Header.Set("Authorization", "Bearer "+string(token))
		if want == 409 {
			req.Header.Set("X-Video-SHA256",hash("wrong"))
		}
		if want == 422 {
			req.Header.Add("X-Video-Bytes","1")
		}
		w := recorder{httptest.NewRecorder()}
		handler(w,req)
		if w.Code != want || calls.Load()!=2 {
			t.Fatalf("want %d got %d calls %d",want,w.Code,calls.Load())
		}
	}
	req := httptest.NewRequest("GET","/api/v1/uploads/"+fixtureID,nil)
	req.SetPathValue("id",fixtureID)
	req.Header.Set("Authorization","Bearer "+string(token))
	w := httptest.NewRecorder()
	Status(cfg,middleware.NewLimiter())(w,req)
	if w.Code!=200 || !strings.Contains(w.Body.String(),"SUCCEEDED") || strings.Contains(w.Body.String(),"https://") {
		t.Fatalf("status %d",w.Code)
	}
	var status uploadStatus
	if json.Unmarshal(w.Body.Bytes(), &status) != nil || status.VideoID == nil {
		t.Fatal("missing video ID")
	}
	mux := http.NewServeMux()
	limiter := middleware.NewLimiter()
	manage := Manage(cfg, limiter)
	mux.HandleFunc("GET /api/v1/videos/{id}", manage)
	mux.HandleFunc("GET /api/v1/users/{id}/videos", manage)
	mux.HandleFunc("GET /api/v1/feed", Feed(cfg, limiter))
	for range 2 {
		req = httptest.NewRequest("GET", "/api/v1/feed?creation_id="+fixtureID, nil)
		req.Header.Set("Authorization", "Bearer "+string(token))
		w = httptest.NewRecorder()
		limiter.Public(mux).ServeHTTP(w, req)
		var page feedPage
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &page) != nil || page.Videos == nil ||
			page.Mode != "hybrid" || strings.Contains(w.Body.String(), "session_id") ||
			strings.Contains(w.Body.String(), *status.VideoID) {
			t.Fatalf("feed read %d", w.Code)
		}
	}
	for _, path := range []string{"videos/" + *status.VideoID, "users/me/videos?limit=1&status=PUBLISHED"} {
		req = httptest.NewRequest("GET", "/api/v1/"+path, nil)
		req.Header.Set("Authorization", "Bearer "+string(token))
		w = httptest.NewRecorder()
		limiter.Public(mux).ServeHTTP(w, req)
		if w.Code != 200 || !strings.Contains(w.Body.String(), *status.VideoID) ||
			strings.Contains(w.Body.String(), "attempt_assets") || strings.Contains(w.Body.String(), "provider_subject") {
			t.Fatalf("video read %d", w.Code)
		}
	}
}

const fixtureID = key
