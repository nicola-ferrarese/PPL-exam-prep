package auth

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestRateLimiter(t *testing.T) {
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	l := NewRateLimiter(2, time.Minute)
	l.now = func() time.Time { return now }

	if !l.Allow("a") || !l.Allow("a") {
		t.Error("attempts within the limit are refused")
	}
	if l.Allow("a") {
		t.Error("the third attempt is allowed")
	}
	if !l.Allow("b") {
		t.Error("another key is affected")
	}
	now = now.Add(time.Minute)
	if !l.Allow("a") {
		t.Error("still refused after the period")
	}
}

func TestRateLimiterIsSafeForConcurrentUse(t *testing.T) {
	const limit = 10
	l := NewRateLimiter(limit, time.Hour)
	var allowed atomic.Int64
	var wg sync.WaitGroup
	for range 100 {
		wg.Go(func() {
			if l.Allow("a") {
				allowed.Add(1)
			}
		})
	}
	wg.Wait()
	if got := allowed.Load(); got != limit {
		t.Errorf("%d attempts allowed, want %d", got, limit)
	}
}
