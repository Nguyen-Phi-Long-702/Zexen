package auth

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/lestrrat-go/jwx/v2/jwa"
	"github.com/lestrrat-go/jwx/v2/jwk"
	"github.com/lestrrat-go/jwx/v2/jws"

	"zexen/internal/config"
	"zexen/internal/middleware"
)

const (
	uid = "11111111-1111-4111-8111-111111111111"
	sid = "22222222-2222-4222-8222-222222222222"
	sub = "33333333-3333-4333-8333-333333333333"
	leaseTime = "2030-02-03T04:05:06.123456+00:00"
	credentials = `"email":" Test@Example.invalid ","password":" pass123"`
	signup = `{` + credentials + `,"invitation_code":"test-only","notice_version":"poc-email-v1","username":"User_1","display_name":"A\u0301"}`
)

type fixture struct {
	cfg config.Config
	key jwk.Key
	keys []byte
	mode string
	owner atomic.Value
	claimed atomic.Bool
	deleted atomic.Int32
	opened atomic.Int32
	reads atomic.Int32
	challenge atomic.Value
	consumed atomic.Bool
	exchanges atomic.Int32
	revoked atomic.Bool
	signouts atomic.Int32
	active atomic.Int32
}

func fake(t *testing.T, mode string) *fixture {
	t.Helper()
	private, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	key, err := jwk.FromRaw(private)
	if err != nil || key.Set(jwk.KeyIDKey, "fixture") != nil || key.Set(jwk.AlgorithmKey, jwa.ES256) != nil {
		t.Fatal("signing fixture")
	}
	public, err := key.PublicKey()
	if err != nil {
		t.Fatal(err)
	}
	keys, err := json.Marshal(map[string]any{"keys": []jwk.Key{public}})
	if err != nil {
		t.Fatal(err)
	}
	f := &fixture{key: key, keys: keys, mode: mode}
	f.owner.Store(uid)
	db := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.serve(t, w, r)
	}))
	f.cfg = config.Config{URL: db.URL, Key: "admin", Publishable: "public"}
	t.Cleanup(db.Close)
	return f
}

func (f *fixture) token(change string) string {
	claims := map[string]any{
		"sub": f.owner.Load(), "session_id": sid, "iss": f.cfg.URL + "/auth/v1",
		"exp": time.Now().Unix()+900, "role": "authenticated", "aud": "authenticated",
	}
	if change == "exp" {
		claims["exp"] = time.Now().Unix()-1
	} else if change != "" {
		claims[change] = "wrong"
	}
	raw, _ := json.Marshal(claims)
	signed, _ := jws.Sign(raw, jws.WithKey(jwa.ES256, f.key))
	return string(signed)
}

