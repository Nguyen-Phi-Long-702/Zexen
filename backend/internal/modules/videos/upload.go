package videos

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"mime/multipart"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"zexen/internal/config"
	"zexen/internal/lib/apperror"
	"zexen/internal/lib/cloudinary"
	"zexen/internal/lib/supabase"
	"zexen/internal/middleware"
	"zexen/internal/modules/auth"
)

var (
	storageFailure = &problem{503, "STORAGE_UNAVAILABLE"}
	timeoutFailure = &problem{504, "UPLOAD_TIMEOUT"}
	unavailable    = &problem{503, "SERVICE_UNAVAILABLE"}
)

type reply struct {
	New       bool   `json:"new_intent"`
	Retry     int    `json:"retry_after"`
	Code      string `json:"code"`
	Notice    string `json:"notice"`
	Token     string `json:"token"`
	VideoID   string `json:"video_id"`
	Status    string `json:"status"`
	Embedding string `json:"embedding_status"`
}

type usage struct {
	Spent     int64                `json:"spent_bytes"`
	Calls     int                  `json:"calls"`
	Video     *cloudinary.Asset    `json:"video,omitempty"`
	Thumbnail *cloudinary.Asset    `json:"thumbnail,omitempty"`
	Cloud     string               `json:"cloud,omitempty"`
	Delivery  *cloudinary.Delivery `json:"delivery,omitempty"`
}

type attempt struct {
	limiter   *middleware.Limiter
	retry     int
	cfg       config.Config
	actor     auth.Principal
	key       string
	token     string
	meter     usage
	notice    string
	progress  func()
	interrupt func()
	send      func(context.Context, config.Config, string, string, int64, io.Reader, func()) (cloudinary.Asset, int64, error)
	inspect   func(context.Context, string, cloudinary.Asset, cloudinary.Asset) (cloudinary.Delivery, error)
}

func (a *attempt) call(ctx context.Context, name string, extra map[string]any) (reply, *problem) {
	extra["p_user_id"], extra["p_request_id"] = a.actor.UserID, a.key
	if name != "fail_upload" && name != "upload_progress" {
		extra["p_session_id"] = a.actor.SessionID
	}
	if name != "reserve_upload" {
		extra["p_token"] = nil
		if a.token != "" {
			extra["p_token"] = a.token
		}
	}
	var res reply
	if supabase.Admin(ctx, a.cfg, "POST", "/rest/v1/rpc/"+name, extra, &res) != nil {
		return reply{}, unavailable
	}
	switch res.Code {
	case "OK", "REPLAY", "PENDING", "DONE":
		return res, nil
	case "ACCESS_NOT_AVAILABLE", "NOTICE_ACCEPTANCE_REQUIRED":
		a.notice = res.Notice
		return res, &problem{403, res.Code}
	case "UPLOAD_BUDGET_PAUSED", "DEMO_BUDGET_PAUSED":
		return res, &problem{503, res.Code}
	case "IDEMPOTENCY_CONFLICT", "STALE_UPLOAD":
		return res, &problem{409, res.Code}
	case "INVALID_MEDIA_METADATA":
		return res, &problem{422, res.Code}
	case "UPLOAD_BUSY", "UPLOAD_RATE_LIMITED":
		a.retry = max(1, res.Retry)
		return res, &problem{429, res.Code}
	default:
		return res, unavailable
	}
}

func (a *attempt) fail(code string) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, _ = a.call(ctx, "fail_upload", map[string]any{"p_result": a.meter, "p_error": code})
}

