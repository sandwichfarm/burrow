package credentials

import (
	"context"
	"fmt"
	"strings"

	"github.com/sandwich/burrow/internal/executil"
)

type KeychainStore struct {
	Runner  executil.Runner
	Service string
}

func (s KeychainStore) Name() string { return "keychain" }

func (s KeychainStore) Get(ctx context.Context, key string) (string, error) {
	stdout, stderr, err := s.Runner.Run(ctx, "security", []string{
		"find-generic-password",
		"-a", key,
		"-s", s.Service,
		"-w",
	}, nil)
	if err != nil {
		if looksNotFound(string(stderr)) {
			return "", ErrNotFound
		}
		return "", fmt.Errorf("security: %w (%s)", err, strings.TrimSpace(string(stderr)))
	}
	v := strings.TrimSpace(string(stdout))
	if v == "" {
		return "", ErrNotFound
	}
	return v, nil
}

func (s KeychainStore) Set(ctx context.Context, key, value string) error {
	_, stderr, err := s.Runner.Run(ctx, "security", []string{
		"add-generic-password",
		"-a", key,
		"-s", s.Service,
		"-U",
		"-w",
	}, strings.NewReader(value+"\n"))
	if err != nil {
		return fmt.Errorf("security: %w (%s)", err, strings.TrimSpace(string(stderr)))
	}
	return nil
}

func (s KeychainStore) Delete(ctx context.Context, key string) error {
	_, stderr, err := s.Runner.Run(ctx, "security", []string{
		"delete-generic-password",
		"-a", key,
		"-s", s.Service,
	}, nil)
	if err != nil {
		if looksNotFound(string(stderr)) {
			return ErrNotFound
		}
		return fmt.Errorf("security: %w (%s)", err, strings.TrimSpace(string(stderr)))
	}
	return nil
}

func looksNotFound(stderr string) bool {
	s := strings.ToLower(stderr)
	return strings.Contains(s, "could not be found") || strings.Contains(s, "could not be found in the keychain")
}

var _ Store = KeychainStore{}
