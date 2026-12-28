package auth

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"time"

	"zexen/internal/config"
	"zexen/internal/lib/apperror"
	"zexen/internal/lib/supabase"
	"zexen/internal/middleware"
)

type sessionProof struct {
	User       user      `json:"user"`
	SessionID  string    `json:"session_id"`
	Provider   string    `json:"provider"`
	Subject    string    `json:"provider_subject"`
	Provenance string    `json:"provenance"`
	Approved   time.Time `json:"approved_at"`
	Created    time.Time `json:"created_at"`
	Expires    time.Time `json:"expires_at"`
}

func readProof(ctx context.Context, cfg config.Config, id string) (*sessionProof, int) {
	var row *sessionProof
	args := map[string]string{"p_session_id": id}
	if supabase.Admin(ctx, cfg, "POST", "/rest/v1/rpc/refresh_app_session", args, &row) != nil {
		return nil, 503
	}
	if row == nil || row.SessionID != id || !uuid.MatchString(row.User.ID) ||
		(row.Provider != "EMAIL" && row.Provider != "GOOGLE") || strings.TrimSpace(row.Subject) == "" ||
		(row.Provenance != "INVITED_"+row.Provider && row.Provenance != "ADMIN_REVIEW") ||
		row.Approved.IsZero() || !row.Expires.Equal(row.Created.Add(7*24*time.Hour)) || !row.Expires.After(time.Now()) {
		return nil, 401
	}
	if row.User.Username == "" || row.User.DisplayName == "" {
		return nil, 503
	}
	return row, 0
}

func (p sessionProof) matches(a account) bool {
	if a.ID != p.User.ID || len(a.Identities) != 1 {
		return false
	}
	i := a.Identities[0]
	if i.UserID != p.User.ID || i.Provider != strings.ToLower(p.Provider) {
		return false
	}
	if p.Provider == "EMAIL" {
		return uuid.MatchString(i.ID) && i.ID == p.Subject
	}
	return i.Subject == p.Subject
}

func rotate(ctx context.Context, cfg config.Config, in Refresh) (SessionResponse, int) {
	before, status := readProof(ctx, cfg, in.SessionID)
	if status != 0 {
		return SessionResponse{}, status
	}
	var s session
	if f := supabase.Refresh(ctx, cfg, in.Token, &s); f != nil {
		if f.Status == 400 || f.Status == 401 || f.Status == 403 || f.Status == 422 {
			return SessionResponse{}, 401
		}
		return SessionResponse{}, 503
	}
	if s.Access == "" || s.Refresh == "" || s.TTL <= 0 {
		return SessionResponse{}, 503
	}
	p, status := verify(ctx, cfg, s.Access)
	if status != 0 {
		return SessionResponse{}, status
	}
	if p.UserID != before.User.ID || p.SessionID != before.SessionID {
		return SessionResponse{}, 401
	}
	var a account
	if f := supabase.Admin(ctx, cfg, "GET", adminUsers+"/"+p.UserID, nil, &a); f != nil {
		if f.Status == 404 && f.Reason == "user_not_found" {
			return SessionResponse{}, 401
		}
		return SessionResponse{}, 503
	}
	if !before.matches(a) {
		return SessionResponse{}, 401
	}
	after, status := readProof(ctx, cfg, p.SessionID)
	if status != 0 {
		return SessionResponse{}, status
	}
	if after.User.ID != p.UserID || after.Provider != before.Provider || after.Subject != before.Subject ||
		after.Provenance != before.Provenance || !after.Approved.Equal(before.Approved) ||
		!after.Created.Equal(before.Created) || !after.Expires.Equal(before.Expires) {
		return SessionResponse{}, 401
	}
	s.ID, s.Expires = p.SessionID, after.Expires.UTC()
	return SessionResponse{after.User, s}, 0
}

func RefreshSession(cfg config.Config, limiter *middleware.Limiter) http.HandlerFunc {
	var running sync.Map
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		var in Refresh
		if !middleware.ReadJSON(w, r, &in) {
			return
		}
		if !uuid.MatchString(in.SessionID) || strings.TrimSpace(in.Token) == "" {
			apperror.Write(w, 422)
			return
		}
		if !middleware.Allow(w, limiter.ReserveRefresh(middleware.PeerIP(r), in.SessionID), "RATE_LIMITED") {
			return
		}
		// Chỉ tuần tự hóa. Không chia sẻ token trả về với request khác có cùng ID công khai.
		done := make(chan struct{})
		for {
			wait, loaded := running.LoadOrStore(in.SessionID, done)
			if !loaded {
				break
			}
			select {
			case <-wait.(chan struct{}):
			case <-r.Context().Done():
				apperror.Write(w, 503)
				return
			}
		}
		defer func() {
			running.Delete(in.SessionID)
			close(done)
		}()
		res, status := rotate(r.Context(), cfg, in)
		switch status {
		case 0:
			_ = json.NewEncoder(w).Encode(res)
		case 401:
			apperror.WriteCode(w, 401, "SESSION_INVALID", nil)
		default:
			apperror.Write(w, 503)
		}
	}
}

func Logout(cfg config.Config) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if r.ContentLength != 0 {
			apperror.Write(w, 422)
			return
		}
		token, ok := bearer(r)
		if !ok {
			apperror.WriteCode(w, 401, "INVALID_TOKEN", nil)
			return
		}
		p, status := verify(r.Context(), cfg, token)
		if status == 401 {
			apperror.WriteCode(w, 401, "INVALID_TOKEN", nil)
			return
		}
		var revoked *bool
		args := map[string]string{"p_user_id": p.UserID, "p_session_id": p.SessionID}
		if status != 0 || supabase.Admin(r.Context(), cfg, "POST", "/rest/v1/rpc/revoke_app_session", args, &revoked) != nil || revoked == nil {
			apperror.Write(w, 503)
			return
		}
		if !*revoked {
			apperror.WriteCode(w, 401, "SESSION_INVALID", nil)
			return
		}
		if supabase.SignOut(context.WithoutCancel(r.Context()), cfg, token) != nil {
			apperror.WriteCode(w, 503, "AUTH_REVOCATION_PENDING", RevocationPending{Revoked: true})
			return
		}
		w.WriteHeader(204)
	}
}
