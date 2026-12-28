package search

import (
	"zexen/internal/middleware"
	"zexen/internal/modules/users"
	"zexen/internal/modules/videos"
)

type Results[T videos.Video | users.Summary] struct {
	Type string `json:"type"`
	middleware.Page[T]
}
