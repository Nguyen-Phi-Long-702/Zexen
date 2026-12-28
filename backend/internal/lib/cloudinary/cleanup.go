package cloudinary

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"zexen/internal/config"
)

var cleanupID = regexp.MustCompile(`^zexen/[0-9a-f-]{36}/[0-9a-f-]{36}/(video|thumbnail|avatar)$`)

// Chỉ dùng public ID đã đặt trước, không nhận URL từ hàng đợi.
func Cleanup(ctx context.Context, cfg config.Config, resource, id string, version int64, check func(int64) bool) (string, int) {
	if !cloud.MatchString(cfg.CloudName) || cfg.CloudKey == "" || cfg.CloudSecret == "" ||
		!cleanupID.MatchString(id) || (resource != "image" && resource != "video") ||
		(resource == "video") != strings.HasSuffix(id, "/video") {
		return "UNSAFE", 0
	}
	base := "https://api.cloudinary.com/v1_1/" + cfg.CloudName + "/"
	lookup, err := http.NewRequestWithContext(ctx, "GET", base+"resources/"+resource+"/upload/"+url.PathEscape(id), nil)
	if err != nil {
		return "UNKNOWN", 0
	}
	var asset struct {
		Asset
		Error struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	status, wait := cleanupRequest(cfg, lookup, &asset)
	if status == 404 && asset.Error.Message != "" {
		return "ABSENT", wait
	}
	if status != 200 || asset.ID != id || asset.Resource != resource || asset.AssetID == "" || asset.Version <= 0 ||
		version != 0 && version != asset.Version {
		return "UNKNOWN", wait
	}
	if !check(asset.Version) {
		return "UNSAFE", 0
	}
	form := url.Values{"public_id": {id}, "invalidate": {"true"}}
	req, err := http.NewRequestWithContext(ctx, "POST", base+resource+"/destroy", strings.NewReader(form.Encode()))
	if err != nil {
		return "UNKNOWN", 0
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	var result struct {
		Result string `json:"result"`
	}
	status, wait = cleanupRequest(cfg, req, &result)
	if status == 200 && result.Result == "ok" {
		return "DESTROYED", 0
	}
	return "UNKNOWN", wait
}

func Available(ctx context.Context, cfg config.Config, assets []Asset) bool {
	if len(assets) != 2 || !cloud.MatchString(cfg.CloudName) || cfg.CloudKey == "" || cfg.CloudSecret == "" ||
		!namespace.MatchString(assets[0].ID) || assets[1].ID != strings.TrimSuffix(assets[0].ID, "video")+"thumbnail" {
		return false
	}
	for i, want := range assets {
		resource := []string{"video", "image"}[i]
		if want.Resource != resource || want.Version <= 0 || want.AssetID == "" {
			return false
		}
		path := "https://api.cloudinary.com/v1_1/" + cfg.CloudName + "/resources/" + resource + "/upload/" + url.PathEscape(want.ID)
		req, err := http.NewRequestWithContext(ctx, "GET", path, nil)
		if err != nil {
			return false
		}
		var got Asset
		status, _ := cleanupRequest(cfg, req, &got)
		if status != 200 || got.ID != want.ID || got.AssetID != want.AssetID || got.Resource != resource ||
			got.Version != want.Version || got.Bytes != want.Bytes {
			return false
		}
	}
	return true
}

func cleanupRequest(cfg config.Config, r *http.Request, out any) (int, int) {
	r.SetBasicAuth(cfg.CloudKey, cfg.CloudSecret)
	resp, err := client.Do(r)
	if err != nil {
		return 0, 0
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, (2<<20)+1))
	retry := resp.Header.Get("Retry-After")
	wait, _ := strconv.ParseInt(retry, 10, 32)
	if until, e := http.ParseTime(retry); e == nil {
		wait = int64(time.Until(until).Seconds()) + 1
	}
	if resp.Body.Close() != nil || err != nil || len(raw) > 2<<20 || json.Unmarshal(raw, out) != nil {
		return 0, int(wait)
	}
	return resp.StatusCode, int(wait)
}
