package ratelimit

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
	"unsafe"
)

// Fiber hands out strings that point into a buffer it reuses for the next
// request. A key must survive that.
func TestMemoryKeepsItsOwnCopyOfAKey(t *testing.T) {
	m := NewMemory(1, time.Minute)
	buffer := []byte("10.0.0.1")
	m.Take(unsafe.String(&buffer[0], len(buffer)), time.Time{}) //nolint:gosec // what Fiber does
	copy(buffer, "10.0.0.2")
	if m.Take("10.0.0.1", time.Time{}) {
		t.Error("the first address got a second attempt")
	}
	if !m.Take("10.0.0.2", time.Time{}) {
		t.Error("the second address was refused its first attempt")
	}
}

func TestMemoryLimitsPerKeyInASlidingWindow(t *testing.T) {
	start := time.Date(2026, 8, 5, 0, 0, 0, 0, time.UTC)
	m := NewMemory(2, time.Minute)
	take := func(key string, after time.Duration, want bool) {
		t.Helper()
		if got := m.Take(key, start.Add(after)); got != want {
			t.Fatalf("Take(%s, %v) = %v, want %v", key, after, got, want)
		}
	}
	take("a", 0, true)
	take("a", 30*time.Second, true)
	take("a", 59*time.Second, false)
	take("b", 59*time.Second, true)
	take("a", 60*time.Second, true) // the first attempt has left the window
	take("a", 61*time.Second, false)
	m.Reset("a")
	take("a", 61*time.Second, true)
	take("c", time.Hour, true)
	if len(m.attempts) != 1 {
		t.Fatalf("expired keys must be dropped, got %d", len(m.attempts))
	}
}

func TestMemoryCountsConcurrentAttempts(t *testing.T) {
	m := NewMemory(5, time.Minute)
	now := time.Now()
	var allowed atomic.Int64
	var wg sync.WaitGroup
	for range 50 {
		wg.Go(func() {
			if m.Take("a", now) {
				allowed.Add(1)
			}
		})
	}
	wg.Wait()
	if allowed.Load() != 5 {
		t.Fatalf("expected 5 attempts, got %d", allowed.Load())
	}
}
