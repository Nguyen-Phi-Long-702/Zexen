package auth

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"zexen/internal/middleware"
)

const refreshBody = `{"session_id":"` + sid + `","refresh_token":"private-refresh"}`

func (f *fixture) serveSession(t *testing.T, w http.ResponseWriter, r *http.Request) {
	mode := strings.TrimPrefix(f.mode, "session:")
	path := r.URL.Path
	reply := func(v any) { _ = json.NewEncoder(w).Encode(v) }
	fail := func(status int) {
		w.WriteHeader(status)
		reply(map[string]string{"message": "private-response"})
	}
	key := "admin"
	if path == "/auth/v1/token" || path == "/auth/v1/logout" || strings.HasSuffix(path, "jwks.json") {
		key = "public"
	}
	if r.Header.Get("apikey") != key || path != "/auth/v1/logout" && len(r.Header.Values("Authorization")) != 0 {
		t.Error("wrong credential scope")
	}
	var args map[string]string
	if r.Method == "POST" && path != "/auth/v1/logout" && json.NewDecoder(r.Body).Decode(&args) != nil {
		t.Error("bad request shape")
	}
	u := user{ID: uid, Username: "tester", DisplayName: "Test"}
	switch path {
	case "/rest/v1/rpc/refresh_app_session":
		n := f.reads.Add(1)
		expected := sid
		if mode == "session-b" {
			expected = sub
		}
		if len(args) != 1 || args["p_session_id"] != expected {
			t.Error("unexpected identity in preflight")
		}
		switch {
		case mode == "deadlock" || mode == "retry" && n <= 2:
			w.WriteHeader(500)
			reply(map[string]string{"code": "40P01"})
			return
		case mode == "db" || mode == "final-db" && n == 2:
			fail(500)
			return
		case mode == "missing" || f.revoked.Load() || mode == "race" && n == 2:
			reply(nil)
			return
		}
		start := time.Now().UTC().Truncate(24 * time.Hour)
		row := sessionProof{u, sid, "EMAIL", sub, "INVITED_EMAIL", start, start, start.Add(168 * time.Hour)}
		switch mode {
		case "google":
			row.Provider, row.Subject, row.Provenance = "GOOGLE", googleSub, "ADMIN_REVIEW"
		case "session-b":
			row.SessionID = sub
		case "owner-b":
			row.User.ID = sub
		case "unproven":
			row.Provenance = "INVITED_GOOGLE"
		case "expired":
			row.Created, row.Expires = start.Add(-168*time.Hour), start
		case "changed":
			if n == 2 {
				row.Approved = start.Add(time.Second)
			}
		}
		reply(row)
	case "/auth/v1/token":
		f.exchanges.Add(1)
		if r.URL.RawQuery != "grant_type=refresh_token" || len(args) != 1 || args["refresh_token"] != "private-refresh" {
			t.Error("wrong grant")
		}
		if f.active.Add(1) != 1 {
			t.Error("overlapping exchange")
		}
		defer f.active.Add(-1)
		switch mode {
		case "timeout":
			<-r.Context().Done()
			return
		case "provider":
			fail(503)
			return
		case "denied":
			fail(400)
			return
		case "concurrent":
			time.Sleep(20 * time.Millisecond)
		}
		token := f.token("")
		switch mode {
		case "iss", "aud", "exp", "session_id", "sub":
			token = f.token(mode)
		case "signature":
			token += "x"
		case "alg":
			token = "eyJhbGciOiJIUzI1NiIsImtpZCI6ImZpeHR1cmUifQ.e30.AA"
		}
		reply(session{Access: token, Refresh: "new-refresh", TTL: 895})
	case "/auth/v1/.well-known/jwks.json":
		if mode == "jwks" {
			fail(503)
			return
		}
		reply(json.RawMessage(f.keys))
	case adminUsers + "/" + uid:
		a := account{ID: uid, Identities: []identity{{Provider: "email", ID: sub, UserID: uid}}}
		switch mode {
		case "admin":
			fail(502)
			return
		case "absent":
			a.Identities = nil
		case "linked":
			a.Identities = append(a.Identities, identity{Provider: "google", Subject: googleSub, UserID: uid})
		case "provider-change":
			a.Identities[0].Provider = "google"
		case "wrong-subject":
			a.Identities[0].ID = uid
		case "google":
			a.Identities[0] = identity{Provider: "google", Subject: googleSub, UserID: uid}
		}
		reply(a)
	case "/rest/v1/rpc/revoke_app_session":
		if len(args) != 2 || args["p_user_id"] != uid || args["p_session_id"] != sid {
			t.Error("wrong revoke target")
		}
		if mode == "db" {
			fail(503)
			return
		}
		f.revoked.Store(mode != "missing")
		reply(f.revoked.Load())
	case "/auth/v1/logout":
		f.signouts.Add(1)
		p, status := verify(r.Context(), f.cfg, strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "))
		if status != 0 || p != (Principal{uid, sid}) || !f.revoked.Load() ||
			r.Method != "POST" || r.URL.RawQuery != "scope=local" {
			t.Error("unsafe sign-out")
		}
		switch mode {
		case "pending":
			fail(503)
		case "ambiguous":
			fail(200)
		default:
			w.WriteHeader(204)
		}
	case "/rest/v1/rpc/session_user_info":
		if f.revoked.Load() {
			reply(nil)
		} else {
			reply(u)
		}
	default:
		t.Error("unexpected operation")
		fail(500)
	}
}

func TestRefresh(t *testing.T) {
	for _, mode := range strings.Fields("ok google retry concurrent session-b owner-b expired unproven missing changed race denied iss aud exp session_id sub signature alg absent linked wrong-subject provider-change db deadlock final-db admin provider timeout jwks") {
		t.Run(mode, func(t *testing.T) {
			f := fake(t, "session:"+mode)
			h := RefreshSession(f.cfg, middleware.NewLimiter())
			want := 401
			switch mode {
			case "ok", "google", "retry", "concurrent":
				want = 200
			case "db", "final-db", "admin", "provider", "timeout", "jwks", "deadlock":
				want = 503
			}
			if mode == "concurrent" {
				results := make(chan int, 2)
				for range 2 {
					go func() { results <- send(h, refreshBody).Code }()
				}
				first, second := <-results, <-results
				if first != 200 || second != 200 || f.exchanges.Load() != 2 {
					t.Fatal("provider reuse")
				}
			}
			data := refreshBody
			if mode == "session-b" {
				data = strings.Replace(data, sid, sub, 1)
			}
			w := send(h, data)
			if mode == "session-b" && f.exchanges.Load() != 1 {
				t.Fatal("missing cross-session exchange")
			}
			body := w.Body.String()
			if w.Code != want || w.Header().Get("Cache-Control") != "no-store" ||
				strings.Contains(body, "private-") || strings.Contains(body, "provider_subject") ||
				want == 401 && !strings.Contains(body, "SESSION_INVALID") ||
				want != 200 && strings.Contains(body, "new-refresh") {
				t.Fatalf("got %d want %d", w.Code, want)
			}
			if want == 200 {
				var res SessionResponse
				if json.Unmarshal(w.Body.Bytes(), &res) != nil || res.User.ID != uid || res.Session.ID != sid ||
					res.Session.TTL != 895 || res.Session.Refresh != "new-refresh" ||
					!res.Session.Expires.Equal(time.Now().UTC().Truncate(24*time.Hour).Add(168*time.Hour)) {
					t.Fatal("unexpected response")
				}
			}
			if mode == "deadlock" && f.reads.Load() != 3 || mode == "retry" && f.exchanges.Load() != 1 ||
				mode == "timeout" && (f.exchanges.Load() != 1 || f.revoked.Load()) {
				t.Fatal("unsafe retry")
			}
		})
	}
}

func TestLogout(t *testing.T) {
	for _, mode := range []string{"ok", "pending", "ambiguous", "db", "missing"} {
		f := fake(t, "session:"+mode)
		h := Logout(f.cfg)
		r := httptest.NewRequest("POST", "/", nil)
		r.Header.Set("Authorization", "Bearer "+f.token(""))
		for range 2 {
			w := httptest.NewRecorder()
			h(w, r)
			body := w.Body.String()
			switch mode {
			case "ok":
				if w.Code != 204 || body != "" {
					t.Fatal("logout")
				}
			case "db", "missing":
				if w.Code != map[string]int{"db": 503, "missing": 401}[mode] ||
					f.signouts.Load() != 0 || strings.Contains(body, "app_session_revoked") {
					t.Fatal("unconfirmed revoke")
				}
			default:
				if w.Code != 503 || !strings.Contains(body, "AUTH_REVOCATION_PENDING") ||
					!strings.Contains(body, `"app_session_revoked":true`) || !strings.Contains(body, `"retryable":false`) {
					t.Fatal("ambiguous sign-out")
				}
			}
		}
		if f.revoked.Load() {
			w := httptest.NewRecorder()
			Guard(f.cfg, func(http.ResponseWriter, *http.Request, Principal) { t.Error("old JWT") })(w, r)
			if w.Code != 403 || send(RefreshSession(f.cfg, middleware.NewLimiter()), refreshBody).Code != 401 ||
				f.exchanges.Load() != 0 {
				t.Fatal("revoked session accepted")
			}
		}
	}
}

func TestAuthRedaction(t *testing.T) {
	var logs bytes.Buffer
	old := slog.Default()
	defer slog.SetDefault(old)
	slog.SetDefault(slog.New(slog.NewJSONHandler(&logs, nil)))
	f := fake(t, "session:provider")
	g := fake(t, "rollback")
	for _, w := range []*httptest.ResponseRecorder{
		send(RefreshSession(f.cfg, middleware.NewLimiter()), refreshBody),
		send(Email(g.cfg, middleware.NewLimiter(), true), signup),
		send(Google(f.cfg, middleware.NewLimiter()), `{"challenge_id":"`+sid+`","nonce":"private-nonce","id_token":"private-id"}`),
	} {
		for _, secret := range []string{"private-", "private sql", "test-only", "pass123", "example.invalid", "fixture-refresh", "eyJ"} {
			if w.Code < 400 || strings.Contains(w.Body.String()+logs.String(), secret) {
				t.Fatal("sensitive diagnostic")
			}
		}
	}
}
