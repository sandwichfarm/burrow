package credentials

import (
	"context"
	"fmt"
	"strings"

	"github.com/sandwich/burrow/internal/executil"
)

type PassStore struct {
	Runner executil.Runner
	Prefix string
}

func (s PassStore) Name() string { return "pass" }

func (s PassStore) Get(ctx context.Context, key string) (string, error) {
	stdout, _, err := s.Runner.Run(ctx, "pass", []string{"show", s.entry(key)}, nil)
	if err != nil {
		return "", ErrNotFound
	}
	v := strings.TrimSpace(string(stdout))
	if v == "" {
		return "", ErrNotFound
	}
	return v, nil
}

func (s PassStore) Set(ctx context.Context, key, value string) error {
	_, stderr, err := s.Runner.Run(ctx, "pass", []string{"insert", "-m", "-f", s.entry(key)}, strings.NewReader(value))
	if err != nil {
		return fmt.Errorf("pass: %w (%s)", err, strings.TrimSpace(string(stderr)))
	}
	return nil
}

func (s PassStore) Delete(ctx context.Context, key string) error {
	_, _, err := s.Runner.Run(ctx, "pass", []string{"rm", "-f", s.entry(key)}, nil)
	if err != nil {
		return ErrNotFound
	}
	return nil
}

func (s PassStore) entry(key string) string {
	prefix := strings.Trim(s.Prefix, "/")
	if prefix == "" {
		return key
	}
	return prefix + "/" + key
}

var _ Store = PassStore{}

