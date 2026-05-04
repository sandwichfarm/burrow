package burrow

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"net/http"
	"path/filepath"
	"testing"

	"github.com/sandwich/burrow/internal/contracts"
	"github.com/sandwich/burrow/internal/readme"
)

func TestContracts_Sync_ReadMe(t *testing.T) {
	t.Parallel()

	hubURL := "https://docs.example.test/reference/overview"
	specURL := "https://specs.example.test/spec-a.json"

	rootProps := readme.HubProps{
		APIDefinitions: []readme.APIDefinition{
			{
				Filename: "spec-a.json",
				URI:      "/branches/1.0/apis/spec-a.json",
				Source:   readme.APIDefinitionSource{SyncURL: specURL},
			},
		},
		Sidebar: []readme.SidebarSection{
			{
				Title: "API A",
				Pages: []readme.SidebarPage{
					{Type: "basic", Slug: "api-a-overview"},
					{Type: "endpoint", Slug: "endpoint-a"},
				},
			},
			{
				Title: "API B",
				Pages: []readme.SidebarPage{
					{Type: "basic", Slug: "api-b-overview"},
					{Type: "basic", Slug: "category", Pages: []readme.SidebarPage{
						{Type: "endpoint", Slug: "endpoint-b"},
					}},
				},
			},
		},
	}

	endpointAProps := readme.HubProps{
		Document: readme.HubDocument{
			Type: "endpoint",
			Slug: "endpoint-a",
			API: readme.HubAPI{
				Method: "get",
				Path:   "/a",
				URI:    "/branches/1.0/apis/spec-a.json",
			},
		},
	}

	endpointBProps := readme.HubProps{
		Document: readme.HubDocument{
			Type: "endpoint",
			Slug: "endpoint-b",
			API: readme.HubAPI{
				Method: "post",
				Path:   "/b",
				URI:    "/branches/1.0/apis/spec-b.json",
				Schema: json.RawMessage(`{
  "openapi": "3.0.0",
  "servers": [{ "url": "https://api-b.example.test" }],
  "paths": { "/b": { "post": { "operationId": "postB" } } }
}`),
			},
		},
	}

	specA := `{
  "openapi": "3.0.0",
  "servers": [{ "url": "https://api-a.example.test" }],
  "paths": { "/a": { "get": { "operationId": "getA" } } }
}`

	rootHTML := readmeHTML(t, rootProps)
	endpointAHTML := readmeHTML(t, endpointAProps)
	endpointBHTML := readmeHTML(t, endpointBProps)

	cfgDir := t.TempDir()
	env := map[string]string{
		"BURROW_CONFIG_DIR": cfgDir,
	}

	var out bytes.Buffer
	app := NewApp(BuildInfo{Version: "test"})
	app.Out = &out
	app.Err = io.Discard
	app.Env = func(k string) string { return env[k] }
	app.HTTP = &http.Client{
		Transport: roundTripperFunc(func(r *http.Request) (*http.Response, error) {
			switch r.URL.String() {
			case hubURL:
				return newResponse(r, 200, "text/html", rootHTML), nil
			case "https://docs.example.test/reference/endpoint-a":
				return newResponse(r, 200, "text/html", endpointAHTML), nil
			case "https://docs.example.test/reference/endpoint-b":
				return newResponse(r, 200, "text/html", endpointBHTML), nil
			case specURL:
				return newResponse(r, 200, "application/json", specA), nil
			default:
				return newResponse(r, 404, "text/plain", "not found"), nil
			}
		}),
	}

	if code := app.Run(context.Background(), []string{"contracts", "sync", "--hub-url", hubURL}); code != 0 {
		t.Fatalf("sync failed: %d (out: %s)", code, out.String())
	}

	contractPath := filepath.Join(cfgDir, "contract.json")
	c, err := contracts.Load(contractPath)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if err := contracts.Validate(c); err != nil {
		t.Fatalf("Validate: %v", err)
	}

	var gotA, gotB bool
	for _, e := range c.Endpoints {
		switch {
		case e.Method == "GET" && e.Path == "/a":
			gotA = true
			if e.BaseURL != "https://api-a.example.test" {
				t.Fatalf("GET /a base_url: got %q", e.BaseURL)
			}
			if e.DocsURL != "https://docs.example.test/reference/api-a-overview" {
				t.Fatalf("GET /a docs_url: got %q", e.DocsURL)
			}
		case e.Method == "POST" && e.Path == "/b":
			gotB = true
			if e.BaseURL != "https://api-b.example.test" {
				t.Fatalf("POST /b base_url: got %q", e.BaseURL)
			}
			if e.DocsURL != "https://docs.example.test/reference/api-b-overview" {
				t.Fatalf("POST /b docs_url: got %q", e.DocsURL)
			}
		}
	}
	if !gotA || !gotB {
		t.Fatalf("expected endpoints from both specs, got %#v", c.Endpoints)
	}

	foundSource := false
	for _, s := range c.Sources {
		if s.URL == specURL {
			foundSource = true
		}
	}
	if !foundSource {
		t.Fatalf("expected source %q in %#v", specURL, c.Sources)
	}
}

