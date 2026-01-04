package credentials

import (
	"context"
	"path/filepath"
	"testing"
)

func TestFileStore_RoundTrip(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	s := FileStore{Path: filepath.Join(dir, "credentials.json")}

	if _, err := s.Get(context.Background(), "k"); err == nil {
		t.Fatalf("expected missing key to error")
	}

	if err := s.Set(context.Background(), "k", "v"); err != nil {
		t.Fatalf("Set: %v", err)
	}
	got, err := s.Get(context.Background(), "k")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got != "v" {
		t.Fatalf("expected value %q, got %q", "v", got)
	}

	if err := s.Delete(context.Background(), "k"); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := s.Get(context.Background(), "k"); err == nil {
		t.Fatalf("expected deleted key to error")
	}
}

