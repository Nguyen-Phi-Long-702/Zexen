package videos

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"zexen/internal/config"
	"zexen/internal/lib/cloudinary"
	"zexen/internal/modules/auth"
)

const (
	key   = "24a7162f-1720-4726-a5f4-d58519d1e434"
	video = "0000ftyp123"
	thumb = "\xff\xd8\xffjpeg"
)

func hash(s string) string {
	d := sha256.Sum256([]byte(s))
	return hex.EncodeToString(d[:])
}

func fixture(t *testing.T, order string) *http.Request {
	t.Helper()
	var buf bytes.Buffer
	m := multipart.NewWriter(&buf)
	for _, name := range strings.Fields(order) {
		var err error
		switch name {
		case "video", "thumbnail", "encoded", "headers":
			data, mimeType := video, "video/mp4"
			h := textproto.MIMEHeader{}
			switch name {
			case "thumbnail":
				data, mimeType = thumb, "image/jpeg"
			case "encoded":
				name = "video"
				h.Set("Content-Transfer-Encoding", "binary")
			case "headers":
				name = "video"
				h.Set("X", strings.Repeat("a", 8192))
			}
			h.Set("Content-Disposition", fmt.Sprintf(`form-data; name="%s"; filename="test"`, name))
			h.Set("Content-Type", mimeType)
			var p io.Writer
			p, err = m.CreatePart(h)
			if err == nil {
				_, err = io.WriteString(p, data)
			}
		case "hashtags":
			err = m.WriteField(name, `["A","a","A"]`)
		case "invalidTag":
			err = m.WriteField("hashtags", `["a-b"]`)
		case "json":
			err = m.WriteField("hashtags", "[")
		case "long":
			err = m.WriteField("caption", strings.Repeat("a", 4097))
		default:
			err = m.WriteField(name, "e\u0301")
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	if err := m.Close(); err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest("POST", "/api/v1/videos/upload", &buf)
	r.Header.Set("Content-Type", m.FormDataContentType())
	r.Header.Set("Idempotency-Key", key)
	for name, data := range map[string]string{"Video": video, "Thumbnail": thumb} {
		r.Header.Set("X-"+name+"-SHA256", hash(data))
		r.Header.Set("X-"+name+"-Bytes", strconv.Itoa(len(data)))
	}
	return r
}

type recorder struct{ *httptest.ResponseRecorder }

func (recorder) SetReadDeadline(time.Time) error { return nil }

func TestUploadFlow(t *testing.T) {
	const ok = "caption hashtags video thumbnail"
	for _, tc := range []struct {
		name, order, code string
		calls, cleanups   int32
	}{
		{"normal", ok, "DONE", 2, 0},
		{"reverse", "hashtags caption thumbnail video", "DONE", 2, 0},
		{"unknown", "caption hashtags other video thumbnail", "INVALID_MULTIPART", 0, 1},
		{"lateMoov", ok, "MEDIA_NOT_STREAMABLE", 2, 1},
		{"metadata", ok, "INVALID_MEDIA_METADATA", 2, 1},
		{"missing", "caption hashtags video", "INVALID_MULTIPART", 1, 1},
		{"fifth", ok + " other", "INVALID_MULTIPART", 2, 1},
		{"early", "caption video hashtags thumbnail", "INVALID_MULTIPART", 0, 0},
		{"duplicate", "caption hashtags video video", "INVALID_MULTIPART", 1, 1},
		{"encoded", "caption hashtags encoded thumbnail", "INVALID_MULTIPART", 0, 1},
		{"oversize", "caption hashtags headers thumbnail", "INVALID_MULTIPART", 0, 1},
		{"long", "long hashtags", "VALIDATION_ERROR", 0, 0},
		{"invalidTag", "caption invalidTag", "VALIDATION_ERROR", 0, 0},
		{"json", "caption json", "VALIDATION_ERROR", 0, 0},
		{"hash", ok, "INVALID_FILE", 1, 1},
		{"truncated", ok, "INVALID_MULTIPART", 2, 1},
		{"storage", ok, "STORAGE_UNAVAILABLE", 1, 1},
		{"cancel", ok, "UPLOAD_TIMEOUT", 1, 1},
		{"replay", ok, "PENDING", 0, 0},
		{"replayDone", ok, "DONE", 0, 0},
		{"replayTruncated", ok, "INVALID_MULTIPART", 0, 0},
		{"replayStale", ok, "STALE_UPLOAD", 0, 0},
		{"replayHash", ok, "INVALID_FILE", 0, 0},
		{"replayExtra", ok + " other", "INVALID_MULTIPART", 0, 0},
		{"closed", ok, "DEMO_BUDGET_PAUSED", 0, 0},
		{"notice", ok, "NOTICE_ACCEPTANCE_REQUIRED", 0, 0},
		{"repeated", ok, "VALIDATION_ERROR", 0, 0},
		{"mixed", ok, "INVALID_MULTIPART", 0, 0},
		{"bodyLimit", ok, "REQUEST_TOO_LARGE", 0, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var reserved, completed, called, cleaned atomic.Int32
			db := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var args struct {
					Data   metadata `json:"p_data"`
					Result usage    `json:"p_result"`
				}
				if json.NewDecoder(r.Body).Decode(&args) != nil {
					t.Error("RPC body")
				}
				switch strings.TrimPrefix(r.URL.Path, "/rest/v1/rpc/") {
				case "upload_progress":
					if args.Result.Calls != int(called.Load()) || args.Result.Spent <= 0 {
						t.Error("checkpoint mismatch")
					}
					_, _ = io.WriteString(w, `{"code":"OK"}`)
				case "upload_access":
					if tc.name == "closed" || tc.name == "notice" {
						_, _ = fmt.Fprintf(w, `{"code":"%s"}`, tc.code)
						return
					}
					_, _ = io.WriteString(w, `{"code":"OK"}`)
				case "reserve_upload":
					reserved.Add(1)
					if args.Data.Caption != "é" || fmt.Sprint(args.Data.Hashtags) != "[A a A]" || !digest.MatchString(args.Data.Hash) {
						t.Error("metadata")
					}
					if strings.HasPrefix(tc.name, "replay") {
						_, _ = io.WriteString(w, `{"code":"REPLAY"}`)
					} else {
						_, _ = fmt.Fprintf(w, `{"code":"OK","token":"%s"}`, key)
					}
				case "fail_upload":
					cleaned.Add(1)
					if args.Result.Calls != int(called.Load()) {
						t.Error("cleanup accounting")
					}
					_, _ = io.WriteString(w, `{"code":"OK"}`)
				case "complete_upload":
					completed.Add(1)
					if called.Load() != 0 && (args.Result.Video == nil || args.Result.Thumbnail == nil || args.Result.Delivery == nil || args.Result.Spent != int64(len(video)+len(thumb))) {
						t.Error("commit accounting")
					}
					_, _ = fmt.Fprintf(w, `{"code":"%s","video_id":"%s","status":"%s","embedding_status":"PENDING"}`,
						tc.code, key, map[bool]string{true: "PUBLISHED", false: "PROCESSING"}[tc.code == "DONE"])
				default:
					t.Error("unexpected RPC")
				}
			}))
			defer db.Close()
			cfg := config.Config{URL: db.URL, Key: "test", CloudName: "test", CloudKey: "test", CloudSecret: "test"}
			a := attempt{cfg: cfg, key: key, actor: auth.Principal{UserID: key, SessionID: key}}
			a.inspect = func(_ context.Context, _ string, v, thumb cloudinary.Asset) (cloudinary.Delivery, error) {
				if called.Load() != 2 || v.Resource != "video" || thumb.Resource != "image" {
					t.Fatal("unexpected probe")
				}
				switch tc.name {
				case "lateMoov":
					return cloudinary.Delivery{}, cloudinary.ErrStream
				case "metadata":
					return cloudinary.Delivery{}, cloudinary.ErrMetadata
				}
				return cloudinary.Delivery{Video: "video", Thumbnail: "cover"}, nil
			}
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			a.send = func(ctx context.Context, _ config.Config, resource, id string, size int64, src io.Reader, _ func()) (cloudinary.Asset, int64, error) {
				called.Add(1)
				if reserved.Load() != 1 || !strings.HasPrefix(id, "zexen/"+key+"/"+key+"/") {
					t.Error("missing intent")
				}
				switch tc.name {
				case "storage":
					return cloudinary.Asset{}, 0, cloudinary.ErrStorage
				case "cancel":
					cancel()
					<-ctx.Done()
					return cloudinary.Asset{}, 0, ctx.Err()
				}
				n, err := io.Copy(io.Discard, src)
				if n > size {
					t.Error("reservation exceeded")
				}
				return cloudinary.Asset{ID: id, Resource: resource, Version: 1}, n, err
			}
			r := fixture(t, tc.order).WithContext(ctx)
			switch tc.name {
			case "hash", "replayHash":
				r.Header.Set("X-Video-SHA256", hash("changed"))
			case "repeated":
				r.Header.Add("X-Video-Bytes", "1")
			case "mixed":
				r.Header.Set("Content-Type", strings.Replace(r.Header.Get("Content-Type"), "form-data", "mixed", 1))
			case "bodyLimit":
				r.ContentLength = maxBody + 1
			case "truncated", "replayTruncated":
				r.Body = io.NopCloser(io.LimitReader(r.Body, r.ContentLength-20))
			}
			res, failure := a.run(recorder{httptest.NewRecorder()}, r)
			got := res.Code
			if failure != nil {
				got = failure.code
			}
			if got != tc.code || called.Load() != tc.calls || cleaned.Load() != tc.cleanups ||
				(completed.Load() == 1) != (tc.code == "PENDING" || tc.code == "DONE" || tc.name == "replayStale") {
				t.Fatalf("got %s, calls %d cleanup %d complete %d", got, called.Load(), cleaned.Load(), completed.Load())
			}
		})
	}
}

