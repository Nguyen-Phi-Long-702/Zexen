package apperror

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/http"
)

type problem struct {
	Code      string `json:"code"`
	Message   string `json:"message"`
	RequestID string `json:"request_id"`
	Retryable bool   `json:"retryable"`
	Details   any    `json:"details,omitempty"`
}

func Write(w http.ResponseWriter, status int) {
	code := "VALIDATION_ERROR"
	switch status {
	case 404:
		code = "NOT_FOUND"
	case 405:
		code = "METHOD_NOT_ALLOWED"
	case 408:
		code = "REQUEST_TIMEOUT"
	case 413:
		code = "REQUEST_TOO_LARGE"
	case 429:
		code = "RATE_LIMITED"
	case 503:
		code = "SERVICE_UNAVAILABLE"
	}

	WriteCode(w, status, code, nil)
}

func WriteCode(w http.ResponseWriter, status int, code string, details any) {
	var id [16]byte
	_, _ = rand.Read(id[:])
	w.Header().Set("Content-Type", "application/json")
	if w.Header().Get("Cache-Control") == "" {
		w.Header().Set("Cache-Control", "no-store")
	}
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(struct {
		Error problem `json:"error"`
	}{problem{code, http.StatusText(status), hex.EncodeToString(id[:]),
		status == 429 || (status == 503 && code != "UPLOAD_BUDGET_PAUSED" && code != "DEMO_BUDGET_PAUSED" && code != "AUTH_REVOCATION_PENDING"), details}})
}
