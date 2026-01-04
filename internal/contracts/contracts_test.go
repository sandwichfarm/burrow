package contracts

import (
	"path/filepath"
	"testing"
	"time"
)

func TestValidate_DefaultOk(t *testing.T) {
	t.Parallel()

	if err := Validate(Default()); err != nil {
		t.Fatalf("expected default contract to validate, got %v", err)
	}
}

func TestValidate_DuplicateEndpoint(t *testing.T) {
	t.Parallel()

	c := Default()
	c.Endpoints = []Endpoint{
		{Method: "GET", Path: "/x"},
		{Method: "GET", Path: "/x"},
	}
	if err := Validate(c); err == nil {
		t.Fatalf("expected duplicate to error")
	}
}

func TestValidate_InvalidBaseURL(t *testing.T) {
	t.Parallel()

	c := Default()
	c.Endpoints = []Endpoint{
		{Method: "GET", Path: "/x", BaseURL: "not a url"},
	}
	if err := Validate(c); err == nil {
		t.Fatalf("expected invalid base_url to error")
	}
}

func TestUpsertEndpoints_AddsAndNormalizes(t *testing.T) {
	t.Parallel()

	c := Default()
	added, updated := c.UpsertEndpoints([]Endpoint{
		{Method: "get", Path: "/a"},
		{Method: "POST", Path: "/b"},
	})
	if added != 2 || updated != 0 {
		t.Fatalf("expected added=2 updated=0, got added=%d updated=%d", added, updated)
	}
	if len(c.Endpoints) != 2 {
		t.Fatalf("expected 2 endpoints, got %d", len(c.Endpoints))
	}
	if c.Endpoints[0].Method != "GET" {
		t.Fatalf("expected method normalization, got %q", c.Endpoints[0].Method)
	}
}

func TestSaveLoad_RoundTrip(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	path := filepath.Join(dir, "contract.json")

	c := Default()
	c.UpdatedAt = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	c.Endpoints = []Endpoint{{Method: "GET", Path: "/x"}}

	if err := Save(path, c); err != nil {
		t.Fatalf("Save: %v", err)
	}
	got, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got.Version != c.Version || len(got.Endpoints) != 1 {
		t.Fatalf("unexpected round trip: %#v", got)
	}
}
