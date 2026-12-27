package auth

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"io"
	"math"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"zexen/internal/config"
	"zexen/internal/lib/apperror"
	"zexen/internal/lib/supabase"
	"zexen/internal/middleware"
)

const googleNotice = "poc-google-v1"
const googleAudience = "489625304987-72fptdr17lvbsq8mqa2jl4m2m0e6n35h.apps.googleusercontent.com"

type googleRequest struct {
	ID         string  `json:"challenge_id" validate:"required"`
	Nonce      string  `json:"nonce" validate:"required"`
	Token      string  `json:"id_token" validate:"required"`
	Invitation *string `json:"invitation_code" validate:"omitempty,min=1"`
	Username   *string `json:"username" validate:"omitempty,min=1"`
	Notice     *string `json:"notice_version" validate:"omitempty,min=1"`
}

type googleClaims struct {
	Subject  string `json:"sub"`
	Issuer   string `json:"iss"`
	Audience string `json:"aud"`
	Expiry   int64  `json:"exp"`
	Nonce    string `json:"nonce"`
	Email    string `json:"email"`
	Verified bool   `json:"email_verified"`
}

func googleKeys(ctx context.Context, keys *json.RawMessage) bool {
	client := http.Client{
		Timeout: 5 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	req, err := http.NewRequestWithContext(ctx, "GET", "https://www.googleapis.com/oauth2/v3/certs", nil)
	if err != nil {
		return false
	}
	resp, err := client.Do(req)
	if err != nil {
		return false
	}
	const limit = 2 << 20
	body, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if closeErr := resp.Body.Close(); resp.StatusCode != 200 || err != nil || closeErr != nil || len(body) > limit {
		return false
	}
	*keys = body
	return true
}

func allowGoogle(w http.ResponseWriter, r *http.Request, limiter *middleware.Limiter, subject string, challenge bool) bool {
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		ip = r.RemoteAddr
	}
	rule := middleware.Rule{Name: "google", Limit: 5, Window: 15 * time.Minute}
	principal := "ip:" + ip
	if challenge {
		rule.Name, rule.Limit = "challenge", 10
	} else if subject != "" {
		principal = "sub:" + hash(subject)
	}
	wait := limiter.Reserve(middleware.Charge{Rule: rule, Principal: principal, Count: 1})
	if wait > 0 {
		w.Header().Set("Retry-After", strconv.Itoa(int(math.Ceil(wait.Seconds()))))
		apperror.Write(w, 429)
		return false
	}
	return true
}

func Challenge(cfg config.Config, limiter *middleware.Limiter) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "private, no-store")
		if r.ContentLength != 0 && !middleware.ReadJSON(w, r, &struct{}{}) {
			return
		}
		if !allowGoogle(w, r, limiter, "", true) {
			return
		}
		var raw [32]byte
		_, _ = rand.Read(raw[:])
		nonce := base64.RawURLEncoding.EncodeToString(raw[:])
		args := map[string]string{"p_nonce_hash": hash(nonce)}
		var id string
		if cfg.Publishable == "" || supabase.Admin(r.Context(), cfg, "POST", "/rest/v1/rpc/create_auth_challenge", args, &id) != nil || !uuid.MatchString(id) {
			apperror.Write(w, 503)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"challenge_id": id, "nonce": nonce, "expires_in": 600})
	}
}

func Google(cfg config.Config, limiter *middleware.Limiter) http.HandlerFunc {
	return google(cfg, limiter, googleKeys)
}

