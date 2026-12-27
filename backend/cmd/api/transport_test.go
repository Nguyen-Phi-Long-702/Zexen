package main

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"mime/multipart"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"zexen/internal/config"
	"zexen/internal/middleware"
)

func TestTransport(t *testing.T) {
	var mutations atomic.Int32
	settings := server(config.Config{})
	ts := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/json":
			var dto struct {
				Name string `json:"name" validate:"required"`
			}
			if !middleware.ReadJSON(w, r, &dto) {
				return
			}
			mutations.Add(1)
		case "/multipart":
			reader, err := r.MultipartReader()
			if err != nil {
				t.Error(err)
				return
			}
			part, err := reader.NextRawPart()
			if err != nil {
				t.Error(err)
				return
			}
			body, err := io.ReadAll(part)
			if err != nil || string(body) != "sample" {
				t.Error("multipart interrupted")
			}
		}
		w.WriteHeader(204)
	}))
	ts.Config.ReadHeaderTimeout = settings.ReadHeaderTimeout
	ts.Config.MaxHeaderBytes = settings.MaxHeaderBytes
	ts.Start()
	defer ts.Close()
	dial := func(payload string) net.Conn {
		t.Helper()
		c, err := net.DialTimeout("tcp", ts.Listener.Addr().String(), time.Second)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = c.Close() })
		if err := c.SetDeadline(time.Now().Add(17 * time.Second)); err != nil {
			t.Fatal(err)
		}
		if _, err := io.WriteString(c, payload); err != nil {
			t.Fatal(err)
		}
		return c
	}
	expect := func(c net.Conn, status int) {
		t.Helper()
		resp, err := http.ReadResponse(bufio.NewReader(c), nil)
		if err != nil {
			t.Fatal(err)
		}
		body, err := io.ReadAll(resp.Body)
		if closeErr := resp.Body.Close(); err != nil || closeErr != nil || resp.StatusCode != status {
			t.Fatalf("want %d, got %d, err %v", status, resp.StatusCode, err)
		}
		t.Logf("transport %d body %.120q", resp.StatusCode, body)
	}
	expect(dial("GET / HTTP/1.1\r\nHost: a\r\nX: "+strings.Repeat("x", 22000)+"\r\n\r\n"), 431)
	const header = "POST /json HTTP/1.1\r\nHost: a\r\nContent-Length: 12\r\n\r\n"
	expect(dial(header+`{"name":"a"}`), 204)
	slowHeader := dial("GET / HTTP/1.1\r\nHost: ")
	slowJSON := dial(header + "{")
	var buf bytes.Buffer
	m := multipart.NewWriter(&buf)
	if err := m.WriteField("payload", "sample"); err != nil {
		t.Fatal(err)
	}
	if err := m.Close(); err != nil {
		t.Fatal(err)
	}
	upload := dial(fmt.Sprintf("POST /multipart HTTP/1.1\r\nHost: a\r\nContent-Type: %s\r\nContent-Length: %d\r\n\r\n%s",
		m.FormDataContentType(), buf.Len(), buf.String()[:10]))
	time.Sleep(11 * time.Second)
	if _, err := io.WriteString(upload, buf.String()[10:]); err != nil {
		t.Fatal(err)
	}
	expect(upload, 204)
	expect(slowJSON, 408)
	if _, err := slowHeader.Read(make([]byte, 1)); err != io.EOF || mutations.Load() != 1 {
		t.Fatalf("incomplete header: %v, mutations: %d", err, mutations.Load())
	}
}
