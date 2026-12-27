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

func TestBurst(t *testing.T) {
	now := time.Now()
	l := NewLimiter()
	l.now = func() time.Time { return now }
	h := l.Public(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(503)
	}))
	check := func(want int, retry string) {
		t.Helper()
		r := httptest.NewRequest("GET", "/", nil)
		r.Header.Set("X-Forwarded-For", now.String())
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != want || w.Header().Get("Retry-After") != retry {
			t.Fatalf("got %d retry %q", w.Code, w.Header().Get("Retry-After"))
		}
	}
	for range 100 {
		check(503, "")
	}
	check(429, "60")
	now = now.Add(time.Minute - time.Nanosecond)
	check(429, "1")
	now = now.Add(time.Nanosecond)
	check(503, "")
}

func TestConcurrentWeights(t *testing.T) {
	l := NewLimiter()
	request := Charge{Rule{"requests", 60, time.Minute}, "actor", 1}
	items := Charge{Rule{"items", 120, time.Minute}, "actor", 20}
	var wg sync.WaitGroup
	var success atomic.Int32
	for range 80 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if l.Reserve(request, items) == 0 {
				success.Add(1)
			}
		}()
	}
	wg.Wait()
	request.Count = 54
	if success.Load() != 6 || l.Reserve(request) != 0 || l.Reserve(request) == 0 {
		t.Fatal("partial debit or quota exceeded")
	}
}

func TestCapacity(t *testing.T) {
	now := time.Now()
	l := NewLimiter()
	l.now = func() time.Time { return now }
	first := Charge{Rule{"ip", 2, time.Minute}, "first", 1}
	block := Charge{Rule{"invite", 1, time.Hour}, "used", 1}
	l.Reserve(first, block)
	for i := range maxKeys - 2 {
		c := first
		c.Principal = strconv.Itoa(i)
		if l.Reserve(c) != 0 {
			t.Fatal("premature rejection")
		}
	}
	extra := Charge{first.Rule, "new", 1}
	if l.Reserve(extra) != time.Minute || l.Reserve(first) != 0 {
		t.Fatal("active key evicted or blocked")
	}
	now = now.Add(time.Minute)
	if l.Reserve(first, block) == 0 || l.Reserve(extra) != 0 || len(l.keys) != maxKeys {
		t.Fatal("failed to reclaim expired key")
	}
	if NewLimiter().Reserve(block) != 0 {
		t.Fatal("process quota persisted after restart")
	}
}
