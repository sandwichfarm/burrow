package httputil

import (
	"context"
	"net/http"
	"net/url"
	"sync/atomic"
	"testing"
	"time"
)

// fakeClock is a monotonic clock seam used by token-bucket tests. Calling
// Advance simulates the passage of wall time without actually sleeping.
type fakeClock struct {
	now time.Time
}

func (c *fakeClock) Now() time.Time { return c.now }

func (c *fakeClock) Advance(d time.Duration) { c.now = c.now.Add(d) }

func TestTokenBucket_ConsumeAndRefill(t *testing.T) {
	t.Parallel()

	clk := &fakeClock{now: time.Unix(1_700_000_000, 0)}
	b := NewTokenBucket(10, 2, clk.Now) // rate=10/s, burst=2

	ctx := context.Background()
	if err := b.Wait(ctx); err != nil {
		t.Fatalf("first Wait: unexpected error: %v", err)
	}
	if err := b.Wait(ctx); err != nil {
		t.Fatalf("second Wait: unexpected error: %v", err)
	}

	// Bucket should now be empty. Advance the clock by 100ms (1 token at 10/s).
	clk.Advance(100 * time.Millisecond)
	if err := b.Wait(ctx); err != nil {
		t.Fatalf("third Wait after refill: unexpected error: %v", err)
	}
}

func TestTokenBucket_ContextCancellation(t *testing.T) {
	t.Parallel()

	// Burn the burst so the next Wait must block waiting for a refill.
	clk := &fakeClock{now: time.Unix(1_700_000_000, 0)}
	b := NewTokenBucket(0.1, 1, clk.Now) // 1 token / 10s
	if err := b.Wait(context.Background()); err != nil {
		t.Fatalf("priming Wait: unexpected error: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(20 * time.Millisecond)
		cancel()
	}()

	err := b.Wait(ctx)
	if err == nil {
		t.Fatalf("Wait should have surfaced ctx.Err, got nil")
	}
}

func TestRateLimit_EnvOverride(t *testing.T) {
	t.Parallel()

	rateTests := []struct {
		name string
		env  func(string) string
		want float64
	}{
		{
			name: "default when nil",
			env:  nil,
			want: DefaultRate,
		},
		{
			name: "default when empty",
			env:  func(string) string { return "" },
			want: DefaultRate,
		},
		{
			name: "explicit float",
			env: func(k string) string {
				if k == "BURROW_RATE_LIMIT" {
					return "3.5"
				}
				return ""
			},
			want: 3.5,
		},
		{
			name: "zero falls back to default",
			env: func(k string) string {
				if k == "BURROW_RATE_LIMIT" {
					return "0"
				}
				return ""
			},
			want: DefaultRate,
		},
		{
			name: "garbage falls back to default",
			env: func(k string) string {
				if k == "BURROW_RATE_LIMIT" {
					return "abc"
				}
				return ""
			},
			want: DefaultRate,
		},
	}

	for _, tt := range rateTests {
		tt := tt
		t.Run("rate/"+tt.name, func(t *testing.T) {
			t.Parallel()
			got := EnvRate(tt.env)
			if got != tt.want {
				t.Fatalf("EnvRate: want %v, got %v", tt.want, got)
			}
		})
	}

	burstTests := []struct {
		name string
		env  func(string) string
		want int
	}{
		{
			name: "default when nil",
			env:  nil,
			want: DefaultBurst,
		},
		{
			name: "explicit int",
			env: func(k string) string {
				if k == "BURROW_RATE_BURST" {
					return "20"
				}
				return ""
			},
			want: 20,
		},
		{
			name: "zero falls back to default",
			env: func(k string) string {
				if k == "BURROW_RATE_BURST" {
					return "0"
				}
				return ""
			},
			want: DefaultBurst,
		},
		{
			name: "garbage falls back to default",
			env: func(k string) string {
				if k == "BURROW_RATE_BURST" {
					return "abc"
				}
				return ""
			},
			want: DefaultBurst,
		},
	}

	for _, tt := range burstTests {
		tt := tt
		t.Run("burst/"+tt.name, func(t *testing.T) {
			t.Parallel()
			got := EnvBurst(tt.env)
			if got != tt.want {
				t.Fatalf("EnvBurst: want %d, got %d", tt.want, got)
			}
		})
	}
}

// roundTripperFunc is a per-package test helper mirroring the pattern in
// internal/burrow/http_mock_test.go and internal/bunny/client_test.go.
type roundTripperFunc func(*http.Request) (*http.Response, error)

func (f roundTripperFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestRateLimitedTransport_PerHost(t *testing.T) {
	t.Parallel()

	clk := &fakeClock{now: time.Unix(1_700_000_000, 0)}

	var aCount, bCount int32
	base := roundTripperFunc(func(r *http.Request) (*http.Response, error) {
		switch r.URL.Host {
		case "a.test":
			atomic.AddInt32(&aCount, 1)
		case "b.test":
			atomic.AddInt32(&bCount, 1)
		}
		return &http.Response{StatusCode: 200, Body: http.NoBody, Request: r}, nil
	})

	rt := &RateLimitedTransport{
		Base:  base,
		Rate:  1, // 1/sec — host A's bucket should be empty after 1 request
		Burst: 1,
		Now:   clk.Now,
	}

	mustReq := func(rawURL string) *http.Request {
		u, err := url.Parse(rawURL)
		if err != nil {
			t.Fatalf("parse: %v", err)
		}
		req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, u.String(), nil)
		if err != nil {
			t.Fatalf("NewRequest: %v", err)
		}
		return req
	}

	// First request to host A consumes A's burst.
	if _, err := rt.RoundTrip(mustReq("http://a.test/x")); err != nil {
		t.Fatalf("A first: %v", err)
	}
	// Request to host B must not be throttled by A's bucket; should consume
	// its OWN burst immediately (no advance needed).
	start := time.Now()
	if _, err := rt.RoundTrip(mustReq("http://b.test/x")); err != nil {
		t.Fatalf("B first: %v", err)
	}
	if elapsed := time.Since(start); elapsed > 50*time.Millisecond {
		t.Fatalf("host B was throttled by host A's bucket (elapsed=%v)", elapsed)
	}

	if got := atomic.LoadInt32(&aCount); got != 1 {
		t.Fatalf("host A: expected 1 call, got %d", got)
	}
	if got := atomic.LoadInt32(&bCount); got != 1 {
		t.Fatalf("host B: expected 1 call, got %d", got)
	}
}
