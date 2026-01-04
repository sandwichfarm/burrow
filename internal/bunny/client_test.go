package bunny

import (
	"context"
	"net/http"
	"testing"
)

type doerFunc func(*http.Request) (*http.Response, error)

func (f doerFunc) Do(r *http.Request) (*http.Response, error) { return f(r) }

func TestNewClient_ValidatesBaseURL(t *testing.T) {
	t.Parallel()

	if _, err := NewClient("", "k", nil); err == nil {
		t.Fatalf("expected error for empty base URL")
	}
	if _, err := NewClient("api.bunny.net", "k", nil); err == nil {
		t.Fatalf("expected error for base URL missing scheme")
	}
	if _, err := NewClient("https://api.bunny.net", "k", nil); err == nil {
		t.Fatalf("expected error for nil http client")
	}
}

func TestClient_NewRequest(t *testing.T) {
	t.Parallel()

	c, err := NewClient("https://api.bunny.net", "k", doerFunc(func(r *http.Request) (*http.Response, error) { return nil, nil }))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	c.UserAgent = "burrow/test"

	req, err := c.NewRequest(context.Background(), http.MethodGet, "/pullzone", nil)
	if err != nil {
		t.Fatalf("NewRequest: %v", err)
	}
	if got := req.URL.String(); got != "https://api.bunny.net/pullzone" {
		t.Fatalf("unexpected URL: %q", got)
	}
	if got := req.Header.Get(AccessKeyHeader); got != "k" {
		t.Fatalf("expected AccessKey header, got %q", got)
	}
	if got := req.Header.Get("User-Agent"); got != "burrow/test" {
		t.Fatalf("expected User-Agent, got %q", got)
	}
	if got := req.Header.Get("Accept"); got == "" {
		t.Fatalf("expected Accept header to be set")
	}
}
