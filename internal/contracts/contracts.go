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

	Sources   []SourceSpec `json:"sources,omitempty"`
	Endpoints []Endpoint   `json:"endpoints,omitempty"`
}

// SourceSpec records provenance for an OpenAPI/Swagger spec that
// contributed to this contract. Distinct from Source (the resolution-chain
// origin enum in resolution.go) — SourceSpec describes WHERE the contract's
// content came from upstream, while Source describes which step of the
// resolution chain matched at load time.
type SourceSpec struct {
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

	// Phase 2 additions:
	// KeyScope: "account" | "storage" | "stream" | "" (unknown). Annotates which
	// Bunny.net credential type the endpoint expects. Empty means unknown — call-time
	// scope-mismatch detection skips warnings for empty-scope endpoints.
	KeyScope string `json:"key_scope,omitempty"`
	// UserDefined: true → entry is user-managed; contracts sync preserves it untouched.
	UserDefined bool `json:"user_defined,omitempty"`
	// Deprecated: true → entry was removed upstream during a prior sync; calls warn.
	Deprecated bool `json:"deprecated,omitempty"`
	// DeprecatedReason: optional human note about why the endpoint is deprecated.
	DeprecatedReason string `json:"deprecated_reason,omitempty"`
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

func (c *Contract) UpsertSource(s SourceSpec) {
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
	// Phase 2: preserve scope/deprecated metadata from incoming when local is empty.
	if existing.KeyScope == "" {
		existing.KeyScope = incoming.KeyScope
	}
	if !existing.Deprecated && incoming.Deprecated {
		existing.Deprecated = incoming.Deprecated
		existing.DeprecatedReason = incoming.DeprecatedReason
	}
	// UserDefined is NOT carried over from incoming — only the local-side
	// (manually edited) Endpoint sets it. UpsertEndpoints' callers (import-openapi
	// + contracts sync via Merge) never construct upstream entries with UserDefined=true.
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

// EndpointRef is the identity tuple Merge uses to identify an endpoint
// across two contracts. Identity is (Method, Path, BaseURL) so the same
// path on different services (e.g., /zone on stream vs storage) is two
// distinct entries.
type EndpointRef struct {
	Method  string
	Path    string
	BaseURL string
}

// MergeOpts controls Merge behavior.
type MergeOpts struct {
	// PreserveDeprecated: if true, local entries absent from upstream are kept
	// with Deprecated=true and DeprecatedReason set. If false, they are dropped.
	PreserveDeprecated bool
}

// MergeReport describes what Merge did. The caller decides whether/how to
// surface the categories (e.g., warn to stderr on UpstreamReplaced and
// Deprecated; remain silent on Added and UserDefinedKept).
type MergeReport struct {
	// Added: present in upstream, absent in local — appended to merged.
	Added []EndpointRef
	// UpstreamReplaced: local-non-user vs upstream content differed — upstream won.
	UpstreamReplaced []EndpointRef
	// UserDefinedKept: local UserDefined=true entry won — local kept verbatim, no warning.
	UserDefinedKept []EndpointRef
	// Deprecated: local-only entry (PreserveDeprecated=true) kept with Deprecated=true.
	Deprecated []EndpointRef
	// UndeprecatedAgain: local Deprecated=true that upstream re-introduced — Deprecated cleared.
	UndeprecatedAgain []EndpointRef
}

// Merge returns a merged Contract (local merged with upstream per CONT-04
// rules) and a report describing the categories of changes. Identity is
// the (Method, Path, BaseURL) triple after upper-casing the method and
// trimming spaces.
//
// Rules (most specific first):
//  1. local.UserDefined=true → local wins, recorded in UserDefinedKept; no
//     warning. UserDefined entries are user-managed and not subject to
//     upstream's removal/change signals.
//  2. local.Deprecated=true AND identity matches upstream → cleared
//     (Deprecated=false, DeprecatedReason=""), recorded in
//     UndeprecatedAgain; content from upstream replaces local.
//  3. local exists, NOT UserDefined, identity matches upstream, content
//     differs → upstream wins (replaces fields), recorded in
//     UpstreamReplaced.
//  4. upstream-only identity → appended, recorded in Added.
//  5. local exists, identity NOT in upstream, opts.PreserveDeprecated=true,
//     local.UserDefined=false → kept with Deprecated=true,
//     DeprecatedReason="not present in upstream sync", recorded in
//     Deprecated.
//  6. local exists, identity NOT in upstream, opts.PreserveDeprecated=false,
//     local.UserDefined=false → dropped (NOT recorded; matches the historic
//     UpsertEndpoints behavior of pre-Phase-2 contract operations).
//
// Sources are unioned by URL: every source from local AND upstream is
// preserved; on URL collision, upstream's entry replaces local's (most
// recent FetchedAt wins).
//
// The merged.Endpoints slice is sorted by (Method, Path, BaseURL) for
// stable diffs. merged.Version is set to upstream.Version (treat upstream
// as the schema authority); merged.UpdatedAt is set to upstream.UpdatedAt.
func Merge(local, upstream Contract, opts MergeOpts) (Contract, MergeReport) {
	report := MergeReport{}
	merged := Contract{
		Version:   upstream.Version,
		UpdatedAt: upstream.UpdatedAt,
	}
	if merged.Version == 0 {
		merged.Version = CurrentVersion
	}

	// Index upstream by identity key.
	type key struct{ M, P, B string }
	idKey := func(e Endpoint) key {
		return key{
			M: strings.ToUpper(strings.TrimSpace(e.Method)),
			P: strings.TrimSpace(e.Path),
			B: strings.TrimSpace(e.BaseURL),
		}
	}
	upIdx := make(map[key]Endpoint, len(upstream.Endpoints))
	for _, e := range upstream.Endpoints {
		k := idKey(e)
		if k.M == "" || k.P == "" {
			continue
		}
		// Normalize method to upper for storage.
		e.Method = k.M
		upIdx[k] = e
	}

	// Walk local: decide preserve/replace/deprecate per entry.
	seenLocal := make(map[key]struct{}, len(local.Endpoints))
	for _, le := range local.Endpoints {
		lk := idKey(le)
		if lk.M == "" || lk.P == "" {
			continue
		}
		seenLocal[lk] = struct{}{}
		ref := EndpointRef{Method: lk.M, Path: lk.P, BaseURL: lk.B}

		ue, inUpstream := upIdx[lk]
		switch {
		case le.UserDefined:
			// Rule 1: local user-defined wins.
			le.Method = lk.M
			merged.Endpoints = append(merged.Endpoints, le)
			if inUpstream {
				report.UserDefinedKept = append(report.UserDefinedKept, ref)
			}
		case inUpstream && le.Deprecated:
			// Rule 2: re-appeared upstream — clear deprecated.
			ue.UserDefined = false
			ue.Deprecated = false
			ue.DeprecatedReason = ""
			merged.Endpoints = append(merged.Endpoints, ue)
			report.UndeprecatedAgain = append(report.UndeprecatedAgain, ref)
		case inUpstream:
			// Rule 3: upstream replaces local. Detect content diff for reporting.
			ue.UserDefined = false
			merged.Endpoints = append(merged.Endpoints, ue)
			if !endpointContentEqual(le, ue) {
				report.UpstreamReplaced = append(report.UpstreamReplaced, ref)
			}
		case !inUpstream && opts.PreserveDeprecated:
			// Rule 5: kept with Deprecated marker.
			le.Method = lk.M
			le.Deprecated = true
			if le.DeprecatedReason == "" {
				le.DeprecatedReason = "not present in upstream sync"
			}
			merged.Endpoints = append(merged.Endpoints, le)
			report.Deprecated = append(report.Deprecated, ref)
		default:
			// Rule 6: dropped (PreserveDeprecated=false, not user-defined,
			// not in upstream).
		}
	}

	// Append upstream-only entries.
	for k, ue := range upIdx {
		if _, ok := seenLocal[k]; ok {
			continue
		}
		merged.Endpoints = append(merged.Endpoints, ue)
		report.Added = append(report.Added, EndpointRef{Method: k.M, Path: k.P, BaseURL: k.B})
	}

	// Sources: union by URL (upstream wins on collision — most recent FetchedAt).
	sourceIdx := make(map[string]int, len(local.Sources)+len(upstream.Sources))
	for _, s := range local.Sources {
		if s.URL == "" {
			continue
		}
		merged.Sources = append(merged.Sources, s)
		sourceIdx[s.URL] = len(merged.Sources) - 1
	}
	for _, s := range upstream.Sources {
		if s.URL == "" {
			continue
		}
		if i, ok := sourceIdx[s.URL]; ok {
			merged.Sources[i] = s
		} else {
			merged.Sources = append(merged.Sources, s)
			sourceIdx[s.URL] = len(merged.Sources) - 1
		}
	}

	// Sort for stable diffs: (Method, Path, BaseURL).
	sort.Slice(merged.Endpoints, func(i, j int) bool {
		a, b := merged.Endpoints[i], merged.Endpoints[j]
		if a.Method != b.Method {
			return a.Method < b.Method
		}
		if a.Path != b.Path {
			return a.Path < b.Path
		}
		return a.BaseURL < b.BaseURL
	})

	return merged, report
}

// endpointContentEqual returns true if two endpoints have the same content
// ignoring identity fields (Method/Path/BaseURL) and UserDefined (which is
// a local-only marker).
func endpointContentEqual(a, b Endpoint) bool {
	return a.ID == b.ID &&
		a.DocsURL == b.DocsURL &&
		a.Description == b.Description &&
		a.KeyScope == b.KeyScope &&
		a.Deprecated == b.Deprecated &&
		a.DeprecatedReason == b.DeprecatedReason
}
