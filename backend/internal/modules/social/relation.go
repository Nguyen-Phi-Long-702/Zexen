package social

import (
	"encoding/json"
	"net/http"
	"regexp"
	"strings"

	"zexen/internal/config"
	"zexen/internal/lib/apperror"
	"zexen/internal/lib/supabase"
	"zexen/internal/middleware"
	"zexen/internal/modules/auth"
)

var idPattern = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

func Relation(cfg config.Config, limiter *middleware.Limiter) http.HandlerFunc {
	return auth.Guard(cfg, func(w http.ResponseWriter, r *http.Request, p auth.Principal) {
		if !middleware.Allow(w, limiter.ReserveUser(r.Pattern, p.UserID, 0), "RATE_LIMITED") {
			return
		}
		id := strings.ToLower(r.PathValue("id"))
		if !idPattern.MatchString(id) {
			apperror.Write(w, 422)
			return
		}
		if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
			apperror.Write(w, 400)
			return
		}
		kind := "like"
		if strings.HasSuffix(r.Pattern, "/follow") {
			kind = "follow"
		}
		desired := r.Method == http.MethodPut
		args := map[string]any{"p_actor": p.UserID, "p_session": p.SessionID,
			"p_kind": kind, "p_target": id, "p_desired": desired}
		var reply struct {
			Code string `json:"code"`
			Like
			Follow
		}
		if supabase.Admin(r.Context(), cfg, "POST", "/rest/v1/rpc/set_relation", args, &reply) != nil {
			apperror.Write(w, 503)
			return
		}
		if reply.Code != "OK" {
			apperror.Business(w, reply.Code)
			return
		}
		var dto any = reply.Like
		state, count := reply.Liked, reply.Like.Count
		if kind == "follow" {
			dto = reply.Follow
			state, count = reply.Following, reply.Follow.Count
		}
		if desired != state || desired && count == nil || count != nil && *count < 0 {
			apperror.Write(w, 503)
			return
		}
		_ = json.NewEncoder(w).Encode(dto)
	})
}
