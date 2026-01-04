package config

import (
	"testing"
)

func TestManager_LoadMissingReturnsDefault(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	m := Manager{Dir: dir}
	cfg, err := m.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.BaseURL != Default().BaseURL {
		t.Fatalf("expected default base_url %q, got %q", Default().BaseURL, cfg.BaseURL)
	}
}

func TestManager_SaveThenLoad(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	m := Manager{Dir: dir}
	if err := m.Save(Config{BaseURL: "http://example.test"}); err != nil {
		t.Fatalf("Save: %v", err)
	}
	cfg, err := m.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.BaseURL != "http://example.test" {
		t.Fatalf("expected base_url, got %q", cfg.BaseURL)
	}
}

