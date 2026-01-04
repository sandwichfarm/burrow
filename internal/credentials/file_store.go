package credentials

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

type FileStore struct {
	Path string
}

func (s FileStore) Name() string { return "file" }

func (s FileStore) Get(ctx context.Context, key string) (string, error) {
	_ = ctx
	m, err := s.readAll()
	if err != nil {
		return "", err
	}
	v, ok := m[key]
	if !ok || v == "" {
		return "", ErrNotFound
	}
	return v, nil
}

func (s FileStore) Set(ctx context.Context, key, value string) error {
	_ = ctx
	if err := os.MkdirAll(filepath.Dir(s.Path), 0o700); err != nil {
		return err
	}
	m, err := s.readAll()
	if err != nil {
		return err
	}
	m[key] = value
	return s.writeAll(m)
}

func (s FileStore) Delete(ctx context.Context, key string) error {
	_ = ctx
	m, err := s.readAll()
	if err != nil {
		return err
	}
	if _, ok := m[key]; !ok {
		return ErrNotFound
	}
	delete(m, key)
	return s.writeAll(m)
}

func (s FileStore) readAll() (map[string]string, error) {
	b, err := os.ReadFile(s.Path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return map[string]string{}, nil
		}
		return nil, err
	}
	var m map[string]string
	if err := json.Unmarshal(b, &m); err != nil {
		return nil, err
	}
	if m == nil {
		m = map[string]string{}
	}
	return m, nil
}

func (s FileStore) writeAll(m map[string]string) error {
	b, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	b = append(b, '\n')

	tmp := s.Path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	if err := os.Rename(tmp, s.Path); err != nil {
		_ = os.Remove(s.Path)
		return os.Rename(tmp, s.Path)
	}
	return nil
}
