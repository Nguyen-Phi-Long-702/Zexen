package videos

import (
	"time"

	"zexen/internal/middleware"
	"zexen/internal/modules/users"
)

type Fields struct {
	ID                   string                   `json:"id"`
	User                 users.Summary            `json:"user"`
	Caption              string                   `json:"caption"`
	Hashtags             middleware.Items[string] `json:"hashtags"`
	ViewCount            int                      `json:"view_count"`
	LikeCount            int                      `json:"like_count"`
	CommentCount         int                      `json:"comment_count"`
	IsLiked              bool                     `json:"is_liked"`
	IsFavorited          bool                     `json:"is_favorited"`
	IsFollowingAuthor    bool                     `json:"is_following_author"`
	RecommendationReason string                   `json:"recommendation_reason,omitempty"`
	CreatedAt            time.Time                `json:"created_at"`
}

type Video struct {
	Fields
	URL          string `json:"video_url"`
	ThumbnailURL string `json:"thumbnail_url"`
	DurationMS   int    `json:"duration_ms"`
}

type Management struct {
	Fields
	URL              *string `json:"video_url"`
	ThumbnailURL     *string `json:"thumbnail_url"`
	DurationMS       *int    `json:"duration_ms"`
	RequestID        string  `json:"upload_request_id"`
	Status           string  `json:"status"`
	OwnerHidden      bool    `json:"owner_hidden"`
	ModerationHidden bool    `json:"moderation_hidden"`
	EmbeddingStatus  string  `json:"embedding_status"`
	ErrorCode        *string `json:"error_code"`
}

type Detail[T Video | Management | UploadResult] struct {
	Video T `json:"video"`
}

type UploadResult struct {
	ID              string `json:"id"`
	RequestID       string `json:"upload_request_id"`
	Status          string `json:"status"`
	EmbeddingStatus string `json:"embedding_status"`
}

type ChangeVisibility struct {
	Hidden *bool `json:"hidden" validate:"required"`
}

type Visibility struct {
	VideoID          string `json:"video_id"`
	Status           string `json:"status"`
	OwnerHidden      bool   `json:"owner_hidden"`
	ModerationHidden bool   `json:"moderation_hidden"`
}

type Deleted struct {
	VideoID        string `json:"video_id"`
	Status         string `json:"status"`
	CleanupPending bool   `json:"cleanup_pending"`
}
