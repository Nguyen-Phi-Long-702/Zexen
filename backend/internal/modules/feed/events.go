package feed

import (
	"encoding/json"
	"net/http"

	"zexen/internal/config"
	"zexen/internal/lib/apperror"
	"zexen/internal/lib/supabase"
	"zexen/internal/middleware"
	"zexen/internal/modules/auth"
)

func Record(cfg config.Config, limiter *middleware.Limiter) http.HandlerFunc {
	return auth.Guard(cfg, func(w http.ResponseWriter, r *http.Request, p auth.Principal) {
		var batch Events
		if !middleware.ReadJSON(w, r, &batch) {
			return
		}
		size := len(batch.Events)
		if !middleware.Allow(w, limiter.ReserveUser(r.Pattern, p.UserID, size), "RATE_LIMITED") {
			return
		}
		args := map[string]any{"p_actor": p.UserID, "p_session": p.SessionID, "p_events": batch.Events}
		var result struct {
			Receipt
			Code string `json:"code"`
		}
		if supabase.Admin(r.Context(), cfg, "POST", "/rest/v1/rpc/record_events", args, &result) != nil {
			apperror.Write(w, 503)
			return
		}
		if result.Code != "" {
			apperror.Business(w, result.Code)
			return
		}
		if !result.Receipt.valid(size) {
			apperror.Write(w, 503)
			return
		}
		_ = json.NewEncoder(w).Encode(result.Receipt)
	})
}

func (r Receipt) valid(size int) bool {
	return r.Rejected != nil && r.Accepted >= 0 && r.Duplicates >= 0 &&
		r.Accepted+r.Duplicates+len(r.Rejected) == size &&
		r.CountedViews >= 0 && r.CountedViews <= r.Accepted
}
