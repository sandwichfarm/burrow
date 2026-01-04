package credentials

import (
	"context"
	"errors"
	"testing"
)

type memStore struct {
	m map[string]string
}

func (s *memStore) Name() string { return "mem" }
func (s *memStore) Get(ctx context.Context, key string) (string, error) {
	_ = ctx
	if s.m == nil {
		s.m = map[string]string{}
	}
	v := s.m[key]
	if v == "" {
		return "", ErrNotFound
	}
	return v, nil
}
func (s *memStore) Set(ctx context.Context, key, value string) error {
	_ = ctx
	if s.m == nil {
		s.m = map[string]string{}
	}
	s.m[key] = value
	return nil
}
func (s *memStore) Delete(ctx context.Context, key string) error {
	_ = ctx
	if s.m == nil {
		s.m = map[string]string{}
	}
	if _, ok := s.m[key]; !ok {
		return ErrNotFound
	}
	delete(s.m, key)
	return nil
}

func TestManager_ResolveAPIKey_EnvWins(t *testing.T) {
	t.Parallel()

	m := Manager{
		Store: &memStore{},
		Env: func(k string) string {
			if k == EnvAPIKey {
				return "k"
			}
			return ""
		},
	}
	res, err := m.ResolveAPIKey(context.Background())
	if err != nil {
		t.Fatalf("ResolveAPIKey: %v", err)
	}
	if res.Source != "env:"+EnvAPIKey {
		t.Fatalf("unexpected source: %q", res.Source)
	}
	if res.Value != "k" {
		t.Fatalf("unexpected value: %q", res.Value)
	}
}

func TestManager_ResolveAPIKey_StoreFallback(t *testing.T) {
	t.Parallel()

	s := &memStore{m: map[string]string{SecretName: "k"}}
	m := Manager{Store: s, Env: func(string) string { return "" }}

	res, err := m.ResolveAPIKey(context.Background())
	if err != nil {
		t.Fatalf("ResolveAPIKey: %v", err)
	}
	if res.Source != "mem" {
		t.Fatalf("unexpected source: %q", res.Source)
	}
}

func TestManager_ResolveAPIKey_NotFound(t *testing.T) {
	t.Parallel()

	m := Manager{Store: &memStore{}, Env: func(string) string { return "" }}
	_, err := m.ResolveAPIKey(context.Background())
	if err == nil {
		t.Fatalf("expected error")
	}
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected errors.Is(ErrNotFound), got %v", err)
	}
}

func TestManager_SetAndDeleteAPIKey(t *testing.T) {
	t.Parallel()

	s := &memStore{}
	m := Manager{Store: s, Env: func(string) string { return "" }}

	if err := m.SetAPIKey(context.Background(), " "); err == nil {
		t.Fatalf("expected empty key error")
	}
	if err := m.SetAPIKey(context.Background(), "k"); err != nil {
		t.Fatalf("SetAPIKey: %v", err)
	}
	if err := m.DeleteAPIKey(context.Background()); err != nil {
		t.Fatalf("DeleteAPIKey: %v", err)
	}
	if err := m.DeleteAPIKey(context.Background()); err != nil {
		t.Fatalf("DeleteAPIKey should be idempotent: %v", err)
	}
}