func TestUploadBoundaries(t *testing.T) {
	for _, size := range []int64{maxVideo, maxThumbnail} {
		prefix := video
		if size == maxThumbnail {
			prefix = thumb
		}
		source := func(extra int64) io.Reader {
			return io.MultiReader(strings.NewReader(prefix), io.LimitReader(zeroStream{}, size-int64(len(prefix))+extra))
		}
		h := sha256.New()
		if _, err := io.Copy(h, source(0)); err != nil {
			t.Fatal(err)
		}
		for _, extra := range []int64{0, 1} {
			out := new(byteCounter)
			f := copyPart(out, source(extra), size, size, hex.EncodeToString(h.Sum(nil)))
			if int64(*out) != size || extra == 0 && f != nil || extra == 1 && (f == nil || f.code != "FILE_TOO_LARGE") {
				t.Fatalf("cap %d extra %d", size, extra)
			}
		}
	}
	for _, value := range []string{"", "0", "01", "-1", "+1", " 1", "1,1", "52428801"} {
		h := http.Header{}
		h.Set("X-Video-SHA256", hash(video))
		h.Set("X-Video-Bytes", value)
		if n, _ := declaration(h, "Video", maxVideo); n != 0 {
			t.Fatal("noncanonical bytes")
		}
	}
	for _, tc := range []struct {
		declared, limit int64
		want            int
	}{
		{1, 2, 422}, {1, 1, 413}, {3, 3, 422},
	} {
		var dst bytes.Buffer
		f := copyPart(&dst, strings.NewReader("ab"), tc.declared, tc.limit, hash("a"))
		if f == nil || f.status != tc.want || int64(dst.Len()) > tc.declared {
			t.Fatalf("declaration %d", tc.declared)
		}
	}
}

