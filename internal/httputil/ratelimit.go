package httputil

import (
	"context"
	"math"
	"net/http"
	"os"
	"strconv"
	"sync"
	"time"
)

// Defaults are conservative; Bunny.net's published rate limits are LOW
// confidence (official docs returned 404 during research). Override via env
// vars BURROW_RATE_LIMIT and BURROW_RATE_BURST.
const (
	// DefaultRate is the per-host steady-state rate in requests per second.
	DefaultRate float64 = 5.0
	// DefaultBurst is the per-host token bucket capacity.
	DefaultBurst int = 10
)

// EnvRate returns the per-host rate from BURROW_RATE_LIMIT (req/sec, float),
// falling back to DefaultRate on unset / invalid / non-positive values.
//
// A nil env defaults to os.Getenv. BURROW_RATE_LIMIT="0" is treated as
// invalid (per CONTEXT decision) and falls back to the default.
func EnvRate(env func(string) string) float64 {
	if env == nil {
		env = os.Getenv
	}
	if v := env("BURROW_RATE_LIMIT"); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil && f > 0 {
			return f
		}
	}
	return DefaultRate
}

// EnvBurst returns the bucket capacity from BURROW_RATE_BURST (int),
// falling back to DefaultBurst on unset / invalid / <1 values.
//
// A nil env defaults to os.Getenv.
func EnvBurst(env func(string) string) int {
	if env == nil {
		env = os.Getenv
	}
	if v := env("BURROW_RATE_BURST"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 1 {
			return n
		}
	}
	return DefaultBurst
}

// TokenBucket is a process-local token bucket. RateLimitedTransport keeps one
// per host. Goroutine-safe: all state mutations are guarded by mu.
//
// The bucket never shrinks the per-host map; this is acceptable because burrow
// is a short-lived CLI process and the host count per invocation is small.
type TokenBucket struct {
	mu     sync.Mutex
	rate   float64
	burst  float64
	tokens float64
	last   time.Time
	now    func() time.Time
}

// NewTokenBucket constructs a bucket with the given steady-state rate
// (tokens/sec) and burst capacity. If now is nil, time.Now is used.
//
// The bucket starts full (tokens == burst).
func NewTokenBucket(rate, burst float64, now func() time.Time) *TokenBucket {
	if now == nil {
		now = time.Now
	}
	return &TokenBucket{
		rate:   rate,
		burst:  burst,
		tokens: burst,
		last:   now(),
		now:    now,
	}
}

// Wait blocks until a token is available, then consumes it and returns nil.
// If ctx is cancelled before a token is available, Wait returns ctx.Err().
//
// Refill formula: tokens += elapsed_seconds * rate, clamped to burst.
func (b *TokenBucket) Wait(ctx context.Context) error {
	b.mu.Lock()
	now := b.now()
	elapsed := now.Sub(b.last).Seconds()
	if elapsed > 0 {
		b.tokens = math.Min(b.burst, b.tokens+elapsed*b.rate)
		b.last = now
	}
	if b.tokens >= 1 {
		b.tokens--
		b.mu.Unlock()
		return nil
	}
	needed := 1 - b.tokens
	waitFor := time.Duration((needed / b.rate) * float64(time.Second))
	b.mu.Unlock()

	t := time.NewTimer(waitFor)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		// We waited exactly long enough to earn one token; consume it now.
		// tokens stays at 0 and last advances to the wake time.
		b.mu.Lock()
		b.last = b.now()
		// tokens = 0: the just-earned token is consumed by this Wait.
		b.mu.Unlock()
		return nil
	}
}

// RateLimitOptions configures the rate-limit layer of a composed Transport.
// See NewTransport in transport.go.
type RateLimitOptions struct {
	Rate  float64
	Burst int
	Now   func() time.Time // injectable for tests; nil → time.Now
}

// RateLimitedTransport applies per-host token-bucket throttling before
// delegating to Base. If Base is nil, http.DefaultTransport is used.
//
// Rate (req/sec) and Burst (capacity) configure each per-host bucket; if Rate
// <= 0 it falls back to DefaultRate, and if Burst <= 0 it falls back to
// DefaultBurst. Now is an injectable clock for deterministic tests; nil ->
// time.Now.
//
// Per-host buckets are created lazily on first use and never evicted (the CLI
// is short-lived; host count per invocation is small).
type RateLimitedTransport struct {
	Base  http.RoundTripper
	Rate  float64
	Burst int
	Now   func() time.Time

	mu      sync.Mutex
	buckets map[string]*TokenBucket
}

// limiterFor returns the per-host bucket, constructing it on first use.
func (t *RateLimitedTransport) limiterFor(host string) *TokenBucket {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.buckets == nil {
		t.buckets = map[string]*TokenBucket{}
	}
	if b, ok := t.buckets[host]; ok {
		return b
	}
	rate := t.Rate
	if rate <= 0 {
		rate = DefaultRate
	}
	burst := t.Burst
	if burst <= 0 {
		burst = DefaultBurst
	}
	b := NewTokenBucket(rate, float64(burst), t.Now)
	t.buckets[host] = b
	return b
}

// RoundTrip blocks on the per-host bucket for req.URL.Host, then delegates
// to Base. Returns ctx.Err() if the wait is cancelled.
func (t *RateLimitedTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	bucket := t.limiterFor(req.URL.Host)
	if err := bucket.Wait(req.Context()); err != nil {
		return nil, err
	}
	base := t.Base
	if base == nil {
		base = http.DefaultTransport
	}
	return base.RoundTrip(req)
}