func (f *fixture) serve(t *testing.T, w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	if strings.HasPrefix(f.mode, "session:") {
		f.serveSession(t, w, r)
		return
	}
	key := "admin"
	if path == "/auth/v1/token" || path == "/auth/v1/.well-known/jwks.json" {
		key = "public"
	}
	if r.Header.Get("apikey") != key || r.Header.Get("Authorization") != "" {
		t.Error("credential boundary")
	}
	var args map[string]any
	if r.Method == "POST" && json.NewDecoder(r.Body).Decode(&args) != nil {
		t.Error("missing payload")
	}
	if strings.HasPrefix(f.mode, "google:") && path != "/auth/v1/.well-known/jwks.json" && path != "/rest/v1/rpc/session_user_info" {
		f.serveGoogle(t, w, r, args)
		return
	}
	owner := f.owner.Load().(string)
	write := func(status int, body string) {
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}
	switch path {
	case "/auth/v1/.well-known/jwks.json":
		write(200, string(f.keys))
	case "/rest/v1/rpc/claim_invitation":
		if args["p_code_hash"] != hash("test-only") || args["p_email_normalized"] != "test@example.invalid" {
			t.Error("claim fields")
		}
		if f.mode == "expired" || f.mode == "unknown" || !f.claimed.CompareAndSwap(false, true) {
			write(200, "null")
			return
		}
		write(200, `"`+leaseTime+`"`)
	case adminUsers:
		if f.mode == "exists" {
			write(422, `{"error_code":"email_exists"}`)
			return
		}
		f.owner.Store(args["id"].(string))
		_ = json.NewEncoder(w).Encode(account{ID: args["id"].(string), Email: "test@example.invalid"})
	case "/auth/v1/token":
		if args["password"] != " pass123" || args["email"] != "test@example.invalid" || r.URL.Query().Get("grant_type") != "password" {
			t.Error("credentials modified")
		}
		if f.mode == "bad" {
			write(400, `{"error_code":"invalid_credentials"}`)
			return
		}
		_ = json.NewEncoder(w).Encode(session{Access: f.token(""), Refresh: "fixture-refresh", TTL: 890})
	case adminUsers + "/" + owner:
		if r.Method == "DELETE" {
			if owner == uid {
				t.Error("existing account deleted")
			}
			f.deleted.Add(1)
			write(200, "{}")
			return
		}
		a := account{owner, "test@example.invalid", []identity{{"email", sub, "", owner}}}
		if f.mode == "google-only" {
			a.Identities[0].Provider = "google"
		}
		if f.mode == "linked" {
			a.Identities = append(a.Identities, identity{"google", uid, "", owner})
		}
		_ = json.NewEncoder(w).Encode(a)
	case "/rest/v1/rpc/admit_user", "/rest/v1/rpc/open_app_session":
		if args["p_provider_subject"] != sub || args["p_provider"] != "EMAIL" ||
			args["p_user_id"] != owner || args["p_session_id"] != sid || args["p_current_notice"] != notice {
			t.Error("untrusted binding")
		}
		if strings.HasSuffix(path, "admit_user") && (args["p_claim_until"] != leaseTime ||
			args["p_display_name"] != "Á" || args["p_username"] != "user_1" ||
			args["p_code_hash"] != hash("test-only") || args["p_accepted_notice"] != notice) {
			t.Error("admission fields")
		}
		switch f.mode {
		case "collision":
			write(409, `{"code":"23505","message":"duplicate idx_users_username_ci"}`)
		case "rollback":
			write(400, `{"code":"23503","message":"private sql"}`)
		case "lost":
			write(502, "gateway")
		case "direct":
			write(400, `{"code":"P0001","message":"ACCESS_NOT_AVAILABLE"}`)
		default:
			if f.mode == "stale" && args["p_accepted_notice"] != notice {
				write(400, `{"code":"P0001","message":"NOTICE_ACCEPTANCE_REQUIRED"}`)
				return
			}
			f.opened.Add(1)
			write(200, `"`+leaseTime+`"`)
		}
	case "/rest/v1/rpc/session_user_info":
		f.reads.Add(1)
		if f.mode == "down" {
			write(500, "unavailable")
		} else if f.mode == "direct" || args["p_user_id"] != owner || args["p_session_id"] != sid {
			write(200, "null")
		} else {
			_ = json.NewEncoder(w).Encode(user{ID: owner, Username: "user_1", DisplayName: "Á"})
		}
	default:
		t.Error("unexpected provider call")
		write(500, "{}")
	}
}

type recorder struct{ *httptest.ResponseRecorder }

func (recorder) SetReadDeadline(time.Time) error { return nil }

func send(h http.Handler, data string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	h.ServeHTTP(recorder{w}, httptest.NewRequest("POST", "/", strings.NewReader(data)))
	return w
}

func TestEmail(t *testing.T) {
	loginBody := "{" + credentials + "}"
	for _, tc := range []struct {
		mode, body string
		status int
		code string
		deleted int32
	}{
		{"ok", signup, 201, `"email_ownership_verified":false`, 0},
		{"exists", signup, 403, "REGISTRATION_NOT_AVAILABLE", 0},
		{"expired", signup, 403, "REGISTRATION_NOT_AVAILABLE", 0},
		{"unknown", signup, 403, "REGISTRATION_NOT_AVAILABLE", 0},
		{"collision", signup, 409, "USERNAME_UNAVAILABLE", 1},
		{"rollback", signup, 503, "SERVICE_UNAVAILABLE", 1},
		{"lost", signup, 503, "SERVICE_UNAVAILABLE", 0},
		{"ok", loginBody, 200, `"expires_in":890`, 0},
		{"bad", loginBody, 401, "INVALID_CREDENTIALS", 0},
		{"linked", loginBody, 403, "ACCESS_NOT_AVAILABLE", 0},
		{"google-only", loginBody, 403, "ACCESS_NOT_AVAILABLE", 0},
		{"direct", loginBody, 403, "ACCESS_NOT_AVAILABLE", 0},
		{"stale", loginBody, 403, `"current_notice_version":"poc-email-v1"`, 0},
		{"stale", "{"+credentials+`,"notice_version":"old"}`, 403, "NOTICE_ACCEPTANCE_REQUIRED", 0},
		{"stale", "{"+credentials+`,"notice_version":"poc-email-v1"}`, 200, `"expires_in":890`, 0},
	} {
		t.Run(tc.mode, func(t *testing.T) {
			f := fake(t, tc.mode)
			w := send(Email(f.cfg, middleware.NewLimiter(), tc.body == signup), tc.body)
			msg := w.Body.String()
			if w.Code != tc.status || !strings.Contains(msg, tc.code) || w.Header().Get("Cache-Control") != "no-store" ||
				f.deleted.Load() != tc.deleted || strings.Contains(msg, "private sql") ||
				(w.Code >= 400 && (strings.Contains(msg, "token") || f.opened.Load() != 0)) {
				t.Fatalf("expected %d got %d, deletes %d", tc.status, w.Code, f.deleted.Load())
			}
		})
	}
}

