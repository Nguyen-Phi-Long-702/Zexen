package supabase

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"

	"zexen/internal/config"
)

type Failure struct {
	Status  int    `json:"-"`
	Code    string `json:"code"`
	Reason  string `json:"error_code"`
	Message string `json:"message"`
}

func Password(ctx context.Context, cfg config.Config, email, password string, result any) *Failure {
	return request(ctx, cfg.URL, cfg.Publishable, "POST", "/auth/v1/token?grant_type=password",
		map[string]string{"email": email, "password": password}, result)
}

func Google(ctx context.Context, cfg config.Config, token, nonce string, result any) *Failure {
	return request(ctx, cfg.URL, cfg.Publishable, "POST", "/auth/v1/token?grant_type=id_token",
		map[string]string{"provider": "google", "id_token": token, "nonce": nonce}, result)
}

func JWKS(ctx context.Context, cfg config.Config, result *json.RawMessage) *Failure {
	return request(ctx, cfg.URL, cfg.Publishable, "GET", "/auth/v1/.well-known/jwks.json", nil, result)
}

func Admin(ctx context.Context, cfg config.Config, method, path string, body, result any) *Failure {
	if !strings.HasPrefix(path, "/auth/v1/admin/users") && !strings.HasPrefix(path, "/rest/v1/rpc/") {
		return &Failure{}
	}
	return request(ctx, cfg.URL, cfg.Key, method, path, body, result)
}

func request(ctx context.Context, origin, key, method, path string, data, result any) *Failure {
	if origin == "" || key == "" {
		return &Failure{}
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	var body bytes.Buffer
	if data != nil && json.NewEncoder(&body).Encode(data) != nil {
		return &Failure{}
	}
	req, err := http.NewRequestWithContext(ctx, method, origin+path, &body)
	if err != nil {
		return &Failure{}
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("apikey", key)
	resp, err := client.Do(req)
	if err != nil {
		return &Failure{}
	}
	const limit = 2 << 20
	raw, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if closeErr := resp.Body.Close(); err != nil || closeErr != nil || len(raw) > limit {
		return &Failure{}
	}
	if resp.StatusCode != 200 && resp.StatusCode != 201 && resp.StatusCode != 204 {
		var failure Failure
		_ = json.Unmarshal(raw, &failure)
		failure.Status = resp.StatusCode
		return &failure
	}
	if result != nil && json.Unmarshal(raw, result) != nil {
		return &Failure{}
	}
	return nil
}
