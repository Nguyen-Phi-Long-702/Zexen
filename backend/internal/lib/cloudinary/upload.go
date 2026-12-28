package cloudinary

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"io"
	"mime/multipart"
	"net"
	"net/http"
	"sync/atomic"
	"time"

	"zexen/internal/config"
)

type Asset struct {
	ID       string  `json:"public_id"`
	Resource string  `json:"resource_type"`
	Version  int64   `json:"version"`
	AssetID  string  `json:"asset_id"`
	Bytes    int64   `json:"bytes"`
	Format   string  `json:"format"`
	Width    int     `json:"width"`
	Height   int     `json:"height"`
	Duration float64 `json:"duration,omitempty"`
	Video    *Codec  `json:"video,omitempty"`
	Audio    *Codec  `json:"audio,omitempty"`
	Existing bool    `json:"existing,omitempty"`
}

type Codec struct {
	Codec string `json:"codec"`
}

var ErrStorage = errors.New("storage unavailable")

func connect(ctx context.Context, network, address string) (net.Conn, error) {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	return (&tls.Dialer{}).DialContext(ctx, network, address)
}

var client = &http.Client{
	Transport:     &http.Transport{DialTLSContext: connect, DisableKeepAlives: true},
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

type progressReader struct {
	src      io.Reader
	progress func()
	spent    atomic.Int64
}

func (r *progressReader) Read(buf []byte) (int, error) {
	n, err := r.src.Read(buf)
	if n > 0 {
		r.spent.Add(int64(n))
		r.progress()
	}
	return n, err
}

// Chỉ dựng phần bao multipart. Dữ liệu tệp đi thẳng từ pipe vào HTTP transport.
func Upload(ctx context.Context, cfg config.Config, resource, id string, size int64, src io.Reader, progress func()) (Asset, int64, error) {
	var envelope bytes.Buffer
	form := multipart.NewWriter(&envelope)
	if form.WriteField("public_id", id) != nil || form.WriteField("overwrite", "false") != nil {
		return Asset{}, 0, ErrStorage
	}
	filename := "video.mp4"
	if resource == "image" {
		filename = "thumbnail.jpg"
	}
	if _, err := form.CreateFormFile("file", filename); err != nil {
		return Asset{}, 0, ErrStorage
	}
	split := envelope.Len()
	if form.Close() != nil || envelope.Len() > 65536 {
		return Asset{}, 0, ErrStorage
	}
	data := envelope.Bytes()
	body := &progressReader{src: io.MultiReader(bytes.NewReader(data[:split]), src, bytes.NewReader(data[split:])), progress: progress}
	url := "https://api.cloudinary.com/v1_1/" + cfg.CloudName + "/" + resource + "/upload"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, body)
	if err != nil {
		return Asset{}, 0, ErrStorage
	}
	req.ContentLength = int64(len(data)) + size
	req.Header.Set("Content-Type", form.FormDataContentType())
	req.SetBasicAuth(cfg.CloudKey, cfg.CloudSecret)
	resp, err := client.Do(req)
	if err != nil {
		return Asset{}, body.spent.Load(), err
	}
	const limit = 2 << 20
	raw, err := io.ReadAll(io.LimitReader(&progressReader{src: resp.Body, progress: progress}, limit+1))
	closeErr := resp.Body.Close()
	spent := body.spent.Load()
	var result struct {
		Asset
		Error json.RawMessage `json:"error"`
	}
	if err != nil || closeErr != nil || resp.StatusCode != 200 || len(raw) > limit || spent != req.ContentLength ||
		json.Unmarshal(raw, &result) != nil || len(result.Error) != 0 || result.Existing ||
		result.ID != id || result.Resource != resource || result.Version <= 0 || result.AssetID == "" ||
		result.Bytes != size || result.Width <= 0 || result.Height <= 0 || ctx.Err() != nil {
		return Asset{}, spent, ErrStorage
	}
	// Cloudinary có thể trả đối tượng audio rỗng cho clip không tiếng.
	// Bước kiểm MP4 vẫn phải xác nhận không có track âm thanh.
	if result.Audio != nil && result.Audio.Codec == "" {
		result.Audio = nil
	}
	return result.Asset, spent, nil
}
