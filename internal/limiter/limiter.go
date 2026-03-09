package limiter

import (
	"sync/atomic"
	"time"
)

// Limiter implements a lock-free fixed-window rate limiter using atomic CAS.
// It allows at most limitPerSec requests per 1-second window.
type Limiter struct {
	curRequests atomic.Int64
	windowStart atomic.Int64 // UnixNano
	limitPerSec int64
}

// NewLimiter returns a Limiter that permits limit requests per second.
func NewLimiter(limit int) *Limiter {
	l := &Limiter{limitPerSec: int64(limit)}
	l.windowStart.Store(time.Now().UnixNano())
	return l
}

// Allow reports whether one more request is permitted in the current window.
func (l *Limiter) Allow() bool {
	now := time.Now().UnixNano()
	ws := l.windowStart.Load()

	if now-ws >= int64(time.Second) {
		if l.windowStart.CompareAndSwap(ws, now) {
			l.curRequests.Store(0)
		}
	}

	if l.curRequests.Add(1) <= l.limitPerSec {
		return true
	}
	l.curRequests.Add(-1)
	return false
}
