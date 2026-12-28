package middleware

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"golang.org/x/text/unicode/norm"

	"zexen/internal/lib/apperror"
)

var hashtag = regexp.MustCompile(`^[\p{L}\p{N}_]{1,30}$`)

func Hashtag(value string) bool {
	return hashtag.MatchString(value)
}

type Items[T any] []T

func (items Items[T]) MarshalJSON() ([]byte, error) {
	if items == nil {
		return []byte("[]"), nil
	}
	return json.Marshal([]T(items))
}

type Page[T any] struct {
	Items      Items[T] `json:"items"`
	NextCursor *string  `json:"next_cursor"`
	HasMore    bool     `json:"has_more"`
}

type Filter struct {
	Route  string `json:"route"`
	Limit  int    `json:"limit"`
	Status string `json:"status,omitempty"`
	Query  string `json:"q,omitempty"`
	Type   string `json:"type,omitempty"`
	Mode   string `json:"mode,omitempty"`
	Replay bool   `json:"replay,omitempty"`
}

type PageRequest struct {
	Filter
	CreationID string
	Cursor     string
}

func ReadPage(w http.ResponseWriter, r *http.Request) (PageRequest, bool) {
	p := PageRequest{Filter: Filter{Route: r.URL.Path, Limit: 10}}
	keys := []string{"limit", "cursor"}
	switch r.Pattern {
	case "GET /api/v1/feed", "GET /api/v1/feed/popular":
		keys = append(keys, "creation_id", "replay")
		p.Mode = "hybrid"
		if strings.HasSuffix(p.Route, "/popular") {
			p.Mode = "popular"
		}
	case "GET /api/v1/users/{id}/videos":
		keys = append(keys, "status")
	case "GET /api/v1/search":
		keys = append(keys, "q", "type")
	case "GET /api/v1/admin/maintenance":
		keys = keys[:1]
	case "GET /api/v1/videos/{id}/comments":
	default:
		apperror.Write(w, 404)
		return p, false
	}
	q, ok := Query(w, r, keys...)
	if !ok {
		return p, false
	}
	if q.Has("limit") {
		n, err := strconv.Atoi(q.Get("limit"))
		if err != nil || n < 1 || n > 20 || strconv.Itoa(n) != q.Get("limit") {
			apperror.Write(w, 422)
			return p, false
		}
		p.Limit = n
	}
	p.Cursor = q.Get("cursor")
	if p.Mode != "" {
		if q.Has("creation_id") == q.Has("cursor") || q.Has("cursor") && q.Has("replay") {
			apperror.Business(w, "INVALID_FEED_REQUEST")
			return p, false
		}
		p.CreationID = q.Get("creation_id")
		p.Replay = q.Get("replay") == "true"
		if q.Has("creation_id") && validate.Var(p.CreationID, "uuid") != nil ||
			q.Has("replay") && !p.Replay && q.Get("replay") != "false" {
			apperror.Write(w, 422)
			return p, false
		}
	}
	if q.Has("cursor") && p.Cursor == "" {
		apperror.Business(w, "INVALID_CURSOR")
		return p, false
	}
	if q.Has("status") {
		p.Status = q.Get("status")
		if validate.Var(p.Status, "oneof=UPLOADING PROCESSING PUBLISHED HIDDEN FAILED") != nil {
			apperror.Write(w, 422)
			return p, false
		}
	}
	if r.Pattern == "GET /api/v1/search" {
		p.Query = norm.NFC.String(strings.TrimSpace(q.Get("q")))
		p.Type = q.Get("type")
		if validate.Var(p.Query, "min=1,max=100") != nil || strings.ContainsRune(p.Query, 0) ||
			(p.Type != "video" && p.Type != "user") ||
			(p.Type == "video" && strings.HasPrefix(p.Query, "#") && !Hashtag(p.Query[1:])) {
			apperror.Write(w, 422)
			return p, false
		}
	}
	return p, true
}

type Last struct {
	CreatedAt time.Time `json:"created_at"`
	ID        string    `json:"id"`
}

