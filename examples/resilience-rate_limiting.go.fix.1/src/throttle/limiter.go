package throttle

import (
	"sync"
	"time"
)

type bucket struct {
	tokens int64
	last   time.Time
}

// Limiter is a per-key token bucket: it holds up to burst tokens and earns
// one more every interval. Each allowed call spends one token.
type Limiter struct {
	mu       sync.Mutex
	clock    Clock
	interval time.Duration
	burst    int64
	buckets  map[string]*bucket
}

// NewLimiter allows perSecond calls per second on average, with bursts of up
// to burst calls.
func NewLimiter(perSecond int, burst int64, clock Clock) *Limiter {
	return &Limiter{
		clock:    clock,
		interval: time.Second / time.Duration(perSecond),
		burst:    burst,
		buckets:  make(map[string]*bucket),
	}
}

// Allow spends a token for key. When none is left it reports how long the
// caller should wait before the next token is earned.
func (l *Limiter) Allow(key string) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.clock.Now()
	b, ok := l.buckets[key]
	if !ok {
		b = &bucket{tokens: l.burst, last: now}
		l.buckets[key] = b
	}

	gained := int64(now.Sub(b.last) / l.interval)
	b.tokens = min(l.burst, b.tokens+gained)
	b.last = now

	if b.tokens == 0 {
		return false, l.interval - now.Sub(b.last)
	}
	b.tokens--
	return true, 0
}
