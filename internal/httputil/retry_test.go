package httputil

import (
	"context"
	"errors"
	"io"
	"math/rand"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestParseRetryAfter_IntegerSeconds(t *testing.T) {
	t.Parallel()
	now := time.Unix(1_700_000_000, 0)
	d, ok := ParseRetryAfter("5", now)
	if !ok {
		t.Fatalf("ParseRetryAfter: expected ok=true for integer seconds")
	}
	if d != 5*time.Second {
		t.Fatalf("ParseRetryAfter: want 5s, got %v", d)
	}
}

func TestParseRetryAfter_HTTPDate(t *testing.T) {
	t.Parallel()
	now := time.Unix(1_700_000_000, 0).UTC()
	future := now.Add(30 * time.Second)
	d, ok := ParseRetryAfter(future.Format(http.TimeFormat), now)
	if !ok {
		t.Fatalf("ParseRetryAfter: expected ok=true for HTTP date")
	}
	if d <= 0 {
		t.Fatalf("ParseRetryAfter: want positive duration, got %v", d)
	}
}

func TestParseRetryAfter_PastDate(t *testing.T) {
	t.Parallel()
	now := time.Unix(1_700_000_000, 0).UTC()
	past := now.Add(-30 * time.Second)
	d, ok := ParseRetryAfter(past.Format(http.TimeFormat), now)
	if !ok {
		t.Fatalf("ParseRetryAfter: expected ok=true (past dates clamp to 0, not failure)")
	}
	if d != 0 {
		t.Fatalf("ParseRetryAfter: want clamped 0, got %v", d)
	}
}

func TestParseRetryAfter_GarbageOrEmpty(t *testing.T) {
	t.Parallel()
	now := time.Unix(1_700_000_000, 0)

	tests := []string{"", "abc", "-3", "  "}
	for _, in := range tests {
		in := in
		t.Run("input="+in, func(t *testing.T) {
			t.Parallel()
			d, ok := ParseRetryAfter(in, now)
			if ok {
				t.Fatalf("ParseRetryAfter(%q): expected ok=false, got ok=true (d=%v)", in, d)
			}
			if d != 0 {
				t.Fatalf("ParseRetryAfter(%q): expected d=0, got %v", in, d)
			}
		})
	}
}

// makeBody returns a non-nil ReadCloser the retry loop can drain/close on
// each attempt.
func makeBody(s string) io.ReadCloser {
	return io.NopCloser(strings.NewReader(s))
}

func TestRetryTransport_RetryAfterInt(t *testing.T) {
	t.Parallel()

	var calls int32
	base := roundTripperFunc(func(r *http.Request) (*http.Response, error) {
		n := atomic.AddInt32(&calls, 1)
		if n == 1 {
			h := make(http.Header)
			h.Set("Retry-After", "1")
			return &http.Response{StatusCode: 429, Header: h, Body: makeBody("rate limited"), Request: r}, nil
		}
		return &http.Response{StatusCode: 200, Header: make(http.Header), Body: makeBody("ok"), Request: r}, nil
	})

	rt := &RetryTransport{
		Base: base,
		Opts: RetryOptions{
			MaxRetries: 5,
			BaseDelay:  1 * time.Millisecond,
			MaxDelay:   10 * time.Millisecond,
			Rand:       rand.New(rand.NewSource(1)),
		},
	}

	req, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, "http://x.test/", nil)
	resp, err := rt.RoundTrip(req)
	if err != nil {
		t.Fatalf("RoundTrip: %v", err)
	}
	if resp.StatusCode != 200 {
		t.Fatalf("expected final 200, got %d", resp.StatusCode)
	}
	if got := atomic.LoadInt32(&calls); got != 2 {
		t.Fatalf("expected 2 base calls, got %d", got)
	}
}

