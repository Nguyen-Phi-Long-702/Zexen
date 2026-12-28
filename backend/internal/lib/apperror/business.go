package apperror

import "net/http"

func Business(w http.ResponseWriter, code string) {
	var status int
	switch code {
	case "INVALID_CURSOR", "INVALID_FEED_REQUEST":
		status = 400
	case "SESSION_INVALID":
		status = 401
	case "ADMIN_REQUIRED", "REAUTHENTICATION_REQUIRED", "ACCESS_NOT_AVAILABLE":
		status = 403
	case "NOT_FOUND":
		status = 404
	case "FEED_CREATION_CONFLICT", "VIDEO_NOT_READY", "VIDEO_DELETED", "MEDIA_UNAVAILABLE",
		"IDEMPOTENCY_CONFLICT", "STALE_UPLOAD", "USERNAME_UNAVAILABLE":
		status = 409
	case "FEED_SESSION_EXPIRED":
		status = 410
	case "SELF_FOLLOW_NOT_ALLOWED", "INVALID_MEDIA_METADATA", "MEDIA_NOT_STREAMABLE":
		status = 422
	case "DEMO_BUDGET_PAUSED", "UPLOAD_BUDGET_PAUSED", "STORAGE_UNAVAILABLE":
		status = 503
	default:
		Write(w, 503)
		return
	}
	WriteCode(w, status, code, nil)
}
