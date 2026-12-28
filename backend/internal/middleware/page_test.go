package middleware

import (
	"bytes"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const itemID = "793136c5-b9ad-4def-afdf-681427ed264f"

func TestPageInputs(t *testing.T) {
	for _, tc := range []struct {
		path, query string
		status      int
	}{
		{"feed", "", 400},
		{"feed", "creation_id=" + itemID + "&cursor=x", 400},
		{"feed", "creation_id=bad", 422},
		{"feed/popular", "creation_id=" + itemID + "&replay=true", 200},
		{"feed", "cursor=x&replay=true", 400},
		{"feed", "cursor=", 400},
		{"search", "type=video&q=%23Bie%CC%82%CC%89n", 200},
		{"search", "type=video&q=%23a-b", 422},
		{"search", "type=user&q=%23a-b", 200},
		{"search", "type=user&q=+", 422},
		{"search", "type=user&q=" + strings.Repeat("a", 101), 422},
		{"search", "type=user&q=a&sort=asc", 422},
		{"search", "type=video&q=x&limit=21", 422},
		{"search", "type=video&q=x&limit=1&limit=1", 422},
		{"search", "type=video&q=x&cursor=" + strings.Repeat("a", 2049), 422},
		{"users/{id}/videos", "status=DELETED", 422},
		{"users/{id}/videos", "status=HIDDEN&limit=20", 200},
		{"admin/maintenance", "limit=0", 422},
		{"videos/{id}/comments", "status=HIDDEN", 422},
	} {
		r := httptest.NewRequest("GET", "/api/v1/"+strings.ReplaceAll(tc.path, "{id}", itemID)+"?"+tc.query, nil)
		r.Pattern = "GET /api/v1/" + tc.path
		w := httptest.NewRecorder()
		page, ok := ReadPage(w, r)
		if w.Code != tc.status || ok != (tc.status == 200) {
			t.Fatalf("%s %s: %d", tc.path, tc.query, w.Code)
		}
		if ok && strings.Contains(tc.query, "%23Bie") && (page.Query != "#Biển" || page.Limit != 10) {
			t.Fatal("normalization or default limit")
		}
	}
}

func TestCursorBinding(t *testing.T) {
	now := time.Now().UTC()
	keys := CursorKeys{bytes.Repeat([]byte{1}, 32), bytes.Repeat([]byte{2}, 32)}
	last := &Last{now, itemID}
	for _, tc := range []struct {
		f Filter
		p Position
	}{
		{Filter{Route: "/feed", Mode: "hybrid", Replay: true, Limit: 10}, Position{Feed: &FeedPosition{itemID, 2, now.Add(time.Minute)}}},
		{Filter{Route: "/search", Query: "Biển", Type: "video", Limit: 10}, Position{Last: last, Search: &SearchPosition{now, 123}}},
		{Filter{Route: "/videos/x/comments", Limit: 10}, Position{Last: last}},
	} {
		token, ok := keys.Sign("actor", tc.f, tc.p)
		if !ok {
			t.Fatal("sign")
		}
		check := func(actor, token string, f Filter, at time.Time, want int) {
			t.Helper()
			w := httptest.NewRecorder()
			f.Replay = false
			pos, ok := keys.Verify(w, actor, PageRequest{Filter: f, Cursor: token}, at)
			if w.Code != want || ok != (want == 200) || ok && pos.Last != nil && *pos.Last != *last {
				t.Fatalf("verify %s: %d", f.Route, w.Code)
			}
		}
		check("actor", token, tc.f, now, 200)
		check("actor", "x"+token, tc.f, now, 400)
		wrong := tc.f
		wrong.Limit++
		check("actor", token, wrong, now, 400)
		wrong = tc.f
		wrong.Route += "other"
		check("actor", token, wrong, now, 400)
		if tc.f.Mode == "" {
			check("other", token, tc.f, now, 400)
		} else {
			check("other", token, tc.f, now, 404)
			check("actor", token, tc.f, now.Add(time.Minute), 410)
		}
		if tc.f.Type != "" {
			wrong = tc.f
			wrong.Query = "bien"
			check("actor", token, wrong, now, 400)
			wrong = tc.f
			wrong.Type = "user"
			check("actor", token, wrong, now, 400)
		}
	}
}