func TestRetryTransport_RetryAfterHTTPDate(t *testing.T) {
	t.Parallel()

	var calls int32
	base := roundTripperFunc(func(r *http.Request) (*http.Response, error) {
		n := atomic.AddInt32(&calls, 1)
		if n == 1 {
			h := make(http.Header)
			h.Set("Retry-After", time.Now().UTC().Add(1*time.Millisecond).Format(http.TimeFormat))
			return &http.Response{StatusCode: 503, Header: h, Body: makeBody("svc unavail"), Request: r}, nil
		}
		return &http.Response{StatusCode: 200, Header: make(http.Header), Body: makeBody("ok"), Request: r}, nil
	})

	rt := &RetryTransport{
		Base: base,
		Opts: RetryOptions{
			MaxRetries: 5,
			BaseDelay:  1 * time.Millisecond,
			MaxDelay:   100 * time.Millisecond,
			Rand:       rand.New(rand.NewSource(1)),
		},
	}

	req, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, "http://x.test/", nil)
	resp, err := rt.RoundTrip(req)
	if err != nil {
		t.Fatalf("RoundTrip: %v", err)
	}
	if resp.StatusCode != 200 {
		t.Fatalf("expected final 200, got %d", resp.StatusCode)
	}
	if got := atomic.LoadInt32(&calls); got != 2 {
		t.Fatalf("expected 2 base calls, got %d", got)
	}
}

func TestRetryTransport_FullJitter(t *testing.T) {
	t.Parallel()

	base := 1 * time.Millisecond
	cap := 10 * time.Millisecond
	rng := rand.New(rand.NewSource(42))

	for attempt := 0; attempt < 10; attempt++ {
		got := FullJitter(base, cap, attempt, rng)
		if got < 0 {
			t.Fatalf("FullJitter attempt=%d: negative duration %v", attempt, got)
		}
		if got > cap {
			t.Fatalf("FullJitter attempt=%d: %v exceeds cap %v", attempt, got, cap)
		}
		if got > 60*time.Second {
			t.Fatalf("FullJitter attempt=%d: %v exceeds absolute 60s ceiling", attempt, got)
		}
	}
}

func TestRetryTransport_MethodGating(t *testing.T) {
	t.Parallel()

	for _, method := range []string{http.MethodGet, http.MethodHead, http.MethodOptions} {
		method := method
		t.Run(method, func(t *testing.T) {
			t.Parallel()
			var calls int32
			base := roundTripperFunc(func(r *http.Request) (*http.Response, error) {
				n := atomic.AddInt32(&calls, 1)
				if n == 1 {
					return &http.Response{StatusCode: 503, Header: make(http.Header), Body: makeBody("e"), Request: r}, nil
				}
				return &http.Response{StatusCode: 200, Header: make(http.Header), Body: makeBody("ok"), Request: r}, nil
			})
			rt := &RetryTransport{
				Base: base,
				Opts: RetryOptions{
					MaxRetries: 3,
					BaseDelay:  1 * time.Millisecond,
					MaxDelay:   5 * time.Millisecond,
					Rand:       rand.New(rand.NewSource(1)),
				},
			}
			req, _ := http.NewRequestWithContext(context.Background(), method, "http://x.test/", nil)
			resp, err := rt.RoundTrip(req)
			if err != nil {
				t.Fatalf("%s: RoundTrip: %v", method, err)
			}
			if resp.StatusCode != 200 {
				t.Fatalf("%s: expected retry to succeed, got %d", method, resp.StatusCode)
			}
			if got := atomic.LoadInt32(&calls); got < 2 {
				t.Fatalf("%s: expected at least 2 base calls (one retry), got %d", method, got)
			}
		})
	}
}

func TestRetryTransport_POSTNoRetry(t *testing.T) {
	t.Parallel()

	var calls int32
	base := roundTripperFunc(func(r *http.Request) (*http.Response, error) {
		atomic.AddInt32(&calls, 1)
		return &http.Response{StatusCode: 429, Header: make(http.Header), Body: makeBody("limited"), Request: r}, nil
	})
	rt := &RetryTransport{
		Base: base,
		Opts: RetryOptions{
			MaxRetries: 5,
			BaseDelay:  1 * time.Millisecond,
			MaxDelay:   5 * time.Millisecond,
			Rand:       rand.New(rand.NewSource(1)),
		},
	}
	req, _ := http.NewRequestWithContext(context.Background(), http.MethodPost, "http://x.test/", strings.NewReader(""))
	resp, err := rt.RoundTrip(req)
	if err != nil {
		t.Fatalf("RoundTrip: %v", err)
	}
	if resp.StatusCode != 429 {
		t.Fatalf("POST: expected pass-through 429, got %d", resp.StatusCode)
	}
	if got := atomic.LoadInt32(&calls); got != 1 {
		t.Fatalf("POST: expected exactly 1 base call (no retry), got %d", got)
	}
}

