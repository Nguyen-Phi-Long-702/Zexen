package auth

import "zexen/internal/modules/users"

type Refresh struct {
	SessionID string `json:"session_id" validate:"uuid"`
	Token     string `json:"refresh_token" validate:"required"`
}

type SessionResponse struct {
	User    users.Summary `json:"user"`
	Session session       `json:"session"`
}

type ChallengeResponse struct {
	ID        string `json:"challenge_id"`
	Nonce     string `json:"nonce"`
	ExpiresIn int    `json:"expires_in"`
}

type RevocationPending struct {
	Revoked bool `json:"app_session_revoked"`
}