func TestInvitationRace(t *testing.T) {
	f := fake(t, "ok")
	h := Email(f.cfg, middleware.NewLimiter(), true)
	results := make(chan int, 2)
	for range 2 {
		go func() { results <- send(h, signup).Code }()
	}
	x, y := <-results, <-results
	if min(x,y) != 201 || max(x,y) != 403 || f.opened.Load() != 1 {
		t.Fatalf("race: %d %d", x, y)
	}
}

func TestValidationAndLimits(t *testing.T) {
	f := fake(t, "expired")
	h := Email(f.cfg, middleware.NewLimiter(), true)
	for _, data := range []string{
		strings.Replace(signup, "User_1", "Đẹp", 1), strings.Replace(signup, " pass123", "short", 1),
		strings.Replace(signup, "User_1", "ab", 1), strings.Replace(signup, "User_1", strings.Repeat("a",21), 1),
		strings.Replace(signup, `A\u0301`, strings.Repeat("a",51), 1), strings.Replace(signup, "email", "Email", 1),
	} {
		if send(h, data).Code != 422 {
			t.Error("validation")
		}
	}
	if w := send(h, strings.Replace(signup, notice, "old", 1)); w.Code != 403 || !strings.Contains(w.Body.String(), "NOTICE_ACCEPTANCE_REQUIRED") {
		t.Error("wrong notice")
	}
	for range 2 {
		if send(h, signup).Code != 403 {
			t.Error("premature limit")
		}
	}
	if w := send(h, signup); w.Code != 429 || w.Header().Get("Retry-After") == "" {
		t.Error("registration limit")
	}
	f = fake(t, "bad")
	h = Email(f.cfg, middleware.NewLimiter(), false)
	for i := range 6 {
		w := send(h, "{"+credentials+"}")
		if (i < 5 && w.Code != 401) || (i == 5 && w.Code != 429) {
			t.Error("login limit")
		}
	}
}

func TestGuard(t *testing.T) {
	for _, mode := range []string{"ok", "direct", "down"} {
		f := fake(t, mode)
		h := Guard(f.cfg, func(w http.ResponseWriter, r *http.Request, p Principal) {
			if p.UserID != uid || p.SessionID != sid {
				t.Error("actor")
			}
			w.WriteHeader(204)
		})
		check := func(token string, want int) {
			r := httptest.NewRequest("GET", "/", nil)
			r.Header.Set("Authorization", "Bearer "+token)
			w := httptest.NewRecorder()
			h(w, r)
			if w.Code != want {
				t.Errorf("guard %s: got %d want %d", mode, w.Code, want)
			}
		}
		for _, claim := range []string{"iss","aud","exp","sub","session_id","role"} {
			check(f.token(claim), 401)
		}
		check(fmt.Sprintf("%sx", f.token("")), 401)
		for range 2 {
			check(f.token(""), map[string]int{"ok":204,"direct":403,"down":503}[mode])
		}
		if f.reads.Load() != 2 {
			t.Error("session check count")
		}
	}
}

func TestAuthKeysAcrossPeers(t *testing.T) {
	for _, registration := range []bool{true, false} {
		limit, data, want, mode := 5, "{"+credentials+"}", 401, "bad"
		if registration {
			limit, data, want, mode = 3, signup, 403, "expired"
		}
		f := fake(t, mode)
		h := Email(f.cfg, middleware.NewLimiter(), registration)
		for i := 0; i <= limit; i++ {
			r := httptest.NewRequest("POST", "/", strings.NewReader(data))
			r.RemoteAddr = fmt.Sprintf("192.0.2.%d:5000", i+1)
			w := httptest.NewRecorder()
			h(recorder{w}, r)
			if i < limit && w.Code != want || i == limit && (w.Code != 429 || w.Header().Get("Retry-After") == "") {
				t.Fatal("identifier or invitation quota")
			}
			data = strings.Replace(data, " Test@Example.invalid ", "test@example.invalid", 1)
		}
	}
}