func TestRetryTransport_PUTPATCHDELETENoRetry(t *testing.T) {
	t.Parallel()

	for _, method := range []string{http.MethodPut, http.MethodPatch, http.MethodDelete} {
		method := method
		t.Run(method, func(t *testing.T) {
			t.Parallel()
			var calls int32
			base := roundTripperFunc(func(r *http.Request) (*http.Response, error) {
				atomic.AddInt32(&calls, 1)
				return &http.Response{StatusCode: 503, Header: make(http.Header), Body: makeBody("e"), Request: r}, nil
			})
			rt := &RetryTransport{
				Base: base,
				Opts: RetryOptions{
					MaxRetries: 5,
					BaseDelay:  1 * time.Millisecond,
					MaxDelay:   5 * time.Millisecond,
					Rand:       rand.New(rand.NewSource(1)),
				},
			}
			req, _ := http.NewRequestWithContext(context.Background(), method, "http://x.test/", strings.NewReader(""))
			if _, err := rt.RoundTrip(req); err != nil {
				t.Fatalf("%s: RoundTrip: %v", method, err)
			}
			if got := atomic.LoadInt32(&calls); got != 1 {
				t.Fatalf("%s: expected exactly 1 base call, got %d", method, got)
			}
		})
	}
}

func TestRetryTransport_MaxAttempts(t *testing.T) {
	t.Parallel()

	var calls int32
	base := roundTripperFunc(func(r *http.Request) (*http.Response, error) {
		atomic.AddInt32(&calls, 1)
		return &http.Response{StatusCode: 503, Header: make(http.Header), Body: makeBody("svc"), Request: r}, nil
	})
	rt := &RetryTransport{
		Base: base,
		Opts: RetryOptions{
			MaxRetries: 5,
			BaseDelay:  1 * time.Millisecond,
			MaxDelay:   2 * time.Millisecond,
			Rand:       rand.New(rand.NewSource(1)),
		},
	}
	req, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, "http://x.test/", nil)
	resp, err := rt.RoundTrip(req)
	if err != nil {
		t.Fatalf("RoundTrip: %v", err)
	}
	if resp.StatusCode != 503 {
		t.Fatalf("expected final 503, got %d", resp.StatusCode)
	}
	if got := atomic.LoadInt32(&calls); got != 6 {
		t.Fatalf("expected exactly 6 base calls (1 initial + 5 retries), got %d", got)
	}
}

func TestRetryTransport_NetworkErrorIdempotent(t *testing.T) {
	t.Parallel()

	var calls int32
	wantErr := errors.New("connection reset")
	base := roundTripperFunc(func(r *http.Request) (*http.Response, error) {
		n := atomic.AddInt32(&calls, 1)
		if n == 1 {
			return nil, wantErr
		}
		return &http.Response{StatusCode: 200, Header: make(http.Header), Body: makeBody("ok"), Request: r}, nil
	})
	rt := &RetryTransport{
		Base: base,
		Opts: RetryOptions{
			MaxRetries: 3,
			BaseDelay:  1 * time.Millisecond,
			MaxDelay:   5 * time.Millisecond,
			Rand:       rand.New(rand.NewSource(1)),
		},
	}
	req, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, "http://x.test/", nil)
	resp, err := rt.RoundTrip(req)
	if err != nil {
		t.Fatalf("RoundTrip: %v", err)
	}
	if resp.StatusCode != 200 {
		t.Fatalf("expected retry success, got %d", resp.StatusCode)
	}
	if got := atomic.LoadInt32(&calls); got < 2 {
		t.Fatalf("expected at least 2 base calls, got %d", got)
	}
}

func TestRetryTransport_ContextCancel(t *testing.T) {
	t.Parallel()

	base := roundTripperFunc(func(r *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 503, Header: make(http.Header), Body: makeBody("svc"), Request: r}, nil
	})
	rt := &RetryTransport{
		Base: base,
		Opts: RetryOptions{
			MaxRetries: 5,
			BaseDelay:  500 * time.Millisecond,
			MaxDelay:   2 * time.Second,
			Rand:       rand.New(rand.NewSource(1)),
		},
	}

	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(20 * time.Millisecond)
		cancel()
	}()
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, "http://x.test/", nil)
	_, err := rt.RoundTrip(req)
	if err == nil {
		t.Fatalf("expected cancellation error, got nil")
	}
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected errors.Is(err, context.Canceled), got %v", err)
	}
}
