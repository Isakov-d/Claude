package httpapi

import (
	"sync"
	"time"
)

// limiter is a tiny fixed-window rate limiter for failed redemption attempts,
// keyed by client identifier (IP or test id). It is intentionally minimal.
type limiter struct {
	mu     sync.Mutex
	max    int
	window time.Duration
	m      map[string]*window
}

type window struct {
	count   int
	resetAt time.Time
}

func newLimiter(max int, w time.Duration) *limiter {
	return &limiter{max: max, window: w, m: make(map[string]*window)}
}

// Limited reports whether the key has reached the failure cap for the current window.
func (l *limiter) Limited(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	w := l.m[key]
	if w == nil || time.Now().After(w.resetAt) {
		return false
	}
	return w.count >= l.max
}

// Fail records a failed attempt for the key.
func (l *limiter) Fail(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	w := l.m[key]
	if w == nil || time.Now().After(w.resetAt) {
		w = &window{resetAt: time.Now().Add(l.window)}
		l.m[key] = w
	}
	w.count++
}
