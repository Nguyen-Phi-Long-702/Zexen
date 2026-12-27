package middleware

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type sample struct {
	Value Text     `json:"value" validate:"required,max=3"`
	Child *sample  `json:"child"`
	Items []sample `json:"items" validate:"dive"`
}

type recorder struct {
	*httptest.ResponseRecorder
	deadline time.Time
}

func (w *recorder) SetReadDeadline(v time.Time) error {
	w.deadline = v
	return nil
}

func TestReadJSON(t *testing.T) {
	ok := `{"value":"a\u0301\ud83d\ude00b"}`
	deep := strings.Repeat(`{"value":"a","child":`, 7) + ok + strings.Repeat("}", 7)
	exact := ok + strings.Repeat(" ", 65536-len(ok))
	for _, tc := range []struct {
		body string
		want int
	}{
		{ok, 200}, {exact, 200}, {exact + " ", 413}, {deep, 200},
		{`{"value":"a","child":` + deep + "}", 422},
		{"", 400}, {"{", 400}, {ok + ok, 400}, {ok + "x", 400},
		{`{"Value":"a"}`, 422}, {`{"value":"a","v\u0061lue":"b"}`, 422},
		{`{"value":"a","child":{"value":"a","x":1}}`, 422},
		{`{"value":"a","items":[{"value":"a","value":"b"}]}`, 422},
		{`{"value":"a","items":[{"VALUE":"a"}]}`, 422},
		{`{"value":"a","items":[{}]}`, 422}, {`{"value":null}`, 422},
		{`{"value":1}`, 422}, {`{"value":"abcd"}`, 422}, {"{}", 422},
		{`{"value":"\ud800"}`, 422}, {`{"value":"\udfff"}`, 422},
		{`{"value":"\ud800\u0061"}`, 422}, {"{\"value\":\"\xff\"}", 422},
	} {
		w := &recorder{ResponseRecorder: httptest.NewRecorder()}
		var dst sample
		r := httptest.NewRequest("POST", "/", strings.NewReader(tc.body))
		got := ReadJSON(w, r, &dst)
		if w.Code != tc.want || got != (tc.want == 200) || (got && !w.deadline.IsZero()) {
			t.Fatalf("%.60q (%d bytes): got %d, want %d", tc.body, len(tc.body), w.Code, tc.want)
		}
		if tc.body == ok && (dst.Value != "á😀b" || dst.Value.Length() != 3) {
			t.Fatal("NFC/code points")
		}
	}
	w := httptest.NewRecorder()
	body := strings.NewReader(ok)
	ReadJSON(w, httptest.NewRequest("POST", "/", body), &sample{})
	if w.Code != 503 || body.Len() != len(ok) {
		t.Fatal("unsupported deadline must fail before read")
	}
}

func TestQuery(t *testing.T) {
	for _, tc := range []struct {
		raw  string
		want int
	}{
		{"q=" + strings.Repeat("x", 4094), 200}, {"q=" + strings.Repeat("x", 4095), 414},
		{"cursor=%41" + strings.Repeat("x", 2047), 200}, {"cursor=" + strings.Repeat("x", 2049), 422},
		{"q=a&q=b", 422}, {"other=a", 422}, {"q=a&x=%zz", 422}, {"q=%ff", 422},
	} {
		w := httptest.NewRecorder()
		Query(w, httptest.NewRequest("GET", "/?"+tc.raw, nil), "q", "cursor")
		if w.Code != tc.want {
			t.Errorf("%.30q: got %d, want %d", tc.raw, w.Code, tc.want)
		}
	}
}

func TestHeaderBytes(t *testing.T) {
	h := NewLimiter().Public(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(204)
	}))
	r := httptest.NewRequest("GET", "/", nil)
	r.Header["X"] = []string{"v", strings.Repeat("a", MaxHeaderBytes-4-len(r.Host)-3)}
	for _, status := range []int{204, 431} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != status {
			t.Fatalf("got %d, want %d", w.Code, status)
		}
		r.Header["X"][1] += "a"
	}
}
