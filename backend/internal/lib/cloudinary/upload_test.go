package cloudinary

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"

	"zexen/internal/config"
)

func TestTLSConnectDeadline(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = listener.Close() }()
	// Nhận ClientHello nhưng không trả ServerHello.
	done := make(chan error, 1)
	go func() {
		conn, err := listener.Accept()
		if err == nil {
			_, err = io.Copy(io.Discard, conn)
			_ = conn.Close()
		}
		done <- err
	}()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	start := time.Now()
	conn, err := connect(ctx, "tcp", listener.Addr().String())
	elapsed := time.Since(start)
	if conn != nil {
		_ = conn.Close()
	}
	if !errors.Is(err, context.DeadlineExceeded) || elapsed < 19*time.Second || elapsed > 25*time.Second {
		t.Fatalf("TLS timeout %v after %s", err, elapsed)
	}
	select {
	case <-done:
	case <-ctx.Done():
		t.Fatal("connection remained open")
	}
}

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestUpload(t *testing.T) {
	old := client.Transport
	defer func() { client.Transport = old }()
	cfg := config.Config{CloudName: "fixture", CloudKey: "test", CloudSecret: "fake"}
	const valid = `{"public_id":"expected","asset_id":"asset","version":1,"resource_type":"image","bytes":4,"width":10,"height":8,"url":"ignored"}`
	for _, tc := range []struct {
		status int
		body   string
		ok     bool
	}{
		{200, valid, true},
		{200, strings.Replace(valid, "{", `{"audio":{},`, 1), true},
		{200, valid + strings.Repeat(" ", (2<<20)-len(valid)), true},
		{200, valid + strings.Repeat(" ", (2<<20)-len(valid)+1), false},
		{500, valid, false},
		{200, strings.Replace(valid, "expected", "wrong", 1), false},
		{200, strings.Replace(valid, "{", `{"existing":true,`, 1), false},
		{200, strings.Replace(valid, "{", `{"error":{},`, 1), false},
	} {
		client.Transport = transport(func(r *http.Request) (*http.Response, error) {
			if r.URL.String() != "https://api.cloudinary.com/v1_1/fixture/image/upload" ||
				r.Method != "POST" || r.ContentLength > 65540 || r.Header.Get("Authorization") == "" {
				t.Error("provider request")
			}
			reader, err := r.MultipartReader()
			if err != nil {
				t.Fatal(err)
			}
			for _, want := range []string{"public_id=expected", "overwrite=false", "file=data"} {
				part, err := reader.NextRawPart()
				if err != nil {
					t.Fatal(err)
				}
				value, err := io.ReadAll(part)
				if err != nil || part.FormName()+"="+string(value) != want {
					t.Fatal("provider part")
				}
			}
			if _, err := reader.NextRawPart(); err != io.EOF {
				t.Fatal("provider EOF")
			}
			_ = r.Body.Close()
			return &http.Response{StatusCode: tc.status, Body: io.NopCloser(strings.NewReader(tc.body))}, nil
		})
		asset, spent, err := Upload(context.Background(), cfg, "image", "expected", 4, strings.NewReader("data"), func() {})
		if spent <= 4 || spent > 65540 || (err == nil) != tc.ok || (asset.ID != "") != tc.ok || asset.Audio != nil {
			t.Fatalf("status %d length %d ok %v", tc.status, len(tc.body), tc.ok)
		}
	}
}
