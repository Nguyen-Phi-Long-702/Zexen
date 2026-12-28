package middleware

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"os"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-playground/validator/v10"
	"golang.org/x/text/unicode/norm"

	"zexen/internal/lib/apperror"
)

const MaxHeaderBytes = 16384

var validate = validator.New(validator.WithRequiredStructEnabled())

func ValidEmail(email string) bool {
	return validate.Var(email, "email") == nil
}

func headerBytes(r *http.Request) int {
	n := 0
	if r.Host != "" {
		n = len("Host") + len(r.Host)
	}
	for name, values := range r.Header {
		for _, value := range values {
			n += len(name) + len(value)
		}
	}
	return n
}

func Query(w http.ResponseWriter, r *http.Request, allowed ...string) (url.Values, bool) {
	if len(r.URL.RawQuery) > 4096 {
		apperror.Write(w, 414)
		return nil, false
	}
	query, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil || len(query.Get("cursor")) > 2048 {
		apperror.Write(w, 422)
		return nil, false
	}
	for key, values := range query {
		if !slices.Contains(allowed, key) || len(values) != 1 || !utf8.ValidString(values[0]) {
			apperror.Write(w, 422)
			return nil, false
		}
	}
	return query, true
}

// Chỉ chuẩn hóa trường văn bản, giữ nguyên mật khẩu và token.
type Text string

func (s *Text) UnmarshalJSON(data []byte) error {
	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*s = Text(norm.NFC.String(value))
	return nil
}

// Bio phân biệt bỏ qua, xóa bằng null/chuỗi rỗng và cập nhật.
type NullableText struct {
	Set   bool
	Value *Text `validate:"omitempty,max=160"`
}

func (n *NullableText) UnmarshalJSON(data []byte) error {
	n.Set = true
	n.Value = nil
	if string(data) == "null" || string(data) == `""` {
		return nil
	}
	return json.Unmarshal(data, &n.Value)
}

func (s Text) Length() int {
	return utf8.RuneCountInString(string(s))
}

func ReadJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	controller := http.NewResponseController(w)
	if controller.SetReadDeadline(time.Now().Add(10*time.Second)) != nil {
		apperror.Write(w, 503)
		return false
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 65536))
	var clearErr error
	if err == nil {
		clearErr = controller.SetReadDeadline(time.Time{})
	} else {
		w.Header().Set("Connection", "close")
	}
	var tooLarge *http.MaxBytesError
	switch {
	case errors.As(err, &tooLarge):
		apperror.Write(w, 413)
	case errors.Is(err, os.ErrDeadlineExceeded):
		apperror.Write(w, 408)
	case err != nil:
		apperror.Write(w, 400)
	case clearErr != nil:
		apperror.Write(w, 503)
	default:
		if status := Decode(body, dst); status != 0 {
			apperror.Write(w, status)
			return false
		}
		return true
	}
	return false
}

func Decode(body []byte, dst any) int {
	if !json.Valid(body) {
		return 400
	}
	if !utf8.Valid(body) || !pairedSurrogates(body) {
		return 422
	}
	tokens := json.NewDecoder(bytes.NewReader(body))
	tokens.UseNumber()
	if !matches(tokens, reflect.TypeOf(dst).Elem(), 1) {
		return 422
	}
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.DisallowUnknownFields()
	if dec.Decode(dst) != nil || (reflect.TypeOf(dst).Elem().Kind() == reflect.Struct && validate.Struct(dst) != nil) {
		return 422
	}
	if value, ok := dst.(interface{ Valid() bool }); ok && !value.Valid() {
		return 422
	}
	var extra json.RawMessage
	if dec.Decode(&extra) != io.EOF {
		return 400
	}
	return 0
}

// json.Valid đã kiểm cú pháp escape nhưng vẫn nhận surrogate lẻ.
func pairedSurrogates(b []byte) bool {
	for i := 0; i < len(b); i++ {
		if b[i] != '\\' {
			continue
		}
		i++
		if b[i] != 'u' {
			continue
		}
		v, _ := strconv.ParseUint(string(b[i+1:i+5]), 16, 16)
		i += 4
		if v < 0xd800 || v > 0xdfff {
			continue
		}
		if v >= 0xdc00 || len(b) < i+7 || b[i+1] != '\\' || b[i+2] != 'u' {
			return false
		}
		low, _ := strconv.ParseUint(string(b[i+3:i+7]), 16, 16)
		if low < 0xdc00 || low > 0xdfff {
			return false
		}
		i += 6
	}
	return true
}

// encoding/json chấp nhận key khác hoa thường và ghi đè key trùng.
func matches(dec *json.Decoder, typ reflect.Type, depth int) bool {
	token, err := dec.Token()
	if typ == reflect.TypeFor[NullableText]() {
		_, isString := token.(string)
		return err == nil && (token == nil || isString)
	}
	if err != nil || token == nil {
		return false
	}
	if typ.Kind() == reflect.Pointer {
		typ = typ.Elem()
	}
	delim, ok := token.(json.Delim)
	if !ok {
		return typ.Kind() != reflect.Struct && typ.Kind() != reflect.Slice
	}
	if depth > 8 {
		return false
	}
	switch delim {
	case '{':
		if typ.Kind() != reflect.Struct {
			return false
		}
		fields := make(map[string]reflect.Type, typ.NumField())
		for i := range typ.NumField() {
			field := typ.Field(i)
			key, _, _ := strings.Cut(field.Tag.Get("json"), ",")
			if field.IsExported() && key != "" && key != "-" {
				fields[key] = field.Type
			}
		}
		for dec.More() {
			key, err := dec.Token()
			if err != nil {
				return false
			}
			name, ok := key.(string)
			field := fields[name]
			if !ok || field == nil || !matches(dec, field, depth+1) {
				return false
			}
			delete(fields, name)
		}
	case '[':
		if typ.Kind() != reflect.Slice {
			return false
		}
		for dec.More() {
			if !matches(dec, typ.Elem(), depth+1) {
				return false
			}
		}
	default:
		return false
	}
	_, err = dec.Token()
	return err == nil
}
