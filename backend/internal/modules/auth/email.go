package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"log/slog"
	"math"
	"net"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"zexen/internal/config"
	"zexen/internal/lib/apperror"
	"zexen/internal/lib/supabase"
	"zexen/internal/middleware"
)

const notice = "poc-email-v1"
const adminUsers = "/auth/v1/admin/users"

var username = regexp.MustCompile(`^[a-zA-Z0-9_]{3,20}$`)

type login struct {
	Email    middleware.Text `json:"email" validate:"required"`
	Password string          `json:"password" validate:"min=8"`
	Notice   *string         `json:"notice_version" validate:"omitempty,min=1"`
}

type registration struct {
	Email       middleware.Text `json:"email" validate:"required"`
	Password    string          `json:"password" validate:"min=8"`
	Notice      string          `json:"notice_version" validate:"required"`
	Invitation  string          `json:"invitation_code" validate:"required"`
	Username    string          `json:"username" validate:"required"`
	DisplayName middleware.Text `json:"display_name" validate:"min=1,max=50"`
}

type session struct {
	Access  string    `json:"access_token"`
	Refresh string    `json:"refresh_token"`
	TTL     int       `json:"expires_in"`
	ID      string    `json:"session_id"`
	Expires time.Time `json:"app_expires_at"`
}

type identity struct {
	Provider string `json:"provider"`
	ID       string `json:"identity_id"`
	UserID   string `json:"user_id"`
}

type account struct {
	ID         string     `json:"id"`
	Email      string     `json:"email"`
	Identities []identity `json:"identities"`
}

func hash(value string) string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte(value)))
}

func requireNotice(w http.ResponseWriter, version string) {
	apperror.WriteCode(w, 403, "NOTICE_ACCEPTANCE_REQUIRED", map[string]string{"current_notice_version": version})
}

func unavailable(w http.ResponseWriter) {
	apperror.WriteCode(w, 403, "REGISTRATION_NOT_AVAILABLE", nil)
}

func Email(cfg config.Config, limiter *middleware.Limiter, register bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		var in login
		var reg registration
		rule := middleware.Rule{Name: "login", Limit: 5, Window: 15 * time.Minute}
		if register {
			if !middleware.ReadJSON(w, r, &reg) {
				return
			}
			reg.DisplayName = middleware.Text(strings.TrimSpace(string(reg.DisplayName)))
			if !username.MatchString(reg.Username) || reg.DisplayName == "" || strings.ContainsRune(string(reg.DisplayName), 0) {
				apperror.Write(w, 422)
				return
			}
			in = login{reg.Email, reg.Password, &reg.Notice}
			rule = middleware.Rule{Name: "register", Limit: 3, Window: time.Hour}
		} else if !middleware.ReadJSON(w, r, &in) {
			return
		}
		email := strings.ToLower(strings.TrimSpace(string(in.Email)))
		if !middleware.ValidEmail(email) {
			apperror.Write(w, 422)
			return
		}
		ip, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			ip = r.RemoteAddr
		}
		key := hash(email)
		if register {
			key = hash(reg.Invitation)
		}
		wait := limiter.Reserve(middleware.Charge{Rule: rule, Principal: "ip:" + ip, Count: 1},
			middleware.Charge{Rule: rule, Principal: "id:" + key, Count: 1})
		if wait > 0 {
			w.Header().Set("Retry-After", strconv.Itoa(int(math.Ceil(wait.Seconds()))))
			apperror.Write(w, 429)
			return
		}
		ctx := r.Context()
		var created, lease string
		if cfg.Publishable == "" || cfg.Key == "" {
			apperror.Write(w, 503)
			return
		}
		if register {
			if reg.Notice != notice {
				requireNotice(w, notice)
				return
			}
			args := map[string]string{"p_code_hash": key, "p_email_normalized": email}
			if supabase.Admin(ctx, cfg, "POST", "/rest/v1/rpc/claim_invitation", args, &lease) != nil {
				apperror.Write(w, 503)
				return
			}
			if lease == "" {
				unavailable(w)
				return
			}
			created = createAccount(ctx, cfg, w, email, in.Password)
			if created == "" {
				return
			}
			defer func() {
				if created != "" {
					slog.Warn("email admission aborted")
					if supabase.Admin(context.WithoutCancel(ctx), cfg, "DELETE", adminUsers+"/"+created, nil, nil) != nil {
						slog.Error("auth cleanup pending")
					}
				}
			}()
		}

		var s session
		if failure := supabase.Password(ctx, cfg, email, in.Password, &s); failure != nil {
			if !register && failure.Reason == "invalid_credentials" {
				apperror.WriteCode(w, 401, "INVALID_CREDENTIALS", nil)
			} else {
				apperror.Write(w, 503)
			}
			return
		}
		p, status := verify(ctx, cfg, s.Access)
		if status != 0 || s.TTL <= 0 || s.Refresh == "" || (register && created != p.UserID) {
			apperror.Write(w, 503)
			return
		}
		var a account
		if supabase.Admin(ctx, cfg, "GET", adminUsers+"/"+p.UserID, nil, &a) != nil {
			apperror.Write(w, 503)
			return
		}
		if a.ID != p.UserID || !strings.EqualFold(a.Email, email) || len(a.Identities) != 1 ||
			a.Identities[0].Provider != "email" || a.Identities[0].UserID != p.UserID ||
			!uuid.MatchString(a.Identities[0].ID) {
			apperror.WriteCode(w, 403, "ACCESS_NOT_AVAILABLE", nil)
			return
		}

		s.ID = p.SessionID
		args := map[string]any{
			"p_user_id": p.UserID, "p_session_id": s.ID, "p_provider": "EMAIL",
			"p_provider_subject": a.Identities[0].ID, "p_current_notice": notice, "p_accepted_notice": in.Notice,
		}
		rpc := "open_app_session"
		if register {
			rpc = "admit_user"
			args["p_username"], args["p_display_name"] = strings.ToLower(reg.Username), reg.DisplayName
			args["p_code_hash"], args["p_email_normalized"], args["p_claim_until"] = key, email, lease
		}
		failure := supabase.Admin(ctx, cfg, "POST", "/rest/v1/rpc/"+rpc, args, &s.Expires)
		// Mất phản hồi sau commit không chứng minh rollback. Xóa Auth lúc này sẽ cascade cả hồ sơ.
		if failure == nil || !sqlRejected(failure) {
			created = ""
		}
		if failure != nil {
			if register && created == "" {
				slog.Warn("email admission requires reconciliation")
			}
			writeFailure(w, failure, notice)
			return
		}
		if s.Expires.IsZero() {
			apperror.Write(w, 503)
			return
		}
		u, status := sessionUser(ctx, cfg, p)
		if status != 0 {
			apperror.Write(w, 503)
			return
		}
		if register {
			w.WriteHeader(201)
		}
		_ = json.NewEncoder(w).Encode(struct {
			User     user    `json:"user"`
			Session  session `json:"session"`
			Verified bool    `json:"email_ownership_verified"`
		}{u, s, false})
	}
}