type zeroStream struct{}

func (zeroStream) Read(p []byte) (int, error) {
	clear(p)
	return len(p), nil
}

type byteCounter int64

func (n *byteCounter) Write(p []byte) (int, error) {
	*n += byteCounter(len(p))
	return len(p), nil
}

func TestUploadIdle(t *testing.T) {
	var joined, cleaned atomic.Bool
	db := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch strings.TrimPrefix(r.URL.Path, "/rest/v1/rpc/") {
		case "upload_access":
			_, _ = io.WriteString(w, `{"code":"OK"}`)
		case "reserve_upload":
			_, _ = fmt.Fprintf(w, `{"code":"OK","token":"%s"}`, key)
		case "fail_upload":
			cleaned.Store(joined.Load())
			_, _ = io.WriteString(w, `{"code":"OK"}`)
		default:
			t.Error("unexpected commit")
		}
	}))
	defer db.Close()
	a := attempt{key: key, cfg: config.Config{URL: db.URL, Key: "test", CloudName: "test", CloudKey: "test", CloudSecret: "test"}}
	a.send = func(ctx context.Context, _ config.Config, _, _ string, _ int64, src io.Reader, _ func()) (cloudinary.Asset, int64, error) {
		defer joined.Store(true)
		n, err := io.Copy(io.Discard, src)
		return cloudinary.Asset{}, n, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	r := fixture(t, "caption hashtags video thumbnail").WithContext(ctx)
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		t.Fatal(err)
	}
	reader, writer := io.Pipe()
	defer func() { _ = writer.Close() }()
	r.Body = reader
	wrote := make(chan error, 1)
	go func() {
		_, err := writer.Write(raw[:bytes.Index(raw, []byte(video))+len(video)])
		wrote <- err
	}()
	start := time.Now()
	_, failure := a.run(recorder{httptest.NewRecorder()}, r)
	elapsed := time.Since(start)
	_ = reader.Close()
	if err := <-wrote; err != nil || failure != timeoutFailure || !cleaned.Load() ||
		elapsed < 29*time.Second || elapsed > 38*time.Second {
		t.Fatalf("idle %s failure %v cleanup %t", elapsed, failure, cleaned.Load())
	}
}

func TestUploadGuardRetryBound(t *testing.T) {
	for code, want := range map[string]int32{"40P01": 3, "40001": 3, "unknown": 1} {
		var calls atomic.Int32
		db := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			calls.Add(1)
			w.WriteHeader(500)
			_ = json.NewEncoder(w).Encode(map[string]string{"code": code})
		}))
		a := attempt{cfg: config.Config{URL: db.URL, Key: "admin"}}
		_, failure := a.call(context.Background(), "upload_access", map[string]any{})
		db.Close()
		if failure != unavailable || calls.Load() != want {
			t.Fatalf("unexpected retry count %d", calls.Load())
		}
	}
}
