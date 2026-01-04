package credentials

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

const (
	EnvAPIKey  = "BUNNY_API_KEY"
	SecretName = "bunny_api_key"
)

var ErrNotFound = errors.New("credential not found")

type Store interface {
	Name() string
	Get(ctx context.Context, key string) (string, error)
	Set(ctx context.Context, key, value string) error
	Delete(ctx context.Context, key string) error
}

type Manager struct {
	Store Store
	Env   func(string) string
}

type Resolved struct {
	Value  string
	Source string
}

func (m Manager) ResolveAPIKey(ctx context.Context) (Resolved, error) {
	if m.Env != nil {
		if v := strings.TrimSpace(m.Env(EnvAPIKey)); v != "" {
			return Resolved{
				Value:  v,
				Source: "env:" + EnvAPIKey,
			}, nil
		}
	}
	if m.Store == nil {
		return Resolved{}, errors.New("no credential store configured")
	}
	v, err := m.Store.Get(ctx, SecretName)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return Resolved{}, fmt.Errorf("%w: no API key; run \"burrow auth login\"", err)
		}
		return Resolved{}, err
	}
	return Resolved{
		Value:  v,
		Source: m.Store.Name(),
	}, nil
}

func (m Manager) SetAPIKey(ctx context.Context, key string) error {
	if m.Store == nil {
		return errors.New("no credential store configured")
	}
	key = strings.TrimSpace(key)
	if key == "" {
		return errors.New("API key is empty")
	}
	return m.Store.Set(ctx, SecretName, key)
}

func (m Manager) DeleteAPIKey(ctx context.Context) error {
	if m.Store == nil {
		return nil
	}
	if err := m.Store.Delete(ctx, SecretName); err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil
		}
		return err
	}
	return nil
}