// TestContractsSync_PreservesUserDefined pins TEST-09: when a sync runs
// over a contract that contains a user_defined=true entry which the
// upstream also defines (same method+path+base_url), the user entry must
// survive verbatim. RED until 02-03 (contract-merge) lands Merge() and
// 02-06 wires it into `contracts sync`.
func TestContractsSync_PreservesUserDefined(t *testing.T) {
	t.Skip("RED — turns GREEN in 02-03 (contract-merge) + 02-06 (sync wiring)")
	/*
		// Pre-load testdata fixture into the temp config dir.
		cfgDir := t.TempDir()
		fixture, err := os.ReadFile("../contracts/testdata/contract_with_user_defined.json")
		if err != nil {
			t.Fatalf("read fixture: %v", err)
		}
		contractPath := filepath.Join(cfgDir, "contract.json")
		if err := os.WriteFile(contractPath, fixture, 0o600); err != nil {
			t.Fatalf("write contract: %v", err)
		}

		// Build a mock ReadMe SSR root + endpoint page where upstream
		// re-introduces (GET, /pullzone, https://api.bunny.net) with a
		// different description.
		hubURL := "https://docs.example.test/reference/overview"
		specURL := "https://specs.example.test/spec.json"
		rootProps := readme.HubProps{
			APIDefinitions: []readme.APIDefinition{{
				Filename: "spec.json",
				URI:      "/branches/1.0/apis/spec.json",
				Source:   readme.APIDefinitionSource{SyncURL: specURL},
			}},
			Sidebar: []readme.SidebarSection{{
				Title: "API",
				Pages: []readme.SidebarPage{
					{Type: "basic", Slug: "overview"},
					{Type: "endpoint", Slug: "ep"},
				},
			}},
		}
		spec := `{"openapi":"3.0.0","servers":[{"url":"https://api.bunny.net"}],"paths":{"/pullzone":{"get":{"operationId":"listPullZones","summary":"upstream description"}}}}`
		// ... mock RoundTripper as in TestContracts_Sync_ReadMe ...

		env := map[string]string{"BURROW_CONFIG_DIR": cfgDir}
		var out, errBuf bytes.Buffer
		app := NewApp(BuildInfo{Version: "test"})
		app.Out = &out
		app.Err = &errBuf
		app.Env = func(k string) string { return env[k] }
		app.HTTP = &http.Client{Transport: roundTripperFunc(func(r *http.Request) (*http.Response, error) {
			switch r.URL.String() {
			case hubURL:
				return newResponse(r, 200, "text/html", readmeHTML(t, rootProps)), nil
			case "https://docs.example.test/reference/ep":
				return newResponse(r, 200, "text/html", readmeHTML(t, readme.HubProps{
					Document: readme.HubDocument{
						Type: "endpoint",
						Slug: "ep",
						API:  readme.HubAPI{Method: "get", Path: "/pullzone", URI: "/branches/1.0/apis/spec.json"},
					},
				})), nil
			case specURL:
				return newResponse(r, 200, "application/json", spec), nil
			}
			return newResponse(r, 404, "text/plain", "not found"), nil
		})}

		if code := app.Run(context.Background(), []string{"contracts", "sync", "--hub-url", hubURL}); code != 0 {
			t.Fatalf("sync failed: %d (out: %s, err: %s)", code, out.String(), errBuf.String())
		}

		got, err := contracts.Load(contractPath)
		if err != nil {
			t.Fatalf("Load post-sync: %v", err)
		}
		var found *contracts.Endpoint
		for i := range got.Endpoints {
			e := &got.Endpoints[i]
			if e.Method == "GET" && e.Path == "/pullzone" && e.BaseURL == "https://api.bunny.net" {
				found = e
			}
		}
		if found == nil {
			t.Fatalf("user-defined endpoint missing post-sync: %#v", got.Endpoints)
		}
		if !found.UserDefined {
			t.Fatalf("expected UserDefined=true preserved, got %#v", *found)
		}
		if found.Description != "USER-DEFINED — must survive sync verbatim" {
			t.Fatalf("user description was overwritten: %q", found.Description)
		}
	*/
}

