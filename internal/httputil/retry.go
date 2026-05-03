package httputil

import (
	"io"
	"math"
	"math/rand"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Backoff defaults per STAB-02 / 01-CONTEXT.md decision.
//
// DefaultMaxRetries is the maximum number of retry attempts after the
// initial request. With the default value, RetryTransport makes up to 6
// total attempts (1 initial + 5 retries).
//
// DefaultBaseDelay is the base for the full-jitter backoff formula.
//
// DefaultMaxDelay caps both the per-attempt jitter and any honored
// Retry-After delay.
const (
	DefaultMaxRetries               = 5
	DefaultBaseDelay  time.Duration = 500 * time.Millisecond
	DefaultMaxDelay   time.Duration = 60 * time.Second
)

// retryableMethods defines the set of HTTP methods whose failures are safe to
// retry: only idempotent reads. POST/PUT/PATCH/DELETE are deliberately
// excluded — see STAB-03.
var retryableMethods = map[string]bool{
	http.MethodGet:     true,
	http.MethodHead:    true,
	http.MethodOptions: true,
}

// retryableStatuses defines which HTTP response status codes trigger a retry
// attempt for retryable methods.
var retryableStatuses = map[int]bool{
	http.StatusTooManyRequests:     true, // 429
	http.StatusInternalServerError: true, // 500
	http.StatusBadGateway:          true, // 502
	http.StatusServiceUnavailable:  true, // 503
	http.StatusGatewayTimeout:      true, // 504
}

// Package-level seeded RNG used for jitter when the caller does not inject
// a *rand.Rand via RetryOptions.Rand. Guarded by defaultRandMu because
// math/rand.Rand is not goroutine-safe.
var (
	defaultRandMu sync.Mutex
	defaultRand   = rand.New(rand.NewSource(time.Now().UnixNano()))
)

// RetryOptions configures RetryTransport behavior. Zero-value fields fall
// back to the Default* constants documented above.
type RetryOptions struct {
	// MaxRetries is the maximum number of retry attempts after the initial
	// request. Total attempts = MaxRetries + 1.
	MaxRetries int
	// BaseDelay is the base for full-jitter exponential backoff.
	BaseDelay time.Duration
	// MaxDelay caps both the computed jitter and any Retry-After delay.
	MaxDelay time.Duration
	// Now is an injectable clock used when parsing HTTP-date Retry-After
	// values. Nil → time.Now.
	Now func() time.Time
	// Rand is an injectable RNG for deterministic jitter in tests. Nil →
	// the package-level seeded RNG.
	Rand *rand.Rand
}

// RetryTransport wraps Base, retrying GET/HEAD/OPTIONS on 429/5xx with
// full-jitter exponential backoff. POST/PUT/PATCH/DELETE pass through
// unchanged — non-idempotent failures must surface immediately so callers
// can decide what to do (STAB-03).
//
// Retry-After is honored when present (integer-seconds first, then
// HTTP-date); it overrides the computed jitter only when larger, and is
// always clamped to MaxDelay.
//
// Context cancellation interrupts any pending sleep and surfaces ctx.Err().
type RetryTransport struct {
	Base http.RoundTripper
	Opts RetryOptions
}

// RoundTrip implements http.RoundTripper.
func (t *RetryTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	base := t.Base
	if base == nil {
		base = http.DefaultTransport
	}
	if !retryableMethods[req.Method] {
		return base.RoundTrip(req)
	}
	// Defensive: a request with a Body but no GetBody cannot be safely
	// replayed across retries — the second attempt would send an empty
	// body. Surface the first response without retrying. Today only
	// GET/HEAD/OPTIONS pass the method gate (and they rarely carry
	// bodies); this guard protects forward-looking callers.
	if req.Body != nil && req.GetBody == nil {
		return base.RoundTrip(req)
	}

	maxRetries := t.Opts.MaxRetries
	if maxRetries <= 0 {
		maxRetries = DefaultMaxRetries
	}
	baseDelay := t.Opts.BaseDelay
	if baseDelay <= 0 {
		baseDelay = DefaultBaseDelay
	}
	maxDelay := t.Opts.MaxDelay
	if maxDelay <= 0 {
		maxDelay = DefaultMaxDelay
	}
	now := t.Opts.Now
	if now == nil {
		now = time.Now
	}

	var (
		resp *http.Response
		err  error
	)
	for attempt := 0; attempt <= maxRetries; attempt++ {
		resp, err = base.RoundTrip(req)
		if err == nil && !retryableStatuses[resp.StatusCode] {
			return resp, nil
		}
		if attempt == maxRetries {
			// Last attempt — surface as-is so the caller sees the
			// final upstream response or transport error.
			return resp, err
		}

		sleep := FullJitter(baseDelay, maxDelay, attempt, t.Opts.Rand)
		if resp != nil {
			if d, ok := ParseRetryAfter(resp.Header.Get("Retry-After"), now()); ok {
				if d > sleep {
					sleep = d
				}
				if sleep > maxDelay {
					sleep = maxDelay
				}
			}
			// Drain + close to release the underlying connection
			// before the next attempt.
			_, _ = io.Copy(io.Discard, resp.Body)
			_ = resp.Body.Close()
		}

		timer := time.NewTimer(sleep)
		select {
		case <-req.Context().Done():
			timer.Stop()
			return nil, req.Context().Err()
		case <-timer.C:
		}
	}
	return resp, err
}

// ParseRetryAfter parses an HTTP Retry-After header value (RFC 7231 §7.1.3).
// It supports both delay-seconds (non-negative integer) and HTTP-date forms
// (RFC 1123 / RFC 1123Z / ANSIC, via http.ParseTime).
//
// Past dates clamp to 0 with ok=true. Empty, whitespace-only, negative
// integers, and unparseable values return (0, false).
func ParseRetryAfter(h string, now time.Time) (time.Duration, bool) {
	h = strings.TrimSpace(h)
	if h == "" {
		return 0, false
	}
	if n, err := strconv.Atoi(h); err == nil && n >= 0 {
		return time.Duration(n) * time.Second, true
	}
	if t, err := http.ParseTime(h); err == nil {
		d := t.Sub(now)
		if d < 0 {
			d = 0
		}
		return d, true
	}
	return 0, false
}

// FullJitter implements the AWS Architecture Blog "Exponential Backoff and
// Jitter" formula:
//
//	sleep = random(0, min(cap, base * 2^attempt))
//
// attempt is 0-indexed (the first retry uses attempt=0). When rng is nil,
// FullJitter uses a package-level seeded *rand.Rand.
func FullJitter(base, cap time.Duration, attempt int, rng *rand.Rand) time.Duration {
	expo := time.Duration(float64(base) * math.Pow(2, float64(attempt)))
	if expo > cap {
		expo = cap
	}
	if expo <= 0 {
		return 0
	}
	if rng == nil {
		defaultRandMu.Lock()
		defer defaultRandMu.Unlock()
		return time.Duration(defaultRand.Int63n(int64(expo) + 1))
	}
	return time.Duration(rng.Int63n(int64(expo) + 1))
}