type SearchPosition struct {
	Snapshot time.Time `json:"snapshot_time"`
	Rank     int64     `json:"rank"`
}

type FeedPosition struct {
	SessionID string    `json:"session_id"`
	Offset    int       `json:"offset"`
	ExpiresAt time.Time `json:"expires_at"`
}

type Position struct {
	Last   *Last           `json:"last,omitempty"`
	Search *SearchPosition `json:"search,omitempty"`
	Feed   *FeedPosition   `json:"feed,omitempty"`
}

type cursor struct {
	Filter
	Position
	Version string `json:"sort_version"`
	Owner   string `json:"owner_tag"`
}

func (f Filter) version() string {
	switch {
	case f.Mode != "":
		return "feed-v1"
	case f.Type != "":
		return "search-v1"
	default:
		return "time-v1"
	}
}

func (p Position) valid(f Filter) bool {
	if f.Mode != "" {
		return p.Last == nil && p.Search == nil && p.Feed != nil &&
			validate.Var(p.Feed.SessionID, "uuid") == nil && !p.Feed.ExpiresAt.IsZero() &&
			p.Feed.Offset >= 0 && p.Feed.Offset <= 200
	}
	if p.Feed != nil || p.Last == nil || p.Last.CreatedAt.IsZero() || validate.Var(p.Last.ID, "uuid") != nil {
		return false
	}
	if f.Type == "" {
		return p.Search == nil
	}
	return p.Search != nil && !p.Last.CreatedAt.After(p.Search.Snapshot) && p.Search.Rank >= 0
}

type CursorKeys struct {
	Owner, Signing []byte
}

func mac(key, data []byte) []byte {
	h := hmac.New(sha256.New, key)
	h.Write(data)
	return h.Sum(nil)
}

var encoding = base64.RawURLEncoding.Strict()

func (k CursorKeys) valid() bool {
	return len(k.Owner) >= 32 && len(k.Signing) >= 32 && !bytes.Equal(k.Owner, k.Signing)
}

func (k CursorKeys) Sign(actor string, f Filter, pos Position) (string, bool) {
	if !k.valid() || actor == "" || !pos.valid(f) || f.Limit < 1 || f.Limit > 20 {
		return "", false
	}
	data, err := json.Marshal(cursor{f, pos, f.version(), encoding.EncodeToString(mac(k.Owner, []byte(actor)))})
	if err != nil {
		return "", false
	}
	token := encoding.EncodeToString(append(data, mac(k.Signing, data)...))
	return token, len(token) <= 2048
}

func (k CursorKeys) Verify(w http.ResponseWriter, actor string, p PageRequest, now time.Time) (Position, bool) {
	if !k.valid() || actor == "" {
		apperror.Write(w, 503)
		return Position{}, false
	}
	invalid := func() (Position, bool) {
		apperror.Business(w, "INVALID_CURSOR")
		return Position{}, false
	}
	if len(p.Cursor) > 2048 {
		apperror.Write(w, 422)
		return Position{}, false
	}
	raw, err := encoding.DecodeString(p.Cursor)
	n := len(raw) - sha256.Size
	if err != nil || n <= 0 || encoding.EncodeToString(raw) != p.Cursor ||
		!hmac.Equal(raw[n:], mac(k.Signing, raw[:n])) {
		return invalid()
	}
	var c cursor
	if json.Unmarshal(raw[:n], &c) != nil || c.Version != p.version() || !c.Position.valid(p.Filter) {
		return invalid()
	}
	if !hmac.Equal([]byte(c.Owner), []byte(encoding.EncodeToString(mac(k.Owner, []byte(actor))))) {
		if p.Mode != "" {
			apperror.Write(w, 404)
			return Position{}, false
		}
		return invalid()
	}
	if p.Mode != "" {
		p.Replay = c.Replay
	}
	if c.Filter != p.Filter {
		return invalid()
	}
	if c.Feed != nil && !now.Before(c.Feed.ExpiresAt) {
		apperror.Business(w, "FEED_SESSION_EXPIRED")
		return Position{}, false
	}
	return c.Position, true
}
