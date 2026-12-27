package middleware

import (
	"math"
	"net"
	"net/http"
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
	bucket *rate.Limiter
	times  []time.Time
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
		c.bucket.AllowN(now, count)
		for range count {
			c.times = append(c.times, now)
		}
	}
	return 0
}

func (l *Limiter) Public(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if headerBytes(r) > MaxHeaderBytes {
			apperror.Write(w, 431)
			return
		}
		ip, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			ip = r.RemoteAddr
		}
		wait := l.Reserve(Charge{Rule{"public", 100, time.Minute}, ip, 1})
		if wait > 0 {
			w.Header().Set("Retry-After", strconv.Itoa(int(math.Ceil(wait.Seconds()))))
			apperror.Write(w, 429)
			return
		}
		if _, ok := Query(w, r); ok {
			next.ServeHTTP(w, r)
		}
	})
}