func sqlRejected(f *supabase.Failure) bool {
	return f.Status >= 400 && (f.Code == "P0001" || strings.HasPrefix(f.Code, "23") ||
		strings.HasPrefix(f.Code, "22") || strings.HasPrefix(f.Code, "42") || f.Code == "40P01")
}

func writeFailure(w http.ResponseWriter, f *supabase.Failure, version string) {
	switch {
	case f.Code == "23505" && strings.Contains(f.Message, "idx_users_username_ci"):
		apperror.WriteCode(w, 409, "USERNAME_UNAVAILABLE", nil)
	case f.Message == "NOTICE_ACCEPTANCE_REQUIRED":
		requireNotice(w, version)
	case f.Message == "ACCESS_NOT_AVAILABLE":
		apperror.WriteCode(w, 403, "ACCESS_NOT_AVAILABLE", nil)
	case f.Message == "REGISTRATION_NOT_AVAILABLE":
		unavailable(w)
	default:
		apperror.Write(w, 503)
	}
}

func createAccount(ctx context.Context, cfg config.Config, w http.ResponseWriter, email, password string) string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	b[6], b[8] = b[6]&15|64, b[8]&63|128
	id := fmt.Sprintf("%x-%x-%x-%x-%x", b[:4], b[4:6], b[6:8], b[8:10], b[10:])
	// Auth Admin không kế thừa auto-confirm của signup. Quyền sở hữu hộp thư vẫn chưa được xác minh.
	body := map[string]any{"id": id, "email": email, "password": password, "email_confirm": true}
	var a account
	if f := supabase.Admin(ctx, cfg, "POST", adminUsers, body, &a); f != nil {
		switch f.Reason {
		case "email_exists", "user_already_exists":
			unavailable(w)
		case "weak_password", "validation_failed":
			apperror.Write(w, 422)
		default:
			slog.Warn("auth creation requires reconciliation")
			apperror.Write(w, 503)
		}
		return ""
	}
	if a.ID != id || !strings.EqualFold(a.Email, email) {
		slog.Warn("auth creation unconfirmed")
		unavailable(w)
		return ""
	}
	return id
}
