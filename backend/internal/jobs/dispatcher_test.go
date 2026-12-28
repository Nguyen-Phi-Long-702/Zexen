package jobs

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"zexen/internal/config"
)

const fixture = "24a7162f-1720-4726-a5f4-d58519d1e434"

func TestCoalesceAndLimits(t *testing.T) {
	for _, admin := range []bool{false,true} {
		var claims, deletes, finishes atomic.Int32
		started, release := make(chan struct{}), make(chan struct{})
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/rest/v1/rpc/claim_cleanup":
				if claims.Add(1)==1 {
					close(started)
					<-release
				}
				_ = json.NewEncoder(w).Encode(job{ID:fixture,Token:fixture,Safe:true,Target:"AUTH_USER",AuthID:fixture,Key:"supabase/"+fixture})
			case "/auth/v1/admin/users/"+fixture:
				if r.Method=="DELETE" {
					deletes.Add(1)
					w.WriteHeader(204)
				} else {
					_ = json.NewEncoder(w).Encode(map[string]string{"id":fixture})
				}
			case "/rest/v1/rpc/check_cleanup":
				_, _ = io.WriteString(w,"true")
			case "/rest/v1/rpc/finish_cleanup":
				var args map[string]any
				if json.NewDecoder(r.Body).Decode(&args)!=nil || args["p_result"]!="DESTROYED" {
					t.Error("incorrect completion")
				}
				finishes.Add(1)
				_, _ = io.WriteString(w,"true")
			default:
				t.Error("unexpected request")
			}
		}))
		d := New(config.Config{URL:s.URL,Key:"test"})
		d.Trigger(admin)
		select {
		case <-started:
		case <-time.After(5*time.Second):
			t.Fatal("startup stalled")
		}
		for range 50 {
			d.Trigger(!admin)
		}
		close(release)
		d.wg.Wait()
		d.Close()
		d.Trigger(true)
		s.Close()
		want:=int32(5)
		if admin {
			want=20
		}
		if claims.Load()!=want || finishes.Load()!=want || deletes.Load()!=want {
			t.Fatal("batch mismatch",claims.Load(),finishes.Load(),deletes.Load())
		}
	}
}

func TestStopEmbedding(t *testing.T) {
	started := make(chan struct{})
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request) {
		if r.URL.Path=="/rest/v1/rpc/claim_embedding" {
			_ = json.NewEncoder(w).Encode(job{ID:fixture,Token:fixture})
			return
		}
		w.WriteHeader(503)
	}))
	defer s.Close()
	d:=New(config.Config{URL:s.URL,Key:"test"})
	var joined atomic.Bool
	d.embed=func(ctx context.Context,id,token string) {
		deadline,ok:=ctx.Deadline()
		if !ok || time.Until(deadline)>15*time.Second || id!=fixture || token!=fixture {
			t.Error("embedding lease")
		}
		close(started)
		<-ctx.Done()
		joined.Store(true)
	}
	d.Trigger(false)
	select {
	case <-started:
	case <-time.After(5*time.Second):
		t.Fatal("embedding not started")
	}
	d.Close()
	if !joined.Load() {
		t.Fatal("returned before stop")
	}
}
