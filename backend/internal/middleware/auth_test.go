package middleware

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestLoginReservation(t *testing.T) {
	l := NewLimiter()
	now := time.Now()
	l.now = func() time.Time { return now }
	subject := func() string { return "google:test" }
	var accepted atomic.Int32
	var wg sync.WaitGroup
	for i := range 40 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if l.ReserveLogin(strconv.Itoa(i), subject) == 0 {
				accepted.Add(1)
			}
		}()
	}
	wg.Wait()
	if accepted.Load() != 5 || l.ReserveLogin("new", subject) != 15*time.Minute {
		t.Fatal("subject quota")
	}
	for range 5 {
		if l.ReserveLogin("new", func() string { return "" }) != 0 {
			t.Fatal("subject rejection charged IP")
		}
	}
	now = now.Add(15*time.Minute - time.Nanosecond)
	if l.ReserveLogin("new", func() string { t.Fatal("dispatched"); return "" }) != time.Nanosecond {
		t.Fatal("IP limit")
	}
	now = now.Add(time.Nanosecond)
	if l.ReserveLogin("new", subject) != 0 {
		t.Fatal("sliding window")
	}
}

func TestAuthPeerAndRefresh(t *testing.T) {
	l := NewLimiter()
	h := l.Public(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if Allow(w, l.ReserveRefresh(PeerIP(r), "session"), "RATE_LIMITED") {
			w.WriteHeader(503)
		}
	}))
	for i := range 110 {
		r := httptest.NewRequest("POST", "/api/v1/auth/refresh", nil)
		r.Header.Set("X-Forwarded-For", "192.0.2."+strconv.Itoa(i))
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if i < 10 && w.Code != 503 || i >= 10 && (w.Code != 429 || w.Header().Get("Retry-After") == "") {
			t.Fatal("unexpected allowance")
		}
	}
	if len(l.keys) != 2 || l.ReserveRefresh("other", "session") == 0 {
		t.Fatal("unexpected rate keys")
	}
	for range 10 {
		if l.ReserveRefresh("other", "other") != 0 {
			t.Fatal("partial debit")
		}
	}
}
