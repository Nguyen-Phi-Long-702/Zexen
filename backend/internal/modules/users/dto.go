package users

import "zexen/internal/middleware"

type Summary struct {
	ID          string  `json:"id"`
	Username    string  `json:"username"`
	DisplayName string  `json:"display_name"`
	AvatarURL   *string `json:"avatar_url"`
}

type Profile struct {
	User           Summary `json:"user"`
	Bio            *string `json:"bio"`
	FollowerCount  int     `json:"follower_count"`
	FollowingCount int     `json:"following_count"`
	VideoCount     int     `json:"video_count"`
	IsFollowing    bool    `json:"is_following"`
}

type Patch struct {
	DisplayName *middleware.Text        `json:"display_name" validate:"required_without=Bio,omitempty,min=1,max=50"`
	Bio         middleware.NullableText `json:"bio"`
}

type Avatar struct {
	RequestID string `json:"upload_request_id"`
	URL       string `json:"avatar_url"`
	Version   int64  `json:"avatar_version"`
}

type PendingAvatar struct {
	RequestID string `json:"upload_request_id"`
	State     string `json:"state"`
}
