package users_test

import (
	"encoding/json"
	"strings"
	"testing"

	"zexen/internal/middleware"
	"zexen/internal/modules/admin"
	"zexen/internal/modules/auth"
	"zexen/internal/modules/feed"
	"zexen/internal/modules/search"
	"zexen/internal/modules/social"
	"zexen/internal/modules/users"
	"zexen/internal/modules/videos"
)

func TestPatchPresence(t *testing.T) {
	for _, tc := range []struct {
		body string
		set  bool
		text string
	}{
		{`{"display_name":"A"}`, false, ""},
		{`{"bio":null}`, true, ""},
		{`{"bio":""}`, true, ""},
		{`{"bio":"e\u0301"}`, true, "é"},
	} {
		var patch users.Patch
		if middleware.Decode([]byte(tc.body), &patch) != 0 || patch.Bio.Set != tc.set ||
			(patch.Bio.Value == nil) != (tc.text == "") || tc.text != "" && string(*patch.Bio.Value) != tc.text {
			t.Fatalf("patch %#v", patch)
		}
	}
}

func TestInputContracts(t *testing.T) {
	id := "793136c5-b9ad-4def-afdf-681427ed264f"
	event := `{"event_id":"` + id + `","video_id":"` + id + `","event_type":"watch","watch_duration_ms":-1}`
	batch := func(n int) string {
		return `{"events":[` + strings.Repeat(event+",", n-1) + event + "]}"
	}
	for _, tc := range []struct {
		dto    any
		body   string
		status int
	}{
		{&users.Patch{}, `{}`, 422},
		{&users.Patch{}, `{"bio":false}`, 422},
		{&users.Patch{}, `{"bio":"a","bio":null}`, 422},
		{&users.Patch{}, `{"bio":"` + strings.Repeat("a", 161) + `"}`, 422},
		{&users.Patch{}, `{"display_name":null}`, 422},
		{&users.Patch{}, `{"display_name":""}`, 422},
		{&users.Patch{}, `{"role":"admin","bio":null}`, 422},
		{&social.CreateComment{}, `{"content":"` + strings.Repeat("a\u0301", 500) + `"}`, 0},
		{&social.CreateComment{}, `{"content":"` + strings.Repeat("á", 501) + `"}`, 422},
		{&feed.Events{}, batch(20), 0},
		{&feed.Events{}, batch(21), 422},
		{&feed.Events{}, strings.Replace(batch(1), "-1", "-1,\"user_id\":1", 1), 422},
		{&feed.Events{}, strings.Replace(batch(1), "watch", "share", 1), 422},
		{&admin.Hide{}, `{"hidden":false,"reason":"x"}`, 0},
		{&admin.Ban{}, `{"reason":"x"}`, 422},
		{&admin.Batch{}, `{"kind":"cleanup","limit":21}`, 422},
		{&admin.Batch{}, `{"kind":"embedding","retry_job_id":"` + id + `"}`, 0},
		{&admin.Batch{}, `{"kind":"cleanup","retry_job_id":"` + id + `","limit":1}`, 422},
		{&admin.Batch{}, `{"kind":"purge","retry_job_id":"` + id + `"}`, 422},
		{&admin.Batch{}, `{"kind":"reconcile","limit":100}`, 0},
		{&admin.DeleteAccount{}, `{"confirm":"DELETE","verified_request_ref":"x"}`, 0},
		{&auth.Refresh{}, `{"session_id":"` + id + `","refresh_token":"x","notice_version":"v"}`, 422},
		{&videos.ChangeVisibility{}, `{"hidden":false}`, 0},
	} {
		if got := middleware.Decode([]byte(tc.body), tc.dto); got != tc.status {
			t.Fatalf("%T status %d, want %d", tc.dto, got, tc.status)
		}
	}
}

func TestOutputContracts(t *testing.T) {
	for _, tc := range []struct {
		dto any
		key string
	}{
		{search.Results[users.Summary]{Type: "user"}, `"items":[]`},
		{feed.Feed{}, `"videos":[]`},
		{feed.Receipt{}, `"rejected":[]`},
		{social.Like{}, `"like_count":null`},
		{social.Follow{}, `"follower_count":null`},
		{videos.Management{}, `"video_url":null`},
		{admin.Deletion{}, `"completed_at":null`},
		{users.Profile{}, `"bio":null`},
	} {
		b, err := json.Marshal(tc.dto)
		if err != nil || !strings.Contains(string(b), tc.key) || strings.Contains(string(b), "email") {
			t.Fatalf("%T %s", tc.dto, b)
		}
	}
}
