package cloudinary

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"time"
)

const window = 1 << 20

var (
	ErrMetadata = errors.New("invalid media metadata")
	ErrStream   = errors.New("media not streamable")
	namespace   = regexp.MustCompile(`^zexen/[0-9a-f-]{36}/[0-9a-f-]{36}/video$`)
	cloud       = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,128}$`)
)

type Delivery struct {
	Video     string `json:"video_url"`
	Thumbnail string `json:"thumbnail_url"`
}

func Inspect(ctx context.Context, name string, v, t Asset) (Delivery, error) {
	if !cloud.MatchString(name) || !namespace.MatchString(v.ID) || t.ID != v.ID[:len(v.ID)-5]+"thumbnail" ||
		v.Resource != "video" || t.Resource != "image" || v.Version <= 0 || t.Version <= 0 ||
		v.AssetID == "" || t.AssetID == "" || v.AssetID == t.AssetID || v.Existing || t.Existing ||
		v.Format != "mp4" || (t.Format != "jpg" && t.Format != "jpeg") ||
		v.Video == nil || v.Video.Codec != "h264" || v.Audio != nil && v.Audio.Codec != "" && v.Audio.Codec != "aac" ||
		v.Duration <= 0 || v.Duration > 60 || v.Bytes <= 0 || v.Bytes > 50<<20 || t.Bytes <= 0 || t.Bytes > 512<<10 ||
		min(v.Width, v.Height, t.Width, t.Height) <= 0 || max(v.Width, v.Height) > 1280 || min(v.Width, v.Height) > 720 ||
		t.Width > v.Width || t.Height > v.Height || v.Width*t.Height != v.Height*t.Width {
		return Delivery{}, ErrMetadata
	}

	base := "https://res.cloudinary.com/" + name
	d := Delivery{
		Video:     fmt.Sprintf("%s/video/upload/fl_original/v%d/%s.mp4", base, v.Version, v.ID),
		Thumbnail: fmt.Sprintf("%s/image/upload/fl_original/v%d/%s.jpg", base, t.Version, t.ID),
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "GET", d.Video, nil)
	if err != nil {
		return Delivery{}, ErrStream
	}
	req.Header.Set("Range", "bytes=0-1048575")
	req.Header.Set("Accept-Encoding", "identity")
	resp, err := client.Do(req)
	if err != nil {
		return Delivery{}, ErrStorage
	}
	defer func() { _ = resp.Body.Close() }()
	n := min(v.Bytes, int64(window))
	switch resp.StatusCode {
	case http.StatusPartialContent:
		if len(resp.Header.Values("Content-Range")) != 1 ||
			resp.Header.Get("Content-Range") != fmt.Sprintf("bytes 0-%d/%d", n-1, v.Bytes) ||
			resp.ContentLength >= 0 && resp.ContentLength != n {
			return Delivery{}, ErrStream
		}
	case http.StatusOK:
		if len(resp.Header.Values("Content-Range")) > 0 || resp.ContentLength >= 0 && resp.ContentLength != v.Bytes {
			return Delivery{}, ErrStream
		}
	default:
		if resp.StatusCode >= 500 {
			return Delivery{}, ErrStorage
		}
		return Delivery{}, ErrStream
	}
	data := make([]byte, n)
	if _, err := io.ReadFull(resp.Body, data); err != nil || ctx.Err() != nil {
		return Delivery{}, ErrStream
	}
	if err := inspectMP4(data, v); err != nil {
		return Delivery{}, err
	}
	return d, nil
}
