package videos

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"zexen/internal/config"
	"zexen/internal/lib/apperror"
	"zexen/internal/lib/cloudinary"
	"zexen/internal/lib/supabase"
	"zexen/internal/middleware"
	"zexen/internal/modules/auth"
)

func Manage(cfg config.Config, limiter *middleware.Limiter) http.HandlerFunc {
	return auth.Guard(cfg, func(w http.ResponseWriter, r *http.Request, p auth.Principal) {
		if !middleware.Allow(w, limiter.ReserveUser(r.Pattern, p.UserID, 0), "RATE_LIMITED") {
			return
		}
		id := strings.ToLower(r.PathValue("id"))
		if id == "me" && r.Pattern == "GET /api/v1/users/{id}/videos" {
			id = p.UserID
		}
		if !uuid.MatchString(id) {
			apperror.Write(w, 422)
			return
		}
		if r.Method != "PATCH" && (r.ContentLength != 0 || len(r.TransferEncoding) != 0) {
			apperror.Write(w, 400)
			return
		}
		args := map[string]any{"p_actor": p.UserID, "p_session": p.SessionID, "p_video": id}
		if r.Method == "GET" || r.Method == "HEAD" {
			readVideos(w, r, cfg, p.UserID, id, args)
			return
		}
		args["p_action"], args["p_hidden"], args["p_checked"] = "DELETE", nil, nil
		if r.Method == "PATCH" {
			var change ChangeVisibility
			if !middleware.ReadJSON(w, r, &change) {
				return
			}
			args["p_action"], args["p_hidden"] = "OWNER", *change.Hidden
		}
		ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
		defer cancel()
		for range 2 {
			var res struct {
				Code string `json:"code"`
				Token string `json:"token"`
				Assets []cloudinary.Asset `json:"assets"`
				Data json.RawMessage `json:"data"`
			}
			if supabase.Admin(ctx, cfg, "POST", "/rest/v1/rpc/change_video", args, &res) != nil {
				apperror.Write(w, 503)
				return
			}
			switch res.Code {
			case "CHECK":
				if args["p_checked"] != nil || !uuid.MatchString(res.Token) || !cloudinary.Available(ctx, cfg, res.Assets) {
					apperror.Business(w, "MEDIA_UNAVAILABLE")
					return
				}
				args["p_checked"] = res.Token
				continue
			case "EMPTY":
				w.WriteHeader(204)
			case "OK", "PENDING":
				if res.Code == "PENDING" {
					w.WriteHeader(202)
				}
				_ = json.NewEncoder(w).Encode(res.Data)
			default:
				apperror.Business(w, res.Code)
			}
			return
		}
	})
}

func readVideos(w http.ResponseWriter, r *http.Request, cfg config.Config, actor, id string, args map[string]any) {
	keys := middleware.CursorKeys{Owner: []byte(cfg.CursorOwner), Signing: []byte(cfg.CursorSigning)}
	var page middleware.PageRequest
	list := r.Pattern == "GET /api/v1/users/{id}/videos"
	args["p_before"], args["p_last"], args["p_owner"], args["p_limit"], args["p_filter"] = nil, nil, nil, 1, nil
	if list {
		var ok bool
		page, ok = middleware.ReadPage(w, r)
		if !ok {
			return
		}
		args["p_owner"], args["p_video"], args["p_limit"] = id, nil, page.Limit
		if page.Status != "" {
			args["p_filter"] = page.Status
		}
		if page.Cursor != "" {
			pos, ok := keys.Verify(w, actor, page, time.Now())
			if !ok {
				return
			}
			args["p_before"], args["p_last"] = pos.Last.CreatedAt, pos.Last.ID
		}
	}
	var result struct {
		Code string `json:"code"`
		Items []json.RawMessage `json:"items"`
	}
	if supabase.Admin(r.Context(), cfg, "POST", "/rest/v1/rpc/read_videos", args, &result) != nil {
		apperror.Write(w, 503)
		return
	}
	if result.Code != "OK" {
		apperror.Business(w, result.Code)
		return
	}
	if !list {
		if len(result.Items) != 1 {
			apperror.Write(w, 503)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]json.RawMessage{"video": result.Items[0]})
		return
	}
	out := middleware.Page[json.RawMessage]{Items: result.Items}
	if len(out.Items) > page.Limit {
		out.Items = out.Items[:page.Limit]
		var last middleware.Last
		if json.Unmarshal(out.Items[page.Limit-1], &last) != nil {
			apperror.Write(w, 503)
			return
		}
		next, ok := keys.Sign(actor, page.Filter, middleware.Position{Last: &last})
		if !ok {
			apperror.Write(w, 503)
			return
		}
		out.NextCursor, out.HasMore = &next, true
	}
	_ = json.NewEncoder(w).Encode(out)
}
