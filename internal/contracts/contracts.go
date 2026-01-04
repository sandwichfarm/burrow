package contracts

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const CurrentVersion = 1

type Contract struct {
	Version   int       `json:"version"`
	UpdatedAt time.Time `json:"updated_at,omitempty"`

	Sources   []Source   `json:"sources,omitempty"`
	Endpoints []Endpoint `json:"endpoints,omitempty"`
}

type Source struct {
	URL       string    `json:"url"`
	FetchedAt time.Time `json:"fetched_at,omitempty"`
	SHA256    string    `json:"sha256,omitempty"`
}

type Endpoint struct {
	ID          string `json:"id,omitempty"`
	Method      string `json:"method"`
	Path        string `json:"path"`
	BaseURL     string `json:"base_url,omitempty"`
	DocsURL     string `json:"docs_url,omitempty"`
	Description string `json:"description,omitempty"`
}

func Default() Contract {
	return Contract{Version: CurrentVersion}
}

func Load(path string) (Contract, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Default(), nil
		}
		return Contract{}, err
	}

	var c Contract
	if err := json.Unmarshal(b, &c); err != nil {
		return Contract{}, err
	}
	if c.Version == 0 {
		c.Version = CurrentVersion
	}
	return c, nil
}

func Save(path string, c Contract) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}

	b, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	b = append(b, '\n')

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

func Validate(c Contract) error {
	if c.Version != CurrentVersion {
		return fmt.Errorf("unsupported contract version %d (expected %d)", c.Version, CurrentVersion)
	}

	seen := make(map[string]struct{}, len(c.Endpoints))
	for i, e := range c.Endpoints {
		if strings.TrimSpace(e.Method) == "" {
			return fmt.Errorf("endpoints[%d].method is empty", i)
		}
		method := strings.ToUpper(strings.TrimSpace(e.Method))
		if !isHTTPMethod(method) {
			return fmt.Errorf("endpoints[%d].method %q is not a supported HTTP method", i, e.Method)
		}
		if strings.TrimSpace(e.Path) == "" {
			return fmt.Errorf("endpoints[%d].path is empty", i)
		}
		if !strings.HasPrefix(e.Path, "/") {
			return fmt.Errorf("endpoints[%d].path must start with '/': %q", i, e.Path)
		}
		if strings.TrimSpace(e.BaseURL) != "" {
			u, err := url.Parse(strings.TrimSpace(e.BaseURL))
			if err != nil || u.Scheme == "" || u.Host == "" {
				return fmt.Errorf("endpoints[%d].base_url must be an absolute URL with scheme+host: %q", i, e.BaseURL)
			}
		}
		k := method + " " + e.Path
		if _, ok := seen[k]; ok {
			return fmt.Errorf("duplicate endpoint %q", k)
		}
		seen[k] = struct{}{}
	}

	for i, s := range c.Sources {
		if strings.TrimSpace(s.URL) == "" {
			return fmt.Errorf("sources[%d].url is empty", i)
		}
	}
	return nil
}

func (c *Contract) UpsertEndpoints(endpoints []Endpoint) (added int, updated int) {
	if c == nil {
		return 0, 0
	}

	index := make(map[string]int, len(c.Endpoints))
	for i, e := range c.Endpoints {
		k := strings.ToUpper(strings.TrimSpace(e.Method)) + " " + e.Path
		index[k] = i
	}

	for _, e := range endpoints {
		e.Method = strings.ToUpper(strings.TrimSpace(e.Method))
		if strings.TrimSpace(e.Path) == "" || strings.TrimSpace(e.Method) == "" {
			continue
		}
		k := e.Method + " " + e.Path
		if i, ok := index[k]; ok {
			cur := c.Endpoints[i]
			merged := mergeEndpoint(cur, e)
			if merged != cur {
				c.Endpoints[i] = merged
				updated++
			}
			continue
		}
		c.Endpoints = append(c.Endpoints, e)
		index[k] = len(c.Endpoints) - 1
		added++
	}

	sort.Slice(c.Endpoints, func(i, j int) bool {
		mi, mj := c.Endpoints[i].Method, c.Endpoints[j].Method
		if mi != mj {
			return mi < mj
		}
		return c.Endpoints[i].Path < c.Endpoints[j].Path
	})
	return added, updated
}

func (c *Contract) UpsertSource(s Source) {
	if c == nil {
		return
	}
	for i := range c.Sources {
		if c.Sources[i].URL == s.URL {
			c.Sources[i] = s
			return
		}
	}
	c.Sources = append(c.Sources, s)
}

func mergeEndpoint(existing, incoming Endpoint) Endpoint {
	if existing.ID == "" {
		existing.ID = incoming.ID
	}
	if existing.BaseURL == "" {
		existing.BaseURL = incoming.BaseURL
	}
	if existing.DocsURL == "" {
		existing.DocsURL = incoming.DocsURL
	}
	if existing.Description == "" {
		existing.Description = incoming.Description
	}
	return existing
}

func isHTTPMethod(m string) bool {
	switch m {
	case "GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS":
		return true
	default:
		return false
	}
}
