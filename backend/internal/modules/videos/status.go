package videos

import (
	"encoding/json"
	"net/http"
	"slices"
	"strings"

	"zexen/internal/config"
	"zexen/internal/lib/apperror"
	"zexen/internal/lib/supabase"
	"zexen/internal/middleware"
	"zexen/internal/modules/auth"
)

type uploadStatus struct {
	Key      string `json:"upload_request_id"`
	Resource struct {
		Kind string `json:"kind"`
		ID   string `json:"id"`
	} `json:"resource"`
	State     string  `json:"state"`
	Error     *string `json:"error_code"`
	Cleanup   bool    `json:"cleanup_pending"`
	VideoID   *string `json:"video_id"`
	Status    *string `json:"status"`
	Embedding *string `json:"embedding_status"`
	Avatar    *string `json:"avatar_url,omitempty"`
}

func validVideoState(status, embedding string) bool {
	return slices.Contains([]string{"UPLOADING", "PROCESSING", "PUBLISHED", "HIDDEN", "FAILED", "DELETED"}, status) &&
		slices.Contains([]string{"PENDING", "READY", "FAILED"}, embedding)
}

func Status(cfg config.Config, limiter *middleware.Limiter) http.HandlerFunc {
	return auth.Guard(cfg, func(w http.ResponseWriter, r *http.Request, p auth.Principal) {
		if !middleware.Allow(w, limiter.ReserveUser(r.Pattern, p.UserID, 0), "RATE_LIMITED") {
			return
		}
		key := strings.ToLower(r.PathValue("id"))
		if !uuid.MatchString(key) {
			apperror.Write(w, 422)
			return
		}
		args := map[string]string{"p_user_id": p.UserID, "p_session_id": p.SessionID, "p_request_id": key}
		var res *uploadStatus
		if supabase.Admin(r.Context(), cfg, "POST", "/rest/v1/rpc/get_upload_status", args, &res) != nil {
			apperror.Write(w, 503)
			return
		}
		if res == nil {
			apperror.Write(w, 404)
			return
		}
		video := res.Resource.Kind == "VIDEO" && res.VideoID != nil && *res.VideoID == res.Resource.ID &&
			res.Status != nil && res.Embedding != nil && validVideoState(*res.Status, *res.Embedding) && res.Avatar == nil
		avatar := res.Resource.Kind == "AVATAR" && res.Resource.ID == p.UserID &&
			res.VideoID == nil && res.Status == nil && res.Embedding == nil &&
			(res.Avatar == nil || res.State == "SUCCEEDED" && cfg.CloudName != "" &&
				strings.HasPrefix(*res.Avatar, "https://res.cloudinary.com/"+cfg.CloudName+"/image/upload/"))
		valid := slices.Contains([]string{"RESERVED", "UPLOADING", "PROCESSING", "SUCCEEDED", "FAILED", "CANCELLED"}, res.State)
		if res.Key != key || !valid || !uuid.MatchString(res.Resource.ID) || !video && !avatar {
			apperror.Write(w, 503)
			return
		}
		_ = json.NewEncoder(w).Encode(res)
	})
}
