package social

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"zexen/internal/config"
	"zexen/internal/lib/apperror"
	"zexen/internal/lib/supabase"
	"zexen/internal/middleware"
	"zexen/internal/modules/auth"
)

func Comments(cfg config.Config, limiter *middleware.Limiter) http.HandlerFunc {
	keys := middleware.CursorKeys{Owner: []byte(cfg.CursorOwner), Signing: []byte(cfg.CursorSigning)}
	return auth.Guard(cfg, func(w http.ResponseWriter, r *http.Request, p auth.Principal) {
		if !middleware.Allow(w, limiter.ReserveUser(r.Pattern, p.UserID, 0), "RATE_LIMITED") {
			return
		}
		id := strings.ToLower(r.PathValue("id"))
		if !idPattern.MatchString(id) {
			apperror.Write(w, 422)
			return
		}
		if r.Method != "POST" && (r.ContentLength != 0 || len(r.TransferEncoding) > 0) {
			apperror.Write(w, 400)
			return
		}
		var page middleware.PageRequest
		args := map[string]any{"p_actor": p.UserID, "p_session": p.SessionID, "p_target": id,
			"p_action": r.Method, "p_text": nil, "p_limit": nil, "p_before": nil, "p_last": nil}
		switch r.Method {
		case "GET", "HEAD":
			var ok bool
			page, ok = middleware.ReadPage(w, r)
			if !ok {
				return
			}
			args["p_action"], args["p_limit"] = "GET", page.Limit
			if page.Cursor != "" {
				pos, valid := keys.Verify(w, p.UserID, page, time.Now())
				if !valid {
					return
				}
				args["p_before"], args["p_last"] = pos.Last.CreatedAt, pos.Last.ID
			}
		case "POST":
			var content CreateComment
			if !middleware.ReadJSON(w, r, &content) {
				return
			}
			if strings.TrimSpace(string(content.Content)) == "" {
				apperror.Write(w, 422)
				return
			}
			args["p_text"] = content.Content
		}
		var res struct {
			Code string `json:"code"`
			Items middleware.Items[Comment] `json:"items"`
			Created
		}
		if supabase.Admin(r.Context(), cfg, "POST", "/rest/v1/rpc/comments_api", args, &res) != nil {
			apperror.Write(w, 503)
			return
		}
		switch res.Code {
		case "EMPTY":
			w.WriteHeader(204)
		case "CREATED":
			if res.Comment.VideoID != id || res.Count < 1 {
				apperror.Write(w, 503)
				return
			}
			w.WriteHeader(201)
			_ = json.NewEncoder(w).Encode(res.Created)
		case "OK":
			if res.Items == nil || page.Limit < 1 {
				apperror.Write(w, 503)
				return
			}
			out := middleware.Page[Comment]{Items: res.Items}
			if len(out.Items) > page.Limit {
				out.Items = out.Items[:page.Limit]
				last := out.Items[page.Limit-1]
				next, valid := keys.Sign(p.UserID, page.Filter, middleware.Position{
					Last: &middleware.Last{CreatedAt: last.CreatedAt, ID: last.ID},
				})
				if !valid {
					apperror.Write(w, 503)
					return
				}
				out.NextCursor, out.HasMore = &next, true
			}
			_ = json.NewEncoder(w).Encode(out)
		default:
			apperror.Business(w, res.Code)
		}
	})
}
