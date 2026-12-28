package supabase

import (
	"context"
	"io"
	"net/http"
	"strings"
	"time"

	"zexen/internal/config"
	"zexen/internal/middleware"
)

type Policy struct {
	Version  string `json:"version" validate:"eq=unreviewed|uuid4"`
	Upload   *bool  `json:"upload_allowed" validate:"required"`
	Playback *bool  `json:"playback_allowed" validate:"required"`
	Lease    int    `json:"lease_ttl_seconds" validate:"eq=60"`
}

var client = &http.Client{
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

func ReadPolicy(ctx context.Context, cfg config.Config) (Policy, bool) {
	if cfg.URL == "" || cfg.Key == "" {
		return Policy{}, false
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "POST", cfg.URL+"/rest/v1/rpc/get_runtime_policy", strings.NewReader("{}"))
	if err != nil {
		return Policy{}, false
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("apikey", cfg.Key)
	resp, err := client.Do(req)
	if err != nil {
		return Policy{}, false
	}
	if resp.StatusCode != http.StatusOK {
		_ = resp.Body.Close()
		return Policy{}, false
	}
	const limit = 2 << 20
	body, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	var policy Policy
	if closeErr := resp.Body.Close(); err != nil || closeErr != nil || len(body) > limit || middleware.Decode(body, &policy) != 0 ||
		(policy.Version == "unreviewed" && (*policy.Upload || *policy.Playback)) || ctx.Err() != nil {
		return Policy{}, false
	}
	return policy, true
}
