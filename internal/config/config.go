package config

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

const AppName = "burrow"

type Config struct {
	BaseURL string `json:"base_url,omitempty"`
}

func Default() Config {
	return Config{
		BaseURL: "https://api.bunny.net",
	}
}

type Manager struct {
	Dir string
}

func (m Manager) Path() string {
	return filepath.Join(m.Dir, "config.json")
}

func (m Manager) Load() (Config, error) {
	cfg := Default()

	b, err := os.ReadFile(m.Path())
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return cfg, nil
		}
		return Config{}, err
	}

	var disk Config
	if err := json.Unmarshal(b, &disk); err != nil {
		return Config{}, err
	}

	if disk.BaseURL != "" {
		cfg.BaseURL = disk.BaseURL
	}
	return cfg, nil
}

func (m Manager) Save(cfg Config) error {
	if err := os.MkdirAll(m.Dir, 0o700); err != nil {
		return err
	}

	b, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	b = append(b, '\n')

	path := m.Path()
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(path)
		return os.Rename(tmp, path)
	}
	return nil
}
