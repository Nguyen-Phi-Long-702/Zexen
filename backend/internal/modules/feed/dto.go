package feed

import (
	"zexen/internal/middleware"
	"zexen/internal/modules/videos"
)

type Feed struct {
	Videos      middleware.Items[videos.Video] `json:"videos"`
	NextCursor  *string                        `json:"next_cursor"`
	HasMore     bool                           `json:"has_more"`
	Mode        string                         `json:"feed_mode"`
	ColdStart   bool                           `json:"cold_start"`
	EmptyReason *string                        `json:"empty_reason"`
}

type Events struct {
	Events []Event `json:"events" validate:"min=1,max=20,dive"`
}

type Event struct {
	ID         string `json:"event_id" validate:"uuid"`
	VideoID    string `json:"video_id" validate:"uuid"`
	Type       string `json:"event_type" validate:"oneof=watch skip"`
	DurationMS *int64 `json:"watch_duration_ms" validate:"required"`
}

type Rejection struct {
	ID   string `json:"event_id"`
	Code string `json:"code"`
}

type Receipt struct {
	Accepted     int                         `json:"accepted"`
	Duplicates   int                         `json:"duplicates"`
	Rejected     middleware.Items[Rejection] `json:"rejected"`
	CountedViews int                         `json:"counted_views"`
}
