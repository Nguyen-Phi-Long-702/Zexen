package main

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"runtime"
	"runtime/metrics"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/lestrrat-go/jwx/v2/jwa"
	"github.com/lestrrat-go/jwx/v2/jwk"
	"github.com/lestrrat-go/jwx/v2/jws"

	"zexen/internal/config"
	"zexen/internal/lib/lexical"
)

func TestConcurrentReplay(t *testing.T) {
	private, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	key, err := jwk.FromRaw(private)
	if err != nil || key.Set(jwk.KeyIDKey, "fixture") != nil || key.Set(jwk.AlgorithmKey, jwa.ES256) != nil {
		t.Fatal("fixture key")
	}
	pub, err := key.PublicKey()
	if err != nil {
		t.Fatal(err)
	}
	const id = "24a7162f-1720-4726-a5f4-d58519d1e434"
	started := make(chan struct{}, 3)
	release := make(chan struct{})
	resume := sync.OnceFunc(func() { close(release) })
	db := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/auth/v1/.well-known/jwks.json":
			_ = json.NewEncoder(w).Encode(map[string]any{"keys": []jwk.Key{pub}})
		case "/rest/v1/rpc/session_user_info":
			var args map[string]string
			_ = json.NewDecoder(r.Body).Decode(&args)
			_, _ = fmt.Fprintf(w, `{"id":"%s","username":"fixture","display_name":"Test"}`, args["p_user_id"])
		case "/rest/v1/rpc/upload_access":
			_, _ = io.WriteString(w, `{"code":"OK"}`)
		case "/rest/v1/rpc/reserve_upload":
			started <- struct{}{}
			_, _ = io.WriteString(w, `{"code":"REPLAY"}`)
		case "/rest/v1/rpc/complete_upload":
			_, _ = fmt.Fprintf(w, `{"code":"DONE","video_id":"%s","status":"PUBLISHED","embedding_status":"PENDING"}`, id)
		case "/rest/v1/rpc/get_upload_status":
			_, _ = io.WriteString(w, "null")
		default:
			t.Error("unexpected RPC")
		}
	}))
	defer db.Close()
	api := httptest.NewServer(server(config.Config{URL: db.URL, Key: "test", Publishable: "test",
		CloudName: "fixture", CloudKey: "test", CloudSecret: "test"}).Handler)
	defer api.Close()
	defer resume()
	client := api.Client()
	client.Timeout = 10 * time.Second
	url := api.URL + "/api/v1/"
	var tokens [3]string
	for i := range tokens {
		raw, _ := json.Marshal(map[string]any{"iss": db.URL + "/auth/v1", "sub": fmt.Sprint(i) + id[1:],
			"session_id": id, "exp": time.Now().Unix() + 60, "aud": "authenticated", "role": "authenticated"})
		token, err := jws.Sign(raw, jws.WithKey(jwa.ES256, key))
		if err != nil {
			t.Fatal(err)
		}
		tokens[i] = "Bearer " + string(token)
	}
	send := func(req *http.Request, want int, fragment string) time.Duration {
		start := time.Now()
		resp, err := client.Do(req)
		if err != nil {
			t.Error(err)
			return 0
		}
		body, err := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if err != nil || resp.StatusCode != want || !strings.Contains(string(body), fragment) {
			t.Errorf("expected %d %s, got %d", want, fragment, resp.StatusCode)
		}
		return time.Since(start)
	}
	get := func(path string) time.Duration {
		req, _ := http.NewRequest("GET", url+path, nil)
		if path != "health" {
			req.Header.Set("Authorization", tokens[0])
			return send(req, 404, "NOT_FOUND")
		}
		return send(req, 200, "ok")
	}
	t.Log("first health", get("health"))
	get("uploads/" + id)
	video := append([]byte("0000ftyp"), make([]byte, 1172565-8)...)
	cover := append([]byte{255, 216, 255}, make([]byte, 22588-3)...)
	const prefix = "--test\r\nContent-Disposition: form-data; name="
	const head = prefix + "\"caption\"\r\n\r\nTest\r\n" + prefix + "\"hashtags\"\r\n\r\n[]\r\n" +
		prefix + "\"video\"; filename=\"v.mp4\"\r\nContent-Type: video/mp4\r\n\r\n"
	const middle = "\r\n" + prefix + "\"thumbnail\"; filename=\"t.jpg\"\r\nContent-Type: image/jpeg\r\n\r\n"
	stream := func(i int) {
		reader, writer := io.Pipe()
		defer func() { _ = reader.Close() }()
		done := make(chan struct{})
		go func() {
			defer close(done)
			defer func() { _ = writer.Close() }()
			_, _ = io.WriteString(writer, head)
			<-release
			for chunk := range slices.Chunk(video, 32768) {
				if _, err := writer.Write(chunk); err != nil {
					return
				}
				time.Sleep(10 * time.Millisecond)
			}
			_, _ = io.Copy(writer, io.MultiReader(strings.NewReader(middle), bytes.NewReader(cover), strings.NewReader("\r\n--test--\r\n")))
		}()
		req, _ := http.NewRequest("POST", url+"videos/upload", reader)
		req.Header.Set("Authorization", tokens[i])
		req.Header.Set("Idempotency-Key", id)
		req.Header.Set("Content-Type", "multipart/form-data; boundary=test")
		for k, b := range map[string][]byte{"Video": video, "Thumbnail": cover} {
			req.Header.Set("X-"+k+"-SHA256", fmt.Sprintf("%x", sha256.Sum256(b)))
			req.Header.Set("X-"+k+"-Bytes", fmt.Sprint(len(b)))
		}
		t.Log("replay", i, send(req, 200, "PUBLISHED"))
		<-done
	}
	var base runtime.MemStats
	runtime.ReadMemStats(&base)
	sched := []metrics.Sample{{Name: "/sched/latencies:seconds"}}
	metrics.Read(sched)
	before := slices.Clone(sched[0].Value.Float64Histogram().Counts)
	var group sync.WaitGroup
	for i := range 2 {
		group.Add(1)
		go func() {
			defer group.Done()
			stream(i)
		}()
		select {
		case <-started:
		case <-time.After(4 * time.Second):
			t.Fatal("reader not reserved")
		}
		req, _ := http.NewRequest("POST", url+"videos/upload", nil)
		req.Header.Set("Authorization", tokens[i*2])
		t.Log("busy", send(req, 429, "UPLOAD_BUSY"))
	}
	resume()
	var timings, embeddings []time.Duration
	for range 12 {
		start := time.Now()
		v := lexical.Embed("Cà phê Việt Nam, cà phê sáng", []string{"ẩm_thực", "Hà_Nội"})
		embeddings = append(embeddings, time.Since(start))
		if len(v) != lexical.Dimensions {
			t.Error("missing embedding")
		}
		timings = append(timings, get("health"))
		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		t.Logf("rss=%d HeapAlloc=%d HeapInuse=%d StackInuse=%d NumGC=%d PauseTotalNs=%d delta=%d goroutines=%d",
			rss(), m.HeapAlloc, m.HeapInuse, m.StackInuse, m.NumGC, m.PauseTotalNs, m.PauseTotalNs-base.PauseTotalNs, runtime.NumGoroutine())
		time.Sleep(20 * time.Millisecond)
	}
	group.Wait()
	slices.Sort(timings)
	slices.Sort(embeddings)
	t.Log("lexical n=12 p50", embeddings[5], "p95", embeddings[11])
	metrics.Read(sched)
	h := sched[0].Value.Float64Histogram()
	var count, seen uint64
	for i, n := range h.Counts {
		count += n - before[i]
	}
	t.Log("health n=12 p50", timings[5], "p95", timings[11], "scheduler samples", count, "after goroutines", runtime.NumGoroutine())
	for i, n := range h.Counts {
		seen += n - before[i]
		if count > 0 && seen*100 >= 95*count {
			t.Log("scheduler p95 upper seconds", h.Buckets[i+1])
			break
		}
	}
}
