package auth

import (
	"sync"
	"time"
)

// RateLimiter allows a limited number of attempts per key in each period. It
// is kept in memory, so a restart resets it.
type RateLimiter struct {
	limit  int
	period time.Duration
	now    func() time.Time

	mu          sync.Mutex // protects the fields below
	periodStart time.Time
	attempts    map[string]int
}

// NewRateLimiter returns a limiter that allows limit attempts per period.
func NewRateLimiter(limit int, period time.Duration) *RateLimiter {
	return &RateLimiter{limit: limit, period: period, now: time.Now, attempts: make(map[string]int)}
}

// Allow counts an attempt and reports whether it is within the limit.
func (l *RateLimiter) Allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	// All keys share one period. Starting over clears the map, which also
	// keeps it from growing forever.
	if now := l.now(); now.Sub(l.periodStart) >= l.period {
		l.periodStart = now
		clear(l.attempts)
	}
	if l.attempts[key] >= l.limit {
		return false
	}
	l.attempts[key]++
	return true
}
