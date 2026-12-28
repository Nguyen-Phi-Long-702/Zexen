package apperror

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestBusinessErrors(t *testing.T) {
	for code, status := range map[string]int{
		"INVALID_CURSOR": 400, "SESSION_INVALID": 401, "ADMIN_REQUIRED": 403,
		"VIDEO_DELETED": 409, "FEED_SESSION_EXPIRED": 410, "SELF_FOLLOW_NOT_ALLOWED": 422,
		"DEMO_BUDGET_PAUSED": 503, "UPLOAD_BUDGET_PAUSED": 503, "private": 503,
	} {
		w := httptest.NewRecorder()
		w.Header().Set("Cache-Control", "private, no-store")
		Business(w, code)
		if code == "private" {
			code = "SERVICE_UNAVAILABLE"
		}
		if w.Code != status || w.Header().Get("Cache-Control") != "private, no-store" ||
			!strings.Contains(w.Body.String(), `"code":"`+code+`"`) ||
			strings.HasSuffix(code, "PAUSED") && !strings.Contains(w.Body.String(), `"retryable":false`) {
			t.Fatalf("response %s", w.Body)
		}
	}
}
