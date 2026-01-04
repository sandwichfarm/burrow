package credentials

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/sandwich/burrow/internal/executil"
)

type RegistryStore struct {
	Runner    executil.Runner
	KeyPath   string
	ValueName string
}

func (s RegistryStore) Name() string { return "registry" }

func (s RegistryStore) Get(ctx context.Context, key string) (string, error) {
	_ = key
	stdout, _, err := s.Runner.Run(ctx, "reg", []string{
		"query",
		s.KeyPath,
		"/v", s.ValueName,
	}, nil)
	if err != nil {
		return "", ErrNotFound
	}

	enc, ok := parseRegQuery(string(stdout), s.ValueName)
	if !ok {
		return "", ErrNotFound
	}

	plain, err := s.dpapiUnprotect(ctx, enc)
	if err != nil {
		return "", err
	}
	plain = strings.TrimSpace(plain)
	if plain == "" {
		return "", ErrNotFound
	}
	return plain, nil
}

func (s RegistryStore) Set(ctx context.Context, key, value string) error {
	_ = key
	enc, err := s.dpapiProtect(ctx, value)
	if err != nil {
		return err
	}

	_, stderr, err := s.Runner.Run(ctx, "reg", []string{
		"add",
		s.KeyPath,
		"/v", s.ValueName,
		"/t", "REG_SZ",
		"/d", enc,
		"/f",
	}, nil)
	if err != nil {
		return fmt.Errorf("reg add: %w (%s)", err, strings.TrimSpace(string(stderr)))
	}
	return nil
}

func (s RegistryStore) Delete(ctx context.Context, key string) error {
	_ = key
	_, _, err := s.Runner.Run(ctx, "reg", []string{
		"delete",
		s.KeyPath,
		"/v", s.ValueName,
		"/f",
	}, nil)
	if err != nil {
		return ErrNotFound
	}
	return nil
}

func (s RegistryStore) dpapiProtect(ctx context.Context, secret string) (string, error) {
	if strings.TrimSpace(secret) == "" {
		return "", errors.New("secret is empty")
	}

	stdout, stderr, err := s.Runner.Run(ctx, "powershell", []string{
		"-NoProfile",
		"-NonInteractive",
		"-Command",
		"$secret = [Console]::In.ReadToEnd(); " +
			"$bytes = [Text.Encoding]::UTF8.GetBytes($secret); " +
			"$enc = [System.Security.Cryptography.ProtectedData]::Protect($bytes, $null, [System.Security.Cryptography.DataProtectionScope]::CurrentUser); " +
			"[Convert]::ToBase64String($enc)",
	}, strings.NewReader(secret))
	if err != nil {
		return "", fmt.Errorf("dpapi protect: %w (%s)", err, strings.TrimSpace(string(stderr)))
	}
	out := strings.TrimSpace(string(stdout))
	if out == "" {
		return "", errors.New("dpapi protect: empty output")
	}
	return out, nil
}

func (s RegistryStore) dpapiUnprotect(ctx context.Context, enc string) (string, error) {
	enc = strings.TrimSpace(enc)
	if enc == "" {
		return "", ErrNotFound
	}

	stdout, stderr, err := s.Runner.Run(ctx, "powershell", []string{
		"-NoProfile",
		"-NonInteractive",
		"-Command",
		"$b64 = [Console]::In.ReadToEnd().Trim(); " +
			"$enc = [Convert]::FromBase64String($b64); " +
			"$dec = [System.Security.Cryptography.ProtectedData]::Unprotect($enc, $null, [System.Security.Cryptography.DataProtectionScope]::CurrentUser); " +
			"[Text.Encoding]::UTF8.GetString($dec)",
	}, strings.NewReader(enc))
	if err != nil {
		return "", fmt.Errorf("dpapi unprotect: %w (%s)", err, strings.TrimSpace(string(stderr)))
	}
	return string(stdout), nil
}

var regValueLine = regexp.MustCompile(`(?mi)^\s*(\S+)\s+REG_\w+\s+(.*)$`)

func parseRegQuery(out, valueName string) (value string, ok bool) {
	matches := regValueLine.FindAllStringSubmatch(out, -1)
	for _, m := range matches {
		if len(m) != 3 {
			continue
		}
		if strings.EqualFold(strings.TrimSpace(m[1]), valueName) {
			return strings.TrimSpace(m[2]), true
		}
	}
	return "", false
}

var _ Store = RegistryStore{}
