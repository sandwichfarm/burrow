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

func readmeHTML(t *testing.T, props any) string {
	t.Helper()

	b, err := json.Marshal(props)
	if err != nil {
		t.Fatalf("Marshal props: %v", err)
	}
	encoded := html.EscapeString(string(b))
	return fmt.Sprintf("<html><body><script id=\"ssr-props\" data-initial-props=\"%s\"></script></body></html>", encoded)
}
