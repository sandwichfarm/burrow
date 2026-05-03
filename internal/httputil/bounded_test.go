package httputil

import (
	"bytes"
	"context"
	"errors"
	"io"
	"strings"
	"testing"
	"time"
)

// blockingReader blocks on Read until the context is cancelled. It implements
// the seam used by TestBoundedRead_ContextCancelled to assert that cancellation
// propagates out of BoundedRead.
type blockingReader struct {
	ctx context.Context
}

func (r blockingReader) Read(p []byte) (int, error) {
	<-r.ctx.Done()
	return 0, r.ctx.Err()
}

func TestBoundedRead_UnderCap(t *testing.T) {
	t.Parallel()

	body := strings.Repeat("a", 1024)
	got, err := BoundedRead(bytes.NewReader([]byte(body)), 4096)
	if err != nil {
		t.Fatalf("BoundedRead under cap: unexpected error: %v", err)
	}
	if string(got) != body {
		t.Fatalf("BoundedRead under cap: bytes mismatch (len got=%d want=%d)", len(got), len(body))
	}
}

func TestBoundedRead_AtCap(t *testing.T) {
	t.Parallel()

	const cap int64 = 100
	body := strings.Repeat("x", int(cap)+10)
	got, err := BoundedRead(bytes.NewReader([]byte(body)), cap)
	if err == nil {
		t.Fatalf("BoundedRead at cap: expected error, got nil")
	}
	if !errors.Is(err, ErrTruncated) {
		t.Fatalf("BoundedRead at cap: expected errors.Is(err, ErrTruncated), got %v", err)
	}
	if int64(len(got)) != cap {
		t.Fatalf("BoundedRead at cap: expected len(got)==cap (%d), got %d", cap, len(got))
	}
}

func TestBoundedRead_ZeroLength(t *testing.T) {
	t.Parallel()

	got, err := BoundedRead(bytes.NewReader(nil), 1024)
	if err != nil {
		t.Fatalf("BoundedRead zero-length: unexpected error: %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("BoundedRead zero-length: expected empty bytes, got len=%d", len(got))
	}
}

func TestBoundedRead_ContextCancelled(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(10 * time.Millisecond)
		cancel()
	}()

	r := blockingReader{ctx: ctx}
	_, err := BoundedRead(r, 1024)
	if err == nil {
		t.Fatalf("BoundedRead ctx-cancelled: expected error, got nil")
	}
	if !errors.Is(err, context.Canceled) && !errors.Is(err, io.EOF) {
		// Implementations may surface the ctx.Err directly or wrap it; either
		// is acceptable, but the error must propagate.
		t.Fatalf("BoundedRead ctx-cancelled: expected context.Canceled propagation, got %v", err)
	}
}

func TestMaxBodySize_DefaultAndEnvOverride(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		env  func(string) string
		want int64
	}{
		{
			name: "nil env returns default",
			env:  nil,
			want: DefaultMaxBodySize,
		},
		{
			name: "empty value returns default",
			env:  func(string) string { return "" },
			want: DefaultMaxBodySize,
		},
		{
			name: "explicit override",
			env: func(k string) string {
				if k == "BURROW_MAX_RESPONSE_SIZE" {
					return "5000"
				}
				return ""
			},
			want: 5000,
		},
		{
			name: "garbage value returns default",
			env: func(k string) string {
				if k == "BURROW_MAX_RESPONSE_SIZE" {
					return "garbage"
				}
				return ""
			},
			want: DefaultMaxBodySize,
		},
		{
			name: "zero returns default",
			env: func(k string) string {
				if k == "BURROW_MAX_RESPONSE_SIZE" {
					return "0"
				}
				return ""
			},
			want: DefaultMaxBodySize,
		},
		{
			name: "negative returns default",
			env: func(k string) string {
				if k == "BURROW_MAX_RESPONSE_SIZE" {
					return "-1"
				}
				return ""
			},
			want: DefaultMaxBodySize,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := MaxBodySize(tt.env)
			if got != tt.want {
				t.Fatalf("MaxBodySize: want %d, got %d", tt.want, got)
			}
		})
	}
}
