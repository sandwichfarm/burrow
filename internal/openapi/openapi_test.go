package openapi

import "testing"

func TestExtractEndpoints(t *testing.T) {
	t.Parallel()

	doc := []byte(`{
  "openapi": "3.0.0",
  "servers": [{ "url": "https://api.example.test" }],
  "paths": {
    "/pullzone": {
      "get": { "operationId": "listPullzones", "summary": "List pull zones" }
    },
    "/pullzone/{id}": {
      "delete": { "operationId": "deletePullzone" }
    }
  }
}`)

	eps, err := ExtractEndpoints(doc, "https://docs.example.test")
	if err != nil {
		t.Fatalf("ExtractEndpoints: %v", err)
	}
	if len(eps) != 2 {
		t.Fatalf("expected 2 endpoints, got %d", len(eps))
	}
	for _, e := range eps {
		if e.BaseURL != "https://api.example.test" {
			t.Fatalf("expected base url, got %q", e.BaseURL)
		}
		if e.DocsURL != "https://docs.example.test" {
			t.Fatalf("expected docs url, got %q", e.DocsURL)
		}
		if e.Method == "" || e.Path == "" {
			t.Fatalf("expected method/path, got %#v", e)
		}
	}
}
