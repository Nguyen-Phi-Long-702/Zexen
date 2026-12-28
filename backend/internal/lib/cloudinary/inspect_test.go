package cloudinary

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

func box(kind string, parts ...[]byte) []byte {
	body := bytes.Join(parts, nil)
	b := binary.BigEndian.AppendUint32(nil, uint32(len(body)+8))
	return append(append(b, kind...), body...)
}

func track(entry []byte) []byte {
	return box("trak", box("mdia", box("minf", box("stbl", box("stsd", []byte{0, 0, 0, 0, 0, 0, 0, 1}, entry)))))
}

func sample() ([]byte, []byte, []byte, Asset, Asset) {
	const base = "zexen/24a7162f-1720-4726-a5f4-d58519d1e434/24a7162f-1720-4726-a5f4-d58519d1e434/"
	v := Asset{ID: base + "video", Resource: "video", AssetID: "a", Format: "mp4", Version: 3,
		Width: 360, Height: 640, Duration: 3, Video: &Codec{"h264"}}
	t := Asset{ID: base + "thumbnail", Resource: "image", AssetID: "b", Format: "jpg", Version: 2,
		Width: 180, Height: 320, Bytes: 10}
	header := make([]byte, 78)
	binary.BigEndian.PutUint16(header[24:], 640)
	binary.BigEndian.PutUint16(header[26:], 360)
	color := box("colr", []byte("nclx\x00\x01\x00\x01\x00\x01\x00"))
	avc := box("avcC", []byte{1, 66, 0, 41, 255, 225, 0})
	ftyp := box("ftyp", []byte("isom0000"))
	moov := box("moov", track(box("avc1", header, avc, color)))
	mdat := box("mdat", []byte("media"))
	v.Bytes = int64(len(ftyp) + len(moov) + len(mdat))
	return ftyp, moov, mdat, v, t
}

func TestMP4(t *testing.T) {
	f, m, d, v, _ := sample()
	deep := box("free")
	for range 8 {
		deep = box("udta", deep)
	}
	extended := binary.BigEndian.AppendUint64([]byte("\x00\x00\x00\x01mdat"), 21)
	extended = append(extended, d[8:]...)
	for _, tc := range []struct {
		name string
		data [][]byte
		ok   bool
	}{
		{"fast", [][]byte{f, m, d}, true},
		{"extended", [][]byte{f, m, extended}, true},
		{"late", [][]byte{f, d, m}, false},
		{"missing", [][]byte{f, d}, false},
		{"missingData", [][]byte{f, m}, false},
		{"duplicate", [][]byte{f, m, m, d}, false},
		{"partial", [][]byte{f, m[:len(m)-1]}, false},
		{"short", [][]byte{f, m, extended[:15]}, false},
		{"overflow", [][]byte{f, m, extended[:8], bytes.Repeat([]byte{255}, 8)}, false},
		{"zero", [][]byte{f, make([]byte, 8), m, d}, false},
		{"nested", [][]byte{f, deep, m, d}, false},
		{"tooMany", [][]byte{f, bytes.Repeat(box("free"), 4096), m, d}, false},
		{"hdr", [][]byte{f, bytes.Replace(m, []byte("nclx\x00\x01\x00\x01"), []byte("nclx\x00\x01\x00\x10"), 1), d}, false},
		{"unknown", [][]byte{f, bytes.Replace(m, []byte("colr"), []byte("free"), 1), d}, false},
		{"childOverrun", [][]byte{f, box("moov", m[8:len(m)-1]), d}, false},
	} {
		data := bytes.Join(tc.data, nil)
		v.Bytes = int64(len(data))
		if (inspectMP4(data, v) == nil) != tc.ok {
			t.Error(tc.name)
		}
	}
	v.Audio = &Codec{"aac"}
	if inspectMP4(bytes.Join([][]byte{f, m, d}, nil), v) == nil {
		t.Fatal("missing audio")
	}
	audio := track(box("mp4a", make([]byte, 28), box("esds")))
	data := bytes.Join([][]byte{f, box("moov", m[8:], audio), d}, nil)
	v.Bytes = int64(len(data))
	if err := inspectMP4(data, v); err != nil {
		t.Fatal(err)
	}
	v.Audio = &Codec{}
	if inspectMP4(data, v) == nil {
		t.Fatal("empty codec with audio track")
	}
}

func TestInspect(t *testing.T) {
	old := client.Transport
	defer func() { client.Transport = old }()
	f, m, _, v, cover := sample()
	v.Audio = &Codec{}
	v.Duration = 60
	data := bytes.Join([][]byte{f, m, box("mdat", make([]byte, window))}, nil)
	v.Bytes = int64(len(data))
	valid := fmt.Sprintf("bytes 0-1048575/%d", v.Bytes)
	for _, tc := range []struct {
		status int
		cr     string
		size   int
		ok     bool
	}{
		{200, "", len(data), true}, {206, valid, window, true}, {206, "bytes 1-1048576/3000000", window, false},
		{206, "", window, false}, {206, valid, 100, false}, {302, "", 0, false}, {416, "", 0, false},
	} {
		src := bytes.NewReader(data[:tc.size])
		calls := 0
		client.Transport = transport(func(r *http.Request) (*http.Response, error) {
			calls++
			until, ok := r.Context().Deadline()
			if !ok || time.Until(until) > 5*time.Second || r.Header.Get("Range") != "bytes=0-1048575" ||
				r.URL.String() != "https://res.cloudinary.com/test/video/upload/fl_original/v3/"+v.ID+".mp4" ||
				r.Header.Get("Authorization") != "" {
				t.Fatal("unexpected probe")
			}
			h := http.Header{"Location": {"https://example.invalid/other"}}
			if tc.cr != "" {
				h.Set("Content-Range", tc.cr)
			}
			return &http.Response{StatusCode: tc.status, Body: io.NopCloser(src), Header: h, ContentLength: -1}, nil
		})
		result, err := Inspect(context.Background(), "test", v, cover)
		if calls != 1 || (err == nil) != tc.ok || tc.size-src.Len() > window ||
			tc.ok && !strings.HasSuffix(result.Thumbnail, "/fl_original/v2/"+cover.ID+".jpg") {
			t.Fatalf("status %d range %s error %v", tc.status, tc.cr, err)
		}
	}
	for _, change := range []func(*Asset, *Asset){
		func(a, b *Asset) { a.ID = "../bad" },
		func(a, b *Asset) { a.Video = &Codec{"hevc"} },
		func(a, b *Asset) { a.Audio = &Codec{"opus"} },
		func(a, b *Asset) { a.Duration = 60.01 },
		func(a, b *Asset) { a.Duration = 60.001 },
		func(a, b *Asset) { a.Duration = 0 },
		func(a, b *Asset) { a.Height = 1281 },
		func(a, b *Asset) { b.Format = "png" },
		func(a, b *Asset) { b.Width++ },
		func(a, b *Asset) { b.Bytes = 524289 },
	} {
		a, b := v, cover
		change(&a, &b)
		if _, err := Inspect(context.Background(), "test", a, b); err != ErrMetadata {
			t.Error("invalid metadata")
		}
	}
}
