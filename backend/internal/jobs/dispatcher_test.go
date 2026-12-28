package jobs

import (
	"context"
	"encoding/json"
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
)

const fixture = "24a7162f-1720-4726-a5f4-d58519d1e434"

func TestCrashAtDelete(t *testing.T) {
	if origin := os.Getenv("DELETE_FIXTURE"); origin != "" {
		if !strings.HasPrefix(origin,"http://127.0.0.1:") {
			t.Fatal("fixture origin")
		}
		d := New(config.Config{URL:origin,Key:"test"})
		d.Trigger(false)
		d.wg.Wait()
		return
	}
	for _, after := range []bool{false,true} {
		var removed, finished atomic.Bool
		var deletes atomic.Int32
		reached, resume := make(chan struct{}), make(chan struct{})
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request) {
			switch r.URL.Path {
			case "/rest/v1/rpc/claim_cleanup":
				if finished.Load() {
					_, _ = io.WriteString(w,"null")
					return
				}
				_ = json.NewEncoder(w).Encode(job{ID:fixture,Token:fixture,Safe:true,Target:"AUTH_USER",AuthID:fixture,Key:"supabase/"+fixture})
			case "/rest/v1/rpc/check_cleanup":
				_, _ = io.WriteString(w,"true")
			case "/rest/v1/rpc/finish_cleanup":
				finished.Store(removed.Load())
				_, _ = io.WriteString(w,"true")
			case "/auth/v1/admin/users/"+fixture:
				if r.Method=="GET" {
					if removed.Load() {
						w.WriteHeader(404)
						_, _ = io.WriteString(w,`{"error_code":"user_not_found"}`)
					} else {
						_ = json.NewEncoder(w).Encode(map[string]string{"id":fixture})
					}
					return
				}
				if deletes.Add(1)==1 {
					removed.Store(after)
					close(reached)
					<-resume
					return
				}
				removed.Store(true)
				w.WriteHeader(204)
			}
		}))
		ctx,cancel:=context.WithTimeout(context.Background(),10*time.Second)
		child:=exec.CommandContext(ctx,os.Args[0],"-test.run=^TestCrashAtDelete$")
		child.Env=append(os.Environ(),"DELETE_FIXTURE="+s.URL)
		if err:=child.Start(); err!=nil {
			cancel()
			t.Fatal(err)
		}
		select {
		case <-reached:
		case <-ctx.Done():
			cancel()
			t.Fatal("delete not reached")
		}
		err:=child.Process.Kill()
		wait:=child.Wait()
		cancel()
		close(resume)
		d:=New(config.Config{URL:s.URL,Key:"test"})
		d.Trigger(false)
		d.wg.Wait()
		s.Close()
		if err!=nil || wait==nil || !finished.Load() || (deletes.Load()==1)!=after {
			t.Fatal("delete reconciliation failed")
		}
	}
}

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
		d.embed = nil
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

func TestLocalVector(t *testing.T) {
	var finished atomic.Int32
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/rest/v1/rpc/claim_embedding":
			_ = json.NewEncoder(w).Encode(job{ID: fixture, Token: fixture, Caption: "!!!"})
		case "/rest/v1/rpc/finish_embedding":
			var result struct {
				Vector []float32 `json:"p_vector"`
				Contract string `json:"p_contract"`
			}
			if json.NewDecoder(r.Body).Decode(&result) != nil || result.Vector != nil || result.Contract != "lexical-fnv1a-v1-768" {
				t.Error("empty caption must defer")
			}
			finished.Add(1)
			_, _ = io.WriteString(w, "true")
		default:
			_, _ = io.WriteString(w, "null")
		}
	}))
	defer s.Close()
	d := New(config.Config{URL: s.URL, Key: "test"})
	if len(d.embed(context.Background(), job{Hashtags: []string{"mèo"}})) != 768 {
		t.Fatal("missing vector")
	}
	d.Trigger(false)
	d.wg.Wait()
	if finished.Load() != 5 {
		t.Fatal("unbounded or truncated batch")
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
	d.embed=func(ctx context.Context,j job) []float32 {
		deadline,ok:=ctx.Deadline()
		if !ok || time.Until(deadline)>15*time.Second || j.ID!=fixture || j.Token!=fixture {
			t.Error("embedding lease")
		}
		close(started)
		<-ctx.Done()
		joined.Store(true)
		return nil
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
