package middleware

import (
	"strconv"
	"testing"
	"time"
)

func TestIntentWindows(t *testing.T) {
	now := time.Now()
	l := NewLimiter()
	l.now = func() time.Time { return now }
	for _, kind := range []string{"VIDEO", "AVATAR"} {
		for i := range 5 {
			if l.UploadWait("a", kind, strconv.Itoa(i)) != 0 || l.UploadWait("a", kind, strconv.Itoa(i)) != 0 {
				t.Fatal("preview charged an intent")
			}
			if l.ReserveUpload("a", kind, strconv.Itoa(i)) != 0 {
				t.Fatal("quota shared between kinds")
			}
		}
		if l.ReserveUpload("a", kind, "2") != 0 || l.ReserveUpload("a", kind, "new") != time.Hour {
			t.Fatal("replay consumed an intent")
		}
	}
	now = now.Add(time.Hour - time.Nanosecond)
	if l.ReserveUpload("a", "VIDEO", "new") != time.Nanosecond {
		t.Fatal("early refill")
	}
	now = now.Add(time.Nanosecond)
	if l.ReserveUpload("a", "VIDEO", "new") != 0 {
		t.Fatal("expired window")
	}
}

func TestRoutePolicies(t *testing.T) {
	now := time.Now()
	l := NewLimiter()
	l.now = func() time.Time { return now }
	for path, limit := range map[string]int{
		"PUT /api/v1/videos/{id}/like":    30,
		"POST /api/v1/videos/{id}/comments": 10,
		"GET /api/v1/feed":                 30,
		"GET /api/v1/search":               20,
		"GET /api/v1/users/{id}":           100,
		"POST /api/v1/events":              6,
	} {
		for range limit {
			if l.ReserveUser(path, "u", 20) != 0 {
				t.Fatalf("early throttle %s", path)
			}
		}
		if l.ReserveUser(path, "u", 1) != time.Minute || l.ReserveUser(path, "other", 1) != 0 {
			t.Fatalf("limit %s", path)
		}
	}
	if l.ReserveUser("DELETE /api/v1/users/{id}/follow", "u", 0) == 0 ||
		l.ReserveUser("GET /api/v1/feed/popular", "u", 0) == 0 {
		t.Fatal("group bypass")
	}
	for range 10 {
		if l.ReserveRefresh("ip", "session") != 0 {
			t.Fatal("early throttle")
		}
	}
	if l.ReserveRefresh("other", "session") == 0 || l.ReserveRefresh("ip", "other") == 0 {
		t.Fatal("missing refresh dimension")
	}
}