func (a *attempt) file(ctx context.Context, part *multipart.Part, name string, m metadata) *problem {
	resource, size, limit, sum := "video", m.VideoBytes, int64(maxVideo), m.VideoHash
	if name == "thumbnail" {
		resource, size, limit, sum = "image", m.ThumbnailBytes, maxThumbnail, m.ThumbnailHash
	}
	if a.token == "" {
		return copyPart(io.Discard, part, size, limit, sum)
	}
	if access, failure := a.call(ctx, "upload_access", map[string]any{}); failure != nil {
		return failure
	} else if access.Code != "OK" {
		return unavailable
	}

	id := "zexen/" + a.key + "/" + a.token + "/" + name
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	reader, writer := io.Pipe()
	closePipe := func() {
		_ = reader.CloseWithError(io.ErrClosedPipe)
		_ = writer.CloseWithError(io.ErrClosedPipe)
	}
	stop := context.AfterFunc(ctx, closePipe)
	defer stop()
	done := make(chan struct{})
	var asset cloudinary.Asset
	var spent int64
	var err error
	a.meter.Calls++
	go func() {
		defer close(done)
		asset, spent, err = a.send(ctx, a.cfg, resource, id, size, reader, a.progress)
		_ = reader.Close()
		if err != nil {
			closePipe()
			a.interrupt()
		}
	}()
	failure := copyPart(writer, part, size, limit, sum)
	if failure != nil {
		cancel()
		closePipe()
	} else {
		_ = writer.Close()
	}
	<-done
	a.meter.Spent += spent
	if err != nil {
		var netErr net.Error
		if errors.As(err, &netErr) && netErr.Timeout() {
			return timeoutFailure
		}
		if failure == nil || failure == invalidMultipart && !errors.Is(err, context.Canceled) && !errors.Is(err, io.ErrClosedPipe) {
			return storageFailure
		}
		return failure
	}
	if name == "video" {
		a.meter.Video = &asset
	} else {
		a.meter.Thumbnail = &asset
	}
	if failure == nil {
		result, problem := a.call(ctx, "upload_progress", map[string]any{"p_result": a.meter})
		if problem != nil {
			return problem
		}
		if result.Code != "OK" {
			return unavailable
		}
	}
	return failure
}

func (a *attempt) receive(ctx context.Context, reader *multipart.Reader, m metadata, body io.Reader) (reply, *problem) {
	var first string
	for range 2 {
		part, name, failure := next(reader, true)
		if failure != nil {
			return reply{}, failure
		}
		if first == name {
			return reply{}, invalidMultipart
		}
		first = name
		if failure := a.file(ctx, part, name, m); failure != nil {
			return reply{}, failure
		}
	}
	if _, err := reader.NextRawPart(); err != io.EOF {
		return reply{}, readFailure(err)
	}
	if _, err := io.Copy(io.Discard, body); err != nil {
		return reply{}, readFailure(err)
	}
	if a.token != "" {
		if access, failure := a.call(ctx, "upload_access", map[string]any{}); failure != nil {
			return reply{}, failure
		} else if access.Code != "OK" {
			return reply{}, unavailable
		}
		delivery, err := a.inspect(ctx, a.cfg.CloudName, *a.meter.Video, *a.meter.Thumbnail)
		switch err {
		case nil:
			a.meter.Cloud, a.meter.Delivery = a.cfg.CloudName, &delivery
		case cloudinary.ErrMetadata:
			return reply{}, &problem{422, "INVALID_MEDIA_METADATA"}
		case cloudinary.ErrStream:
			return reply{}, &problem{422, "MEDIA_NOT_STREAMABLE"}
		default:
			return reply{}, storageFailure
		}
	}
	result, failure := a.call(ctx, "complete_upload", map[string]any{"p_result": a.meter})
	if failure != nil {
		return reply{}, failure
	}
	if (result.Code != "DONE" && result.Code != "PENDING") || !uuid.MatchString(result.VideoID) ||
		!validVideoState(result.Status, result.Embedding) {
		return reply{}, unavailable
	}
	return result, nil
}

type incoming struct {
	io.ReadCloser
	progress func()
}

func (b incoming) Read(p []byte) (int, error) {
	n, err := b.ReadCloser.Read(p)
	if n > 0 {
		b.progress()
	}
	return n, err
}

