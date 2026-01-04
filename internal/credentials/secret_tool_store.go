package credentials

import (
	"context"
	"fmt"
	"strings"

	"github.com/sandwich/burrow/internal/executil"
)

type SecretToolStore struct {
	Runner  executil.Runner
	Service string
}

func (s SecretToolStore) Name() string { return "secret-tool" }

func (s SecretToolStore) Get(ctx context.Context, key string) (string, error) {
	stdout, _, err := s.Runner.Run(ctx, "secret-tool", []string{
		"lookup",
		"service", s.Service,
		"account", key,
	}, nil)
	if err != nil && len(stdout) == 0 {
		return "", ErrNotFound
	}
	v := strings.TrimSpace(string(stdout))
	if v == "" {
		return "", ErrNotFound
	}
	return v, nil
}

func (s SecretToolStore) Set(ctx context.Context, key, value string) error {
	_, stderr, err := s.Runner.Run(ctx, "secret-tool", []string{
		"store",
		"--label", fmt.Sprintf("%s:%s", s.Service, key),
		"service", s.Service,
		"account", key,
	}, strings.NewReader(value))
	if err != nil {
		return fmt.Errorf("secret-tool: %w (%s)", err, strings.TrimSpace(string(stderr)))
	}
	return nil
}

func (s SecretToolStore) Delete(ctx context.Context, key string) error {
	_, _, err := s.Runner.Run(ctx, "secret-tool", []string{
		"clear",
		"service", s.Service,
		"account", key,
	}, nil)
	if err != nil {
		return ErrNotFound
	}
	return nil
}

var _ Store = SecretToolStore{}

