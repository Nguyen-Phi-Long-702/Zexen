package videos

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"

	"zexen/internal/middleware"
)

const (
	maxBody       = 53026816
	MaxAvatarBody = 5308416
	MaxAvatar     = 5 << 20
	maxVideo      = 50 << 20
	maxThumbnail  = 512 << 10
)

var (
	uuid             = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
	digest           = regexp.MustCompile(`^[0-9a-f]{64}$`)
	invalidMultipart = &problem{400, "INVALID_MULTIPART"}
	invalidField     = &problem{422, "VALIDATION_ERROR"}
	invalidFile      = &problem{422, "INVALID_FILE"}
	tooLarge         = &problem{413, "REQUEST_TOO_LARGE"}
)

type problem struct {
	status int
	code   string
}

type metadata struct {
	Wait           int               `json:"wait_seconds,omitempty"`
	Caption        string            `json:"caption"`
	Hashtags       []middleware.Text `json:"hashtags"`
	VideoBytes     int64             `json:"video_bytes"`
	VideoHash      string            `json:"video_sha256"`
	ThumbnailBytes int64             `json:"thumbnail_bytes"`
	ThumbnailHash  string            `json:"thumbnail_sha256"`
	Hash           string            `json:"metadata_hash"`
}

func single(h http.Header, name string) string {
	if len(h.Values(name)) != 1 {
		return ""
	}
	return h.Get(name)
}

func declaration(h http.Header, name string, limit int64) (int64, string) {
	size := single(h, "X-"+name+"-Bytes")
	sum := single(h, "X-"+name+"-SHA256")
	n, err := strconv.ParseInt(size, 10, 64)
	if err != nil || n <= 0 || n > limit || strconv.FormatInt(n, 10) != size || !digest.MatchString(sum) {
		return 0, ""
	}
	return n, sum
}

func AvatarHeaders(h http.Header, contentLength int64) (key, fingerprint string, size int64, sum string, status int) {
	key = strings.ToLower(single(h, "Idempotency-Key"))
	size, sum = declaration(h, "Avatar", MaxAvatar)
	if !uuid.MatchString(key) || size == 0 {
		return "", "", 0, "", 422
	}
	if contentLength > MaxAvatarBody {
		return "", "", 0, "", 413
	}
	m := metadata{VideoBytes: size, VideoHash: sum}
	return key, m.fingerprint("AVATAR"), size, sum, 0
}

func (m metadata) fingerprint(kind string) string {
	var data []byte
	appendText := func(s string) {
		data = binary.BigEndian.AppendUint32(data, uint32(len(s)))
		data = append(data, s...)
	}
	appendText("upload-fingerprint-v1")
	appendText(kind)
	appendText(m.Caption)
	data = binary.BigEndian.AppendUint32(data, uint32(len(m.Hashtags)))
	for _, tag := range m.Hashtags {
		appendText(string(tag))
	}
	data = binary.BigEndian.AppendUint64(data, uint64(m.VideoBytes))
	appendText(m.VideoHash)
	data = binary.BigEndian.AppendUint64(data, uint64(m.ThumbnailBytes))
	appendText(m.ThumbnailHash)
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func readFailure(err error) *problem {
	var limit *http.MaxBytesError
	if errors.As(err, &limit) {
		return tooLarge
	}
	return invalidMultipart
}

func next(reader *multipart.Reader, file bool) (*multipart.Part, string, *problem) {
	part, err := reader.NextRawPart()
	if err != nil {
		return nil, "", readFailure(err)
	}
	count, size := 0, 0
	for k, values := range part.Header {
		for _, v := range values {
			count++
			size += len(k) + len(v)
		}
	}
	h := http.Header(part.Header)
	kind, params, err := mime.ParseMediaType(single(h, "Content-Disposition"))
	name := params["name"]
	_, filename := params["filename"]
	if count > 32 || size > 8192 || len(h.Values("Content-Transfer-Encoding")) != 0 ||
		err != nil || kind != "form-data" || file != filename || (file && params["filename"] == "") {
		return nil, "", invalidMultipart
	}
	if file {
		t, _, err := mime.ParseMediaType(single(h, "Content-Type"))
		valid := (name == "video" && t == "video/mp4") || (name == "thumbnail" && t == "image/jpeg")
		if err != nil || !valid {
			return nil, "", invalidMultipart
		}
	} else if name != "caption" && name != "hashtags" {
		return nil, "", invalidMultipart
	}
	return part, name, nil
}

func validText(s string, limit int) bool {
	return s != "" && !strings.ContainsRune(s, 0) && utf8.ValidString(s) && utf8.RuneCountInString(s) <= limit
}

func (m *metadata) fields(reader *multipart.Reader) *problem {
	var first string
	for range 2 {
		part, name, failure := next(reader, false)
		if failure != nil {
			return failure
		}
		if name == first {
			return invalidMultipart
		}
		first = name
		raw, err := io.ReadAll(io.LimitReader(part, 4097))
		if err != nil {
			return readFailure(err)
		}
		if len(raw) > 4096 || !utf8.Valid(raw) {
			return invalidField
		}
		if name == "caption" {
			m.Caption = norm.NFC.String(string(raw))
			if !validText(m.Caption, 300) {
				return invalidField
			}
		} else {
			if status := middleware.Decode(raw, &m.Hashtags); status != 0 {
				return &problem{status, "VALIDATION_ERROR"}
			}
			if len(m.Hashtags) > 10 {
				return invalidField
			}
			for _, tag := range m.Hashtags {
				if !middleware.Hashtag(string(tag)) {
					return invalidField
				}
			}
		}
	}
	m.Hash = m.fingerprint("VIDEO")
	return nil
}

func copyPart(dst io.Writer, src io.Reader, declared, capBytes int64, expected string) *problem {
	h := sha256.New()
	var prefix [8]byte
	limited := io.LimitReader(src, declared)
	n, err := io.ReadFull(limited, prefix[:min(declared, 8)])
	if err != nil {
		if err == io.EOF || err == io.ErrUnexpectedEOF && n > 0 {
			return invalidFile
		}
		return readFailure(err)
	}
	written, err := io.Copy(io.MultiWriter(dst, h), io.MultiReader(bytes.NewReader(prefix[:n]), limited))
	if err != nil {
		if errors.Is(err, io.ErrClosedPipe) {
			return storageFailure
		}
		return readFailure(err)
	}
	var probe [1]byte
	extra, err := io.ReadFull(src, probe[:])
	if extra != 0 && declared == capBytes {
		return &problem{413, "FILE_TOO_LARGE"}
	}
	if err != nil && err != io.EOF {
		return readFailure(err)
	}
	if extra != 0 || written != declared || hex.EncodeToString(h.Sum(nil)) != expected {
		return invalidFile
	}
	if capBytes == maxVideo && (n < 8 || string(prefix[4:]) != "ftyp") ||
		capBytes == maxThumbnail && (n < 3 || prefix[0] != 0xff || prefix[1] != 0xd8 || prefix[2] != 0xff) {
		return &problem{400, "INVALID_FILE"}
	}
	return nil
}
