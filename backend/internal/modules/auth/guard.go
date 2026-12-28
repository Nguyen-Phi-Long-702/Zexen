package auth

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/lestrrat-go/jwx/v2/jwa"
	"github.com/lestrrat-go/jwx/v2/jwk"
	"github.com/lestrrat-go/jwx/v2/jws"

	"zexen/internal/config"
	"zexen/internal/lib/apperror"
	"zexen/internal/lib/supabase"
	"zexen/internal/modules/users"
)

var uuid = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

type Principal struct {
	UserID    string `json:"sub"`
	SessionID string `json:"session_id"`
}

type user = users.Summary

func signedPayload(token string, google bool, fetch func(*json.RawMessage) bool) ([]byte, int) {
	var header struct {
		Algorithm string `json:"alg"`
		KeyID     string `json:"kid"`
	}
	first, _, _ := strings.Cut(token, ".")
	raw, err := base64.RawURLEncoding.DecodeString(first)
	if err != nil || strings.Count(token, ".") != 2 || json.Unmarshal(raw, &header) != nil ||
		header.KeyID == "" || (header.Algorithm != "ES256" && header.Algorithm != "RS256") {
		return nil, 401
	}
	if google && header.Algorithm != "RS256" {
		return nil, 401
	}
	var keys json.RawMessage
	if !fetch(&keys) {
		return nil, 503
	}
	set, err := jwk.Parse(keys)
	if err != nil || set.Len() == 0 {
		return nil, 503
	}
	key, ok := set.LookupKeyID(header.KeyID)
	if !ok || key.Algorithm() == nil || key.Algorithm().String() != header.Algorithm {
		return nil, 401
	}
	payload, err := jws.Verify([]byte(token), jws.WithKey(jwa.SignatureAlgorithm(header.Algorithm), key))
	if err != nil {
		return nil, 401
	}
	return payload, 0
}

func verify(ctx context.Context, cfg config.Config, token string) (Principal, int) {
	payload, status := signedPayload(token, false, func(keys *json.RawMessage) bool {
		return supabase.JWKS(ctx, cfg, keys) == nil
	})
	if status != 0 {
		return Principal{}, status
	}
	var claims struct {
		Principal
		Issuer    string `json:"iss"`
		Audience  string `json:"aud"`
		Expiry    int64  `json:"exp"`
		NotBefore int64  `json:"nbf"`
		Role      string `json:"role"`
	}
	now := time.Now().Unix()
	if json.Unmarshal(payload, &claims) != nil || claims.Issuer != cfg.URL+"/auth/v1" ||
		claims.Audience != "authenticated" || claims.Role != "authenticated" || claims.Expiry <= now ||
		claims.NotBefore > now || !uuid.MatchString(claims.UserID) || !uuid.MatchString(claims.SessionID) {
		return Principal{}, 401
	}
	return claims.Principal, 0
}

func sessionUser(ctx context.Context, cfg config.Config, p Principal) (user, int) {
	var u *user
	args := map[string]string{"p_user_id": p.UserID, "p_session_id": p.SessionID}
	if supabase.Admin(ctx, cfg, "POST", "/rest/v1/rpc/session_user_info", args, &u) != nil {
		return user{}, 503
	}
	if u == nil {
		return user{}, 403
	}
	if u.ID != p.UserID || u.Username == "" || u.DisplayName == "" {
		return user{}, 503
	}
	return *u, 0
}

func bearer(r *http.Request) (string, bool) {
	scheme, token, ok := strings.Cut(r.Header.Get("Authorization"), " ")
	return token, ok && token != "" && !strings.ContainsAny(token, " \t,") &&
		strings.EqualFold(scheme, "Bearer") && len(r.Header.Values("Authorization")) == 1
}

func Guard(cfg config.Config, next func(http.ResponseWriter, *http.Request, Principal)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "private, no-store")
		token, ok := bearer(r)
		if !ok {
			apperror.WriteCode(w, 401, "INVALID_TOKEN", nil)
			return
		}
		p, status := verify(r.Context(), cfg, token)
		if status == 0 {
			_, status = sessionUser(r.Context(), cfg, p)
		}
		switch status {
		case 0:
			next(w, r, p)
		case 401:
			apperror.WriteCode(w, 401, "INVALID_TOKEN", nil)
		case 403:
			apperror.WriteCode(w, 403, "ACCESS_NOT_AVAILABLE", nil)
		default:
			apperror.Write(w, 503)
		}
	}
}