func (a *attempt) run(w http.ResponseWriter, r *http.Request) (reply, *problem) {
	var m metadata
	m.VideoBytes, m.VideoHash = declaration(r.Header, "Video", maxVideo)
	m.ThumbnailBytes, m.ThumbnailHash = declaration(r.Header, "Thumbnail", maxThumbnail)
	if m.VideoBytes == 0 || m.ThumbnailBytes == 0 || !uuid.MatchString(a.key) {
		return reply{}, invalidField
	}
	if r.ContentLength > maxBody {
		return reply{}, tooLarge
	}
	mediaType, params, err := mime.ParseMediaType(single(r.Header, "Content-Type"))
	if err != nil || mediaType != "multipart/form-data" || params["boundary"] == "" {
		return reply{}, invalidMultipart
	}
	if access, failure := a.call(r.Context(), "upload_access", map[string]any{}); failure != nil {
		return reply{}, failure
	} else if access.Code != "OK" {
		return reply{}, unavailable
	}
	if a.cfg.CloudName == "" || a.cfg.CloudKey == "" || a.cfg.CloudSecret == "" {
		return reply{}, storageFailure
	}
	ctrl := http.NewResponseController(w)
	deadline, ok := r.Context().Deadline()
	if !ok || ctrl.SetReadDeadline(deadline) != nil {
		return reply{}, unavailable
	}
	ctx, cancel := context.WithCancelCause(r.Context())
	defer cancel(nil)
	timer := time.AfterFunc(30*time.Second, func() { cancel(context.DeadlineExceeded) })
	a.progress = func() { timer.Reset(30 * time.Second) }
	defer timer.Stop()
	body := r.Body
	a.interrupt = sync.OnceFunc(func() {
		_ = ctrl.SetReadDeadline(time.Now())
		_ = body.Close()
	})
	r.Body = http.MaxBytesReader(w, incoming{r.Body, a.progress}, maxBody)
	stopped := make(chan struct{})
	stop := context.AfterFunc(ctx, func() {
		defer close(stopped)
		a.interrupt()
	})
	defer func() {
		if !stop() {
			<-stopped
		}
	}()
	reader, err := r.MultipartReader()
	if err != nil {
		return reply{}, invalidMultipart
	}
	if failure := m.fields(reader); failure != nil {
		if ctx.Err() != nil {
			return reply{}, timeoutFailure
		}
		return reply{}, failure
	}
	if a.limiter != nil {
		m.Wait = int((a.limiter.UploadWait(a.actor.UserID, "VIDEO", a.key) + time.Second - 1) / time.Second)
	}
	claim, failure := a.call(ctx, "reserve_upload", map[string]any{"p_data": m})
	if failure != nil {
		return reply{}, failure
	}
	switch claim.Code {
	case "OK":
		if !uuid.MatchString(claim.Token) {
			return reply{}, unavailable
		}
		a.token = claim.Token
		if claim.New && a.limiter != nil {
			a.limiter.ReserveUpload(a.actor.UserID, "VIDEO", a.key)
		}
	case "REPLAY":
	default:
		return reply{}, unavailable
	}
	res, failure := a.receive(ctx, reader, m, r.Body)
	if ctx.Err() != nil {
		failure = timeoutFailure
	}
	if failure != nil && a.token != "" {
		a.fail(failure.code)
	}
	return res, failure
}

func Upload(cfg config.Config, limiter *middleware.Limiter) http.HandlerFunc {
	return uploadHandler(cfg, limiter, cloudinary.Upload, cloudinary.Inspect)
}

func uploadHandler(cfg config.Config, limiter *middleware.Limiter,
	send func(context.Context, config.Config, string, string, int64, io.Reader, func()) (cloudinary.Asset, int64, error),
	inspect func(context.Context, string, cloudinary.Asset, cloudinary.Asset) (cloudinary.Delivery, error),
) http.HandlerFunc {
	var mu sync.Mutex
	active := make(map[string]bool)
	guard := auth.Guard(cfg, func(w http.ResponseWriter, r *http.Request, p auth.Principal) {
		mu.Lock()
		if active[p.UserID] || len(active) >= 2 {
			mu.Unlock()
			w.Header().Set("Retry-After", "1")
			apperror.WriteCode(w, 429, "UPLOAD_BUSY", nil)
			return
		}
		active[p.UserID] = true
		mu.Unlock()
		defer func() {
			mu.Lock()
			delete(active, p.UserID)
			mu.Unlock()
		}()
		key := strings.ToLower(single(r.Header, "Idempotency-Key"))
		if !uuid.MatchString(key) {
			apperror.Write(w, 422)
			return
		}
		// Chỉ RPC biết khóa nào thực sự tạo ý định mới, kể cả sau restart.
		a := attempt{cfg: cfg, actor: p, key: key, limiter: limiter,
			send: send, inspect: inspect}
		res, failure := a.run(w, r)
		if failure != nil {
			var details any
			if failure.status == 429 {
				w.Header().Set("Retry-After", strconv.Itoa(a.retry))
			}
			if failure.code == "NOTICE_ACCEPTANCE_REQUIRED" {
				details = map[string]string{"current_notice_version": a.notice}
			}
			apperror.WriteCode(w, failure.status, failure.code, details)
			return
		}
		if res.Code == "PENDING" {
			w.Header().Set("Retry-After", "5")
			w.WriteHeader(202)
		} else if a.token != "" {
			w.WriteHeader(201)
		}
		_ = json.NewEncoder(w).Encode(Detail[UploadResult]{UploadResult{
			ID: res.VideoID, RequestID: a.key, Status: res.Status, EmbeddingStatus: res.Embedding,
		}})
	})
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 180*time.Second)
		defer cancel()
		deadline, _ := ctx.Deadline()
		_ = http.NewResponseController(w).SetWriteDeadline(deadline)
		guard(w, r.WithContext(ctx))
	}
}
