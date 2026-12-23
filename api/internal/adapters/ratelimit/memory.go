// Package ratelimit limits repeated attempts at sensitive operations.
package ratelimit

import (
	"strings"
	"sync"
	"time"
)

// Memory allows max attempts per key in a sliding window. Counts live in this
// process only: they reset on restart, and each API instance keeps its own, so
// running several instances multiplies the limit. Move this to shared storage
// before scaling out.
type Memory struct {
	max    int
	window time.Duration

	mu        sync.Mutex
	attempts  map[string][]time.Time
	nextSweep time.Time
}

func NewMemory(maxAttempts int, window time.Duration) *Memory {
	return &Memory{max: maxAttempts, window: window, attempts: map[string][]time.Time{}}
}

func (m *Memory) Take(key string, now time.Time) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !now.Before(m.nextSweep) {
		for k, times := range m.attempts {
			if len(m.recent(times, now)) == 0 {
				delete(m.attempts, k)
			}
		}
		m.nextSweep = now.Add(m.window)
	}
	recent := m.recent(m.attempts[key], now)
	if len(recent) >= m.max {
		return false
	}
	// The key may point into a buffer the caller reuses.
	m.attempts[strings.Clone(key)] = append(recent, now)
	return true
}

func (m *Memory) Reset(key string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.attempts, key)
}

// recent drops the attempts, oldest first, that have left the window.
func (m *Memory) recent(times []time.Time, now time.Time) []time.Time {
	for len(times) > 0 && !times[0].Add(m.window).After(now) {
		times = times[1:]
	}
	return times
}
