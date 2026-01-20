package limiter

import (
	"sync"
	"time"
)

type TokenBucket struct {
	capacity    int
	tokens      int
	rate        int
	last        time.Time
	mu          sync.Mutex
	initialized bool
}

func NewTokenBucket(capacity, rate int) *TokenBucket {
	return &TokenBucket{
		capacity:    capacity,
		tokens:      capacity,
		rate:        rate,
		last:        time.Now(),
		initialized: false,
	}
}

func (tb *TokenBucket) Allow() bool {
	tb.mu.Lock()
	defer tb.mu.Unlock()

	now := time.Now()

	// Initialize last time on first request
	if !tb.initialized {
		tb.last = now
		tb.initialized = true
		return true // First request always allowed
	}

	elapsed := now.Sub(tb.last).Seconds()
	tb.last = now

	// Refill tokens
	tb.tokens += int(elapsed * float64(tb.rate))
	if tb.tokens > tb.capacity {
		tb.tokens = tb.capacity
	}

	// Consume token if available
	if tb.tokens > 0 {
		tb.tokens--
		return true
	}

	return false
}
