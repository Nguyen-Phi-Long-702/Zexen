package auth

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/lestrrat-go/jwx/v2/jwa"
	"github.com/lestrrat-go/jwx/v2/jwk"
	"github.com/lestrrat-go/jwx/v2/jws"

	"zexen/internal/middleware"
)

const googleSub = "123456789012345678901"

func (f *fixture) serveGoogle(t *testing.T, w http.ResponseWriter, r *http.Request, args map[string]any) {
	mode := strings.TrimPrefix(f.mode, "google:")
	reply := func(value any) { _ = json.NewEncoder(w).Encode(value) }
	reject := func(message string) {
		w.WriteHeader(400)
		reply(map[string]string{"code": "P0001", "message": message})
	}
	switch r.URL.Path {
	case "/rest/v1/rpc/create_auth_challenge":
		if len(args) != 1 || len(args["p_nonce_hash"].(string)) != 64 {
			t.Error("raw challenge")
		}
		f.challenge.Store(args["p_nonce_hash"])
		reply(sub)
	case "/rest/v1/rpc/consume_auth_challenge":
		reply(mode != "expired" && args["p_id"] == sub && args["p_nonce_hash"] == f.challenge.Load() &&
			f.consumed.CompareAndSwap(false, true))
	case "/rest/v1/rpc/prepare_google":
		if args["p_subject"] != googleSub || args["p_email"] != "test@example.invalid" {
			t.Error("unverified identity")
		}
		switch mode {
		case "missing":
			reject("REGISTRATION_NOT_AVAILABLE")
		case "email", "extra":
			reject("ACCESS_NOT_AVAILABLE")
		default:
			if args["p_code_hash"] == nil {
				reply("LOGIN")
			} else {
				if args["p_code_hash"] != hash("test-only") || args["p_username"] != "user_1" {
					t.Error("unexpected registration")
				}
				reply(leaseTime)
			}
		}
	case "/auth/v1/token":
		f.exchanges.Add(1)
		if !f.consumed.Load() || r.URL.RawQuery != "grant_type=id_token" || args["provider"] != "google" ||
			hash(args["nonce"].(string)) != f.challenge.Load() || args["id_token"] == "" || len(args) != 3 {
			t.Error("exchange boundary")
		}
		if mode == "exchange" {
			reject("private provider error")
			return
		}
		change := ""
		if mode == "bad-jwt" {
			change = "aud"
		}
		reply(session{Access: f.token(change), Refresh: "fixture-refresh", TTL: 890})
	case adminUsers + "/" + uid:
		if r.Method != "GET" {
			t.Error("account mutation")
		}
		identities := []map[string]string{{"user_id": uid, "provider": "google", "id": googleSub}}
		switch mode {
		case "linked":
			identities = append(identities, map[string]string{"provider": "email", "user_id": uid})
		case "forged":
			identities[0]["id"] = "other"
		case "wrong-provider":
			identities[0]["provider"] = "email"
		}
		reply(map[string]any{"id": uid, "email": "test@example.invalid", "identities": identities,
			"user_metadata": map[string]string{"sub": googleSub, "provider": "google"}})
	case "/rest/v1/rpc/finish_google":
		if args["p_user_id"] != uid || args["p_session_id"] != sid || args["p_subject"] != googleSub ||
			args["p_current_notice"] != googleNotice || args["p_id"] != sub {
			t.Error("session binding")
		}
		if mode == "unknown" {
			reject("ACCESS_NOT_AVAILABLE")
			return
		}
		if mode == "stale" && args["p_accepted_notice"] != googleNotice {
			reject("NOTICE_ACCEPTANCE_REQUIRED")
			return
		}
		if mode == "new" && (args["p_claim_until"] != leaseTime || args["p_accepted_notice"] != googleNotice) {
			t.Error("unproven admission")
		}
		f.opened.Add(1)
		reply(leaseTime)
	default:
		t.Error("unexpected request")
		w.WriteHeader(500)
	}
}