func google(cfg config.Config, limiter *middleware.Limiter, fetch func(context.Context, *json.RawMessage) bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "private, no-store")
		var in googleRequest
		if !middleware.ReadJSON(w, r, &in) {
			return
		}
		if !uuid.MatchString(in.ID) || (in.Username != nil && !username.MatchString(*in.Username)) {
			apperror.Write(w, 422)
			return
		}
		if !allowGoogle(w, r, limiter, "", false) {
			return
		}
		ctx := r.Context()
		digest := hash(in.Nonce)
		var consumed bool
		args := map[string]string{"p_id": in.ID, "p_nonce_hash": digest}
		if cfg.Publishable == "" || supabase.Admin(ctx, cfg, "POST", "/rest/v1/rpc/consume_auth_challenge", args, &consumed) != nil {
			apperror.Write(w, 503)
			return
		}
		if !consumed {
			apperror.WriteCode(w, 401, "INVALID_TOKEN", nil)
			return
		}
		payload, status := signedPayload(in.Token, true, func(keys *json.RawMessage) bool { return fetch(ctx, keys) })
		if status == 503 {
			apperror.Write(w, 503)
			return
		}
		var claims googleClaims
		if status != 0 || json.Unmarshal(payload, &claims) != nil ||
			(claims.Issuer != "https://accounts.google.com" && claims.Issuer != "accounts.google.com") ||
			claims.Audience != googleAudience || claims.Expiry <= time.Now().Unix() || claims.Nonce != digest ||
			strings.TrimSpace(claims.Subject) == "" || !claims.Verified || !middleware.ValidEmail(claims.Email) {
			apperror.WriteCode(w, 401, "INVALID_TOKEN", nil)
			return
		}
		if !allowGoogle(w, r, limiter, claims.Subject, false) {
			return
		}
		exchangeGoogle(ctx, w, cfg, in, claims)
	}
}

func exchangeGoogle(ctx context.Context, w http.ResponseWriter, cfg config.Config, in googleRequest, claims googleClaims) {
	args := map[string]any{
		"p_id": in.ID, "p_subject": claims.Subject, "p_email": strings.ToLower(claims.Email),
		"p_code_hash": nil, "p_username": nil,
	}
	register := in.Invitation != nil || in.Username != nil
	if register {
		if in.Invitation == nil || in.Username == nil {
			unavailable(w)
			return
		}
		if in.Notice == nil || *in.Notice != googleNotice {
			requireNotice(w, googleNotice)
			return
		}
		args["p_code_hash"], args["p_username"] = hash(*in.Invitation), strings.ToLower(*in.Username)
	}
	var lease string
	if f := supabase.Admin(ctx, cfg, "POST", "/rest/v1/rpc/prepare_google", args, &lease); f != nil {
		writeFailure(w, f, googleNotice)
		return
	}
	if lease == "" || (register && lease == "LOGIN") || (!register && lease != "LOGIN") {
		apperror.Write(w, 503)
		return
	}
	var s session
	if f := supabase.Google(ctx, cfg, in.Token, in.Nonce, &s); f != nil {
		switch f.Status {
		case 400, 401:
			apperror.WriteCode(w, 401, "INVALID_TOKEN", nil)
		case 429:
			w.Header().Set("Retry-After", "60")
			apperror.Write(w, 429)
		default:
			apperror.Write(w, 503)
		}
		return
	}
	p, status := verify(ctx, cfg, s.Access)
	if status != 0 || s.TTL <= 0 || s.Refresh == "" {
		apperror.Write(w, 503)
		return
	}
	var a struct {
		ID         string `json:"id"`
		Email      string `json:"email"`
		Identities []struct {
			UserID   string `json:"user_id"`
			Provider string `json:"provider"`
			Subject  string `json:"id"`
		} `json:"identities"`
	}
	if supabase.Admin(ctx, cfg, "GET", adminUsers+"/"+p.UserID, nil, &a) != nil {
		apperror.Write(w, 503)
		return
	}
	if a.ID != p.UserID || !strings.EqualFold(a.Email, claims.Email) || len(a.Identities) != 1 ||
		a.Identities[0].UserID != p.UserID || a.Identities[0].Provider != "google" || a.Identities[0].Subject != claims.Subject {
		apperror.WriteCode(w, 403, "ACCESS_NOT_AVAILABLE", nil)
		return
	}
	s.ID = p.SessionID
	args["p_user_id"], args["p_session_id"] = p.UserID, p.SessionID
	args["p_current_notice"], args["p_accepted_notice"] = googleNotice, in.Notice
	args["p_claim_until"] = nil
	if register {
		args["p_claim_until"] = lease
	}
	if f := supabase.Admin(ctx, cfg, "POST", "/rest/v1/rpc/finish_google", args, &s.Expires); f != nil {
		writeFailure(w, f, googleNotice)
		return
	}
	u, status := sessionUser(ctx, cfg, p)
	if s.Expires.IsZero() || status != 0 {
		apperror.Write(w, 503)
		return
	}
	if register {
		w.WriteHeader(201)
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"user": u, "session": s})
}
