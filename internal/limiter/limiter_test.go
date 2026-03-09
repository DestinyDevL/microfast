package limiter

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// TestLimiterAllows verifies that requests within the limit are allowed.
func TestLimiterAllows(t *testing.T) {
	lim := NewLimiter(5)
	for i := 0; i < 5; i++ {
		if !lim.Allow() {
			t.Fatalf("expected Allow()=true for request %d within limit of 5", i+1)
		}
	}
}

// TestLimiterBlocks verifies that requests exceeding the limit are blocked.
func TestLimiterBlocks(t *testing.T) {
	lim := NewLimiter(3)
	for i := 0; i < 3; i++ {
		lim.Allow()
	}
	if lim.Allow() {
		t.Error("expected Allow()=false after exhausting limit of 3")
	}
}

// TestLimiterWindowResets verifies that the counter resets after 1 second.
func TestLimiterWindowResets(t *testing.T) {
	lim := NewLimiter(2)
	lim.Allow()
	lim.Allow()
	if lim.Allow() {
		t.Fatal("should be blocked before window reset")
	}

	// Wait for the 1-second window to expire
	time.Sleep(1100 * time.Millisecond)

	if !lim.Allow() {
		t.Error("expected Allow()=true after window reset")
	}
}

// TestLimiterConcurrent verifies thread-safety of the limiter under heavy
// concurrent load. The total number of allowed requests must never exceed
// the per-second limit.
func TestLimiterConcurrent(t *testing.T) {
	const limit = 100
	lim := NewLimiter(limit)

	var allowed atomic.Int32
	var wg sync.WaitGroup
	goroutines := 200

	wg.Add(goroutines)
	for i := 0; i < goroutines; i++ {
		go func() {
			defer wg.Done()
			if lim.Allow() {
				allowed.Add(1)
			}
		}()
	}
	wg.Wait()

	got := int(allowed.Load())
	if got > limit {
		t.Errorf("concurrent limiter allowed %d requests, want <= %d", got, limit)
	}
}

// BenchmarkLimiterAllow measures the throughput of the limiter under lock contention.
func BenchmarkLimiterAllow(b *testing.B) {
	lim := NewLimiter(1 << 31) // effectively unlimited so we measure lock overhead
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			lim.Allow()
		}
	})
}
