package httputil

import (
	"context"
	"net/http"
	"sync/atomic"
	"testing"
)

func TestNewTransport_Composed(t *testing.T) {
	t.Parallel()

	var calls int32
	base := roundTripperFunc(func(r *http.Request) (*http.Response, error) {
		atomic.AddInt32(&calls, 1)
		return &http.Response{StatusCode: 200, Body: http.NoBody, Header: make(http.Header), Request: r}, nil
	})

	rt := NewTransport(Options{
		Base: base,
		Rate: RateLimitOptions{Rate: 1000, Burst: 1000},
	})
	if rt == nil {
		t.Fatalf("NewTransport returned nil")
	}

	req, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, "http://x.test/", nil)
	resp, err := rt.RoundTrip(req)
	if err != nil {
		t.Fatalf("RoundTrip: %v", err)
	}
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	if got := atomic.LoadInt32(&calls); got != 1 {
		t.Fatalf("expected exactly 1 base call, got %d", got)
	}
}
