package burrow

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestProbeBaseURLs_NoAuthHeader(t *testing.T) {
	t.Parallel()
	var seenAuth atomic.Bool
	rt := roundTripperFunc(func(req *http.Request) (*http.Response, error) {
		if req.Header.Get("AccessKey") != "" || req.Header.Get("Authorization") != "" {
			seenAuth.Store(true)
		}
		return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(""))}, nil
	})
	cli := &http.Client{Transport: rt}
	results := probeBaseURLs(context.Background(), cli, []string{
		"https://api.bunny.net",
		"https://video.bunnycdn.com",
		"https://storage.bunnycdn.com",
	})
	if len(results) != 3 {
		t.Fatalf("expected 3 results; got %d", len(results))
	}
	if seenAuth.Load() {
		t.Fatal("expected NO AccessKey or Authorization header on any probe")
	}
	for i, r := range results {
		if !r.OK() {
			t.Fatalf("result[%d] not OK: status=%d err=%v", i, r.Status, r.Err)
		}
	}
}

func TestProbeBaseURLs_MixedResponses(t *testing.T) {
	t.Parallel()
	rt := roundTripperFunc(func(req *http.Request) (*http.Response, error) {
		switch req.URL.Host {
		case "api.bunny.net":
			return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(""))}, nil
		case "video.bunnycdn.com":
			return &http.Response{StatusCode: 503, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(""))}, nil
		case "storage.bunnycdn.com":
			return nil, errors.New("simulated network error")
		default:
			return &http.Response{StatusCode: 404, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(""))}, nil
		}
	})
	cli := &http.Client{Transport: rt}
	results := probeBaseURLs(context.Background(), cli, []string{
		"https://api.bunny.net",
		"https://video.bunnycdn.com",
		"https://storage.bunnycdn.com",
	})
	if !results[0].OK() {
		t.Fatalf("expected api.bunny.net OK, got status=%d err=%v", results[0].Status, results[0].Err)
	}
	if results[1].OK() {
		t.Fatalf("expected video (503) NOT OK")
	}
	if results[2].OK() {
		t.Fatalf("expected storage (network err) NOT OK")
	}
	if results[2].Err == nil {
		t.Fatalf("expected storage probe to surface error")
	}
}

func TestProbeBaseURLs_BoundedConcurrency(t *testing.T) {
	t.Parallel()
	var inFlight, peakInFlight atomic.Int64
	rt := roundTripperFunc(func(req *http.Request) (*http.Response, error) {
		cur := inFlight.Add(1)
		for {
			peak := peakInFlight.Load()
			if cur <= peak || peakInFlight.CompareAndSwap(peak, cur) {
				break
			}
		}
		// Hold briefly to give other goroutines a chance to overlap.
		time.Sleep(50 * time.Millisecond)
		inFlight.Add(-1)
		return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(""))}, nil
	})
	cli := &http.Client{Transport: rt}

	// 10 URLs, cap is 4 → expect peak <= 4.
	urls := make([]string, 10)
	for i := range urls {
		urls[i] = "https://example.test/probe"
	}
	_ = probeBaseURLs(context.Background(), cli, urls)
	if peakInFlight.Load() > probeMaxInFlight {
		t.Fatalf("expected peak in-flight <= %d, got %d", probeMaxInFlight, peakInFlight.Load())
	}
	// Sanity: ensure goroutines actually overlapped (peak >= 2 means at least 2 ran in parallel).
	if peakInFlight.Load() < 2 {
		t.Fatalf("expected peak in-flight >= 2 (some overlap); got %d — concurrency may not be working", peakInFlight.Load())
	}
}
