package videos

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"zexen/internal/config"
	"zexen/internal/lib/apperror"
	"zexen/internal/lib/supabase"
	"zexen/internal/middleware"
	"zexen/internal/modules/auth"
)

type feedPage struct {
	Videos []json.RawMessage `json:"videos"`
	Next *string `json:"next_cursor"`
	More bool `json:"has_more"`
	Mode string `json:"feed_mode"`
	Cold bool `json:"cold_start"`
	Empty *string `json:"empty_reason"`
}

func Feed(cfg config.Config, limiter *middleware.Limiter) http.HandlerFunc {
	keys := middleware.CursorKeys{Owner: []byte(cfg.CursorOwner), Signing: []byte(cfg.CursorSigning)}
	return auth.Guard(cfg, func(w http.ResponseWriter, r *http.Request, p auth.Principal) {
		if !middleware.Allow(w, limiter.ReserveUser(r.Pattern, p.UserID, 0), "RATE_LIMITED") {
			return
		}
		if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
			apperror.Write(w, 400)
			return
		}
		page, ok := middleware.ReadPage(w, r)
		if !ok {
			return
		}
		args := map[string]any{
			"p_actor": p.UserID, "p_session": p.SessionID, "p_limit": page.Limit, "p_mode": page.Mode,
			"p_creation": page.CreationID, "p_replay": page.Replay, "p_feed": nil, "p_offset": 0,
		}
		if page.Cursor != "" {
			pos, valid := keys.Verify(w, p.UserID, page, time.Now())
			if !valid {
				return
			}
			args["p_creation"], args["p_replay"] = nil, nil
			args["p_feed"], args["p_offset"] = pos.Feed.SessionID, pos.Feed.Offset
		}
		if page.Cursor == "" && page.Mode == "hybrid" {
			ctx, cancel := context.WithTimeout(r.Context(), time.Second)
			var ready bool
			params := map[string]string{"p_actor": p.UserID, "p_session": p.SessionID, "p_creation": page.CreationID}
			failure := supabase.Admin(ctx, cfg, "POST", "/rest/v1/rpc/prepare_profile", params, &ready)
			cancel()
			if failure != nil {
				slog.Warn("profile unavailable", "code", "PROFILE_FALLBACK")
			}
		}
		var res struct {
			feedPage
			middleware.FeedPosition
			Code string `json:"code"`
			Replay bool `json:"replay"`
		}
		if supabase.Admin(r.Context(), cfg, "POST", "/rest/v1/rpc/read_feed", args, &res) != nil {
			apperror.Write(w, 503)
			return
		}
		if res.Code != "OK" {
			apperror.Business(w, res.Code)
			return
		}
		if res.Mode != page.Mode || res.Videos == nil || len(res.Videos) > page.Limit ||
			(len(res.Videos) == 0) != (res.Empty != nil) || res.More && len(res.Videos) != page.Limit {
			apperror.Write(w, 503)
			return
		}
		res.Next = nil
		if res.More {
			page.Replay = res.Replay
			cursor, valid := keys.Sign(p.UserID, page.Filter, middleware.Position{Feed: &res.FeedPosition})
			if !valid {
				apperror.Write(w, 503)
				return
			}
			res.Next = &cursor
		}
		_ = json.NewEncoder(w).Encode(res.feedPage)
	})
}
