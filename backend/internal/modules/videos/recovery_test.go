package videos

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"zexen/internal/config"
	"zexen/internal/lib/cloudinary"
	"zexen/internal/modules/auth"
)

func TestRestartBeforeCommit(t *testing.T) {
	if origin := os.Getenv("FIXTURE_RPC"); origin != "" {
		if !strings.HasPrefix(origin, "http://127.0.0.1:") {
			t.Fatal("unexpected fixture origin")
		}
		a := attempt{key: key, actor: auth.Principal{UserID: key, SessionID: key},
			cfg: config.Config{URL: origin, Key: "test", CloudName: "test", CloudKey: "test", CloudSecret: "test"}}
		a.send = func(_ context.Context, _ config.Config, kind, id string, _ int64, src io.Reader, _ func()) (cloudinary.Asset, int64, error) {
			n, err := io.Copy(io.Discard, src)
			return cloudinary.Asset{ID: id, Resource: kind, Version: 1, Bytes: n}, n, err
		}
		a.inspect = func(context.Context, string, cloudinary.Asset, cloudinary.Asset) (cloudinary.Delivery, error) {
			return cloudinary.Delivery{Video: "video", Thumbnail: "thumbnail"}, nil
		}
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		req := fixture(t, "caption hashtags video thumbnail").WithContext(ctx)
		res, failure := a.run(recorder{httptest.NewRecorder()}, req)
		if failure != nil || res.Code != "PENDING" || a.token != "" {
			t.Fatal("restart should only replay")
		}
		return
	}

	var claims, reads atomic.Int32
	commit := make(chan struct{}, 1)
	db := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch strings.TrimPrefix(r.URL.Path, "/rest/v1/rpc/") {
		case "upload_access", "upload_progress":
			_, _ = io.WriteString(w, `{"code":"OK"}`)
		case "reserve_upload":
			if claims.Add(1) == 1 {
				_, _ = fmt.Fprintf(w, `{"code":"OK","token":"%s"}`, key)
			} else {
				_, _ = io.WriteString(w, `{"code":"REPLAY"}`)
			}
		case "complete_upload":
			var args struct {
				Token  *string `json:"p_token"`
				Result usage   `json:"p_result"`
			}
			if json.NewDecoder(r.Body).Decode(&args) != nil {
				t.Error("invalid body")
				return
			}
			if args.Token != nil {
				const base = "zexen/" + key + "/" + key + "/"
				if *args.Token != key || args.Result.Calls != 2 || args.Result.Delivery == nil ||
					args.Result.Video == nil || args.Result.Video.ID != base+"video" ||
					args.Result.Thumbnail == nil || args.Result.Thumbnail.ID != base+"thumbnail" {
					t.Error("inventory mismatch")
				}
				commit <- struct{}{}
				select {
				case <-r.Context().Done():
				case <-time.After(10 * time.Second):
					t.Error("connection still open")
				}
				return
			}
			if args.Result.Calls != 0 || args.Result.Spent != 0 {
				t.Error("sent after restart")
			}
			reads.Add(1)
			_, _ = fmt.Fprintf(w, `{"code":"PENDING","video_id":"%s","status":"UPLOADING","embedding_status":"PENDING"}`, key)
		default:
			t.Error("unexpected RPC")
		}
	}))
	defer db.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	child := func() *exec.Cmd {
		cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestRestartBeforeCommit$")
		cmd.Env = append(os.Environ(), "FIXTURE_RPC="+db.URL)
		return cmd
	}
	first := child()
	if err := first.Start(); err != nil {
		t.Fatal(err)
	}
	select {
	case <-commit:
		if err := first.Process.Kill(); err != nil {
			t.Fatal(err)
		}
	case <-ctx.Done():
		t.Fatal("no attempt to commit")
	}
	if first.Wait() == nil {
		t.Fatal("upload survived kill")
	}
	if out, err := child().CombinedOutput(); err != nil || claims.Load() != 2 || reads.Load() != 1 {
		t.Fatalf("restart %v %s", err, out)
	}
}