func TestGoogle(t *testing.T) {
	private, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	key, err := jwk.FromRaw(private)
	if err != nil || key.Set(jwk.KeyIDKey, "google") != nil || key.Set(jwk.AlgorithmKey, jwa.RS256) != nil {
		t.Fatal("signing fixture")
	}
	public, err := key.PublicKey()
	if err != nil {
		t.Fatal(err)
	}
	keys, _ := json.Marshal(map[string]any{"keys": []jwk.Key{public}})
	fetch := func(_ context.Context, out *json.RawMessage) bool {
		*out = keys
		return true
	}
	for _, tc := range []struct {
		mode, version string
		register      bool
		status        int
		exchange      int32
	}{
		{"new", googleNotice, true, 201, 1},
		{"login", "", false, 200, 1},
		{"limited", "", false, 429, 0},
		{"stale", "", false, 403, 1},
		{"stale", "old", false, 403, 1},
		{"stale", googleNotice, false, 200, 1},
		{"new", "", true, 403, 0},
		{"new", "old", true, 403, 0},
		{"missing", "", false, 403, 0},
		{"extra", googleNotice, true, 403, 0},
		{"email", googleNotice, true, 403, 0},
		{"unknown", googleNotice, true, 403, 1},
		{"linked", "", false, 403, 1},
		{"wrong-provider", "", false, 403, 1},
		{"forged", "", false, 403, 1},
		{"expired", "", false, 401, 0},
		{"aud", "", false, 401, 0},
		{"iss", "", false, 401, 0},
		{"exp", "", false, 401, 0},
		{"nonce", "", false, 401, 0},
		{"raw", "", false, 401, 0},
		{"signature", "", false, 401, 0},
		{"exchange", "", false, 401, 1},
		{"bad-jwt", "", false, 503, 1},
		{"profile", "", false, 422, 0},
		{"race", "", false, 200, 1},
	} {
		t.Run(tc.mode, func(t *testing.T) {
			f := fake(t, "google:"+tc.mode)
			limiter := middleware.NewLimiter()
			w := send(Challenge(f.cfg, limiter), "{}")
			var c struct {
				Nonce string `json:"nonce"`
				ID    string `json:"challenge_id"`
				TTL   int    `json:"expires_in"`
			}
			if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &c) != nil || c.TTL != 600 ||
				len(c.Nonce) != 43 || f.challenge.Load() != hash(c.Nonce) {
				t.Fatal("invalid challenge")
			}
			claims := googleClaims{googleSub, "https://accounts.google.com", googleAudience,
				time.Now().Unix()+300, hash(c.Nonce), "test@example.invalid", true}
			switch tc.mode {
			case "aud":
				claims.Audience = "other"
			case "iss":
				claims.Issuer = "other"
			case "exp":
				claims.Expiry = time.Now().Unix()
			case "nonce":
				claims.Nonce = c.Nonce
			case "raw":
				c.Nonce = "wrong"
			}
			raw, _ := json.Marshal(claims)
			token, err := jws.Sign(raw, jws.WithKey(jwa.RS256, key))
			if err != nil {
				t.Fatal(err)
			}
			body := map[string]string{"challenge_id": c.ID, "nonce": c.Nonce, "id_token": string(token)}
			if tc.mode == "signature" {
				body["id_token"] += "x"
			}
			if tc.mode == "profile" {
				body["display_name"] = "override"
			}
			if tc.version != "" {
				body["notice_version"] = tc.version
			}
			if tc.register {
				body["username"], body["invitation_code"] = "User_1", "test-only"
			}
			data, _ := json.Marshal(body)
			h := google(f.cfg, limiter, fetch)
			switch tc.mode {
			case "limited":
				for range 5 {
					limiter.ReserveLogin("other", func() string { return "google:" + hash(googleSub) })
				}
				resp := send(h, string(data))
				if resp.Code != 429 || resp.Header().Get("Retry-After") == "" || f.consumed.Load() {
					t.Fatal("subject limit consumed challenge")
				}
				ip := middleware.PeerIP(httptest.NewRequest("POST", "/", nil))
				for range 5 {
					if limiter.ReserveLogin(ip, func() string { return "email:other" }) != 0 {
						t.Fatal("partial IP debit")
					}
				}
			case "race":
				ch := make(chan int, 2)
				for range 2 {
					go func() { ch <- send(h, string(data)).Code }()
				}
				x, y := <-ch, <-ch
				if min(x, y) != 200 || max(x, y) != 401 {
					t.Fatalf("race: %d %d", x, y)
				}
			default:
				resp := send(h, string(data))
				if resp.Code != tc.status || strings.Contains(resp.Body.String(), c.Nonce) ||
					(tc.status >= 400 && (f.opened.Load() != 0 || strings.Contains(resp.Body.String(), "fixture-refresh"))) {
					t.Fatalf("expected %d got %d", tc.status, resp.Code)
				}
				if f.consumed.Load() && send(h, string(data)).Code != 401 {
					t.Error("replay")
				}
			}
			if f.exchanges.Load() != tc.exchange {
				t.Error("unexpected exchange count")
			}
		})
	}
}

func TestGoogleLimits(t *testing.T) {
	f := fake(t, "google:expired")
	limiter := middleware.NewLimiter()
	for _, tc := range []struct {
		handler http.Handler
		body    string
		limit   int
	}{
		{Challenge(f.cfg, limiter), "{}", 10},
		{Google(f.cfg, limiter), `{"challenge_id":"` + sub + `","nonce":"wrong","id_token":"wrong"}`, 5},
	} {
		for range tc.limit {
			if send(tc.handler, tc.body).Code == 429 {
				t.Fatal("premature limit")
			}
		}
		resp := send(tc.handler, tc.body)
		if resp.Code != 429 || resp.Header().Get("Retry-After") == "" {
			t.Error("missing limit")
		}
	}
}
