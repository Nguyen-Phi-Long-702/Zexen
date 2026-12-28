package middleware

import (
	"math"
	"net"
	"net/http"
	"slices"
	"strings"
	"strconv"
	"sync"
	"time"

	"golang.org/x/time/rate"

	"zexen/internal/lib/apperror"
)

const maxKeys = 4096

type Rule struct {
	Name   string
	Limit  int
	Window time.Duration
}

type Charge struct {
	Rule
	Principal string
	Count     int
}

type key struct {
	Rule
	principal string
}

type counter struct {
	bucket  *rate.Limiter
	times   []time.Time
	intents []string
	pending int
}

type Limiter struct {
	mu   sync.Mutex
	keys map[key]*counter
	now  func() time.Time
}

func NewLimiter() *Limiter {
	return &Limiter{keys: make(map[key]*counter), now: time.Now}
}

// Kiểm mọi khóa trước khi trừ lượt để một lỗi không làm mất quota khóa khác.
func (l *Limiter) Reserve(charges ...Charge) time.Duration {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.reserve("", false, charges...)
}

func (l *Limiter) UploadWait(actor, kind, id string) time.Duration {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.reserve(id, true, Charge{Rule{kind, 5, time.Hour}, actor, 1})
}

func (l *Limiter) ReserveUpload(actor, kind, id string) time.Duration {
	if id == "" || (kind != "VIDEO" && kind != "AVATAR") {
		return time.Second
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.reserve(id, false, Charge{Rule{kind, 5, time.Hour}, actor, 1})
}

func PeerIP(r *http.Request) string {
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return ip
}

var loginRule = Rule{"login", 5, 15 * time.Minute}

// Giữ chỗ IP trong lúc xác minh chữ ký Google. Chỉ ghi cửa sổ và trừ
// bucket khi đã biết toàn bộ khóa, kể cả khi không xác minh được subject.
func (l *Limiter) ReserveLogin(ip string, identify func() string) time.Duration {
	peer := Charge{loginRule, "ip:" + ip, 1}
	l.mu.Lock()
	if wait := l.reserve("", true, peer); wait > 0 {
		l.mu.Unlock()
		return wait
	}
	c := l.keys[key{peer.Rule, peer.Principal}]
	c.pending++
	l.mu.Unlock()

	id := identify()
	l.mu.Lock()
	defer l.mu.Unlock()
	c.pending--
	if id == "" {
		return l.reserve("", false, peer)
	}
	return l.reserve("", false, peer, Charge{loginRule, id, 1})
}

func (l *Limiter) ReserveRefresh(ip, session string) time.Duration {
	rule := Rule{"refresh", 10, time.Minute}
	return l.Reserve(Charge{rule, "ip:" + ip, 1}, Charge{rule, "session:" + session, 1})
}

func (l *Limiter) ReserveUser(pattern, actor string, items int) time.Duration {
	rule := Rule{"default", 100, time.Minute}
	switch pattern {
	case "PUT /api/v1/videos/{id}/like", "DELETE /api/v1/videos/{id}/like",
		"PUT /api/v1/users/{id}/follow", "DELETE /api/v1/users/{id}/follow":
		rule.Name, rule.Limit = "relation", 30
	case "POST /api/v1/videos/{id}/comments":
		rule.Name, rule.Limit = "comment", 10
	case "GET /api/v1/feed", "GET /api/v1/feed/popular":
		rule.Name, rule.Limit = "feed", 30
	case "GET /api/v1/search":
		rule.Name, rule.Limit = "search", 20
	case "POST /api/v1/events":
		return l.Reserve(Charge{Rule{"events", 60, time.Minute}, actor, 1},
			Charge{Rule{"items", 120, time.Minute}, actor, items})
	}
	return l.Reserve(Charge{rule, actor, 1})
}

func (l *Limiter) reserve(intent string, hold bool, charges ...Charge) time.Duration {
	now := l.now()
	counts := make(map[key]int, len(charges))
	for _, c := range charges {
		counts[key{c.Rule, c.Principal}] += c.Count
	}
	missing := 0
	var retry time.Duration
	for k, count := range counts {
		if count < 1 || count > k.Limit || k.Window <= 0 {
			return time.Second
		}
		c := l.keys[k]
		if c == nil {
			missing++
			continue
		}
		for len(c.times) > 0 && !c.times[0].After(now.Add(-k.Window)) {
			c.times = c.times[1:]
			if len(c.intents) > 0 {
				c.intents = c.intents[1:]
			}
		}
		if intent != "" && slices.Contains(c.intents, intent) {
			return 0
		}
		if c.pending > 0 && len(c.times)+count+c.pending > k.Limit {
			retry = max(retry, time.Second)
		}
		if excess := len(c.times) + count - k.Limit; excess > 0 {
			retry = max(retry, c.times[excess-1].Add(k.Window).Sub(now))
		}
		if need := float64(count) - c.bucket.TokensAt(now); need > 0 {
			retry = max(retry, time.Duration(math.Ceil(need*float64(k.Window)/float64(k.Limit))))
		}
	}
	if len(l.keys)+missing > maxKeys {
		var earliest time.Duration
		for k, c := range l.keys {
			if _, used := counts[k]; used {
				continue
			}
			var wait time.Duration
			if len(c.times) != 0 {
				wait = c.times[len(c.times)-1].Add(k.Window).Sub(now)
			}
			if c.pending > 0 {
				wait = max(wait, time.Second)
			}
			if wait <= 0 && c.bucket.TokensAt(now) >= float64(k.Limit) {
				delete(l.keys, k)
				if len(l.keys)+missing <= maxKeys {
					break
				}
			} else if earliest == 0 || wait < earliest {
				earliest = max(wait, time.Nanosecond)
			}
		}
		if len(l.keys)+missing > maxKeys {
			return max(retry, earliest, time.Nanosecond)
		}
	}
	if retry > 0 {
		return retry
	}
	for k, count := range counts {
		c := l.keys[k]
		if c == nil {
			speed := rate.Limit(float64(k.Limit) / k.Window.Seconds())
			c = &counter{bucket: rate.NewLimiter(speed, k.Limit)}
			l.keys[k] = c
		}
		if hold {
			continue
		}
		c.bucket.AllowN(now, count)
		if intent != "" {
			c.intents = append(c.intents, intent)
		}
		for range count {
			c.times = append(c.times, now)
		}
	}
	return 0
}

func Allow(w http.ResponseWriter, wait time.Duration, code string) bool {
	if wait <= 0 {
		return true
	}
	w.Header().Set("Retry-After", strconv.Itoa(int(math.Ceil(wait.Seconds()))))
	apperror.WriteCode(w, 429, code, nil)
	return false
}

func (l *Limiter) Public(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if headerBytes(r) > MaxHeaderBytes {
			apperror.Write(w, 431)
			return
		}
		switch r.Method + " " + r.URL.Path {
		case "POST /api/v1/auth/login", "POST /api/v1/auth/google", "POST /api/v1/auth/register",
			"POST /api/v1/auth/challenge", "POST /api/v1/auth/refresh":
		default:
			wait := l.Reserve(Charge{Rule{"public", 100, time.Minute}, PeerIP(r), 1})
			if !Allow(w, wait, "RATE_LIMITED") {
				return
			}
		}
		if r.Method == "GET" && (r.URL.Path == "/api/v1/feed" || r.URL.Path == "/api/v1/feed/popular" ||
			strings.HasPrefix(r.URL.Path, "/api/v1/videos/") && strings.HasSuffix(r.URL.Path, "/comments") ||
			strings.HasPrefix(r.URL.Path, "/api/v1/users/") && strings.HasSuffix(r.URL.Path, "/videos")) {
			next.ServeHTTP(w, r)
			return
		}
		if _, ok := Query(w, r); ok {
			next.ServeHTTP(w, r)
		}
	})
}