// TestContractsSync_DeprecatedMarker pins CONT-04: when a contract
// already contains an endpoint marked deprecated=true and an upstream
// sync re-introduces it (same method+path+base_url), the merged entry
// must have deprecated cleared. RED until 02-03 + 02-06.
func TestContractsSync_DeprecatedMarker(t *testing.T) {
	t.Skip("RED — turns GREEN in 02-03 (contract-merge) + 02-06 (sync wiring)")
	/*
		cfgDir := t.TempDir()
		fixture, err := os.ReadFile("../contracts/testdata/contract_with_deprecated.json")
		if err != nil {
			t.Fatalf("read fixture: %v", err)
		}
		contractPath := filepath.Join(cfgDir, "contract.json")
		if err := os.WriteFile(contractPath, fixture, 0o600); err != nil {
			t.Fatalf("write contract: %v", err)
		}

		hubURL := "https://docs.example.test/reference/overview"
		specURL := "https://specs.example.test/spec.json"
		// Upstream re-introduces /legacy/endpoint.
		spec := `{"openapi":"3.0.0","servers":[{"url":"https://api.bunny.net"}],"paths":{"/legacy/endpoint":{"get":{"operationId":"legacyOp","summary":"resurrected"}}}}`
		// ... mock root+endpoint+spec as TestContracts_Sync_ReadMe pattern ...

		env := map[string]string{"BURROW_CONFIG_DIR": cfgDir}
		var out, errBuf bytes.Buffer
		app := NewApp(BuildInfo{Version: "test"})
		app.Out = &out
		app.Err = &errBuf
		app.Env = func(k string) string { return env[k] }
		// (full mock setup elided for brevity — implementer fleshes out)

		_ = hubURL
		_ = specURL
		_ = spec

		if code := app.Run(context.Background(), []string{"contracts", "sync", "--hub-url", hubURL}); code != 0 {
			t.Fatalf("sync failed: %d (out: %s, err: %s)", code, out.String(), errBuf.String())
		}

		got, err := contracts.Load(contractPath)
		if err != nil {
			t.Fatalf("Load post-sync: %v", err)
		}
		var found *contracts.Endpoint
		for i := range got.Endpoints {
			e := &got.Endpoints[i]
			if e.Path == "/legacy/endpoint" {
				found = e
			}
		}
		if found == nil {
			t.Fatalf("/legacy/endpoint missing post-sync")
		}
		if found.Deprecated {
			t.Fatalf("expected Deprecated cleared after re-introduction, got %#v", *found)
		}
	*/
}

func readmeHTML(t *testing.T, props any) string {
	t.Helper()

	b, err := json.Marshal(props)
	if err != nil {
		t.Fatalf("Marshal props: %v", err)
	}
	encoded := html.EscapeString(string(b))
	return fmt.Sprintf("<html><body><script id=\"ssr-props\" data-initial-props=\"%s\"></script></body></html>", encoded)
}
