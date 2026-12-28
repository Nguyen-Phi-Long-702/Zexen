package social

import (
	"time"

	"zexen/internal/middleware"
	"zexen/internal/modules/users"
)

type Like struct {
	Liked bool `json:"liked"`
	Count *int `json:"like_count"`
}

type Follow struct {
	Following bool `json:"following"`
	Count     *int `json:"follower_count"`
}

type CreateComment struct {
	Content middleware.Text `json:"content" validate:"min=1,max=500"`
}

type Comment struct {
	ID        string        `json:"id"`
	VideoID   string        `json:"video_id"`
	User      users.Summary `json:"user"`
	Content   string        `json:"content"`
	CreatedAt time.Time     `json:"created_at"`
	CanDelete bool          `json:"can_delete"`
}

type Created struct {
	Comment Comment `json:"comment"`
	Count   int     `json:"comment_count"`
}
