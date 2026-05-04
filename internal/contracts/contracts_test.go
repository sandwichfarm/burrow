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

// TestEndpoint_KeyScopeJSONRoundTrip pins CONT-05: the Endpoint struct
// gains a KeyScope string field with `json:"key_scope,omitempty"` tag.
// Empty values must NOT appear in marshalled JSON. RED until 02-03
// (contract-merge) extends the Endpoint struct.
func TestEndpoint_KeyScopeJSONRoundTrip(t *testing.T) {
	t.Skip("RED — turns GREEN in 02-03 (contract-merge); Endpoint.KeyScope field added there")
	/*
		e := Endpoint{Method: "GET", Path: "/x", KeyScope: "storage"}
		b, err := json.Marshal(e)
		if err != nil {
			t.Fatalf("Marshal: %v", err)
		}
		if !strings.Contains(string(b), `"key_scope":"storage"`) {
			t.Fatalf("expected key_scope in JSON, got %s", string(b))
		}

		var back Endpoint
		if err := json.Unmarshal(b, &back); err != nil {
			t.Fatalf("Unmarshal: %v", err)
		}
		if back.KeyScope != "storage" {
			t.Fatalf("expected KeyScope=storage, got %q", back.KeyScope)
		}

		// omitempty: empty KeyScope produces no key_scope key.
		e2 := Endpoint{Method: "GET", Path: "/x"}
		b2, _ := json.Marshal(e2)
		if strings.Contains(string(b2), "key_scope") {
			t.Fatalf("expected omitempty to drop key_scope, got %s", string(b2))
		}
	*/
}

// TestEndpoint_UserDefinedJSONRoundTrip pins TEST-09: Endpoint.UserDefined
// bool with `json:"user_defined,omitempty"`.
func TestEndpoint_UserDefinedJSONRoundTrip(t *testing.T) {
	t.Skip("RED — turns GREEN in 02-03 (contract-merge); Endpoint.UserDefined field added there")
	/*
		e := Endpoint{Method: "POST", Path: "/y", UserDefined: true}
		b, err := json.Marshal(e)
		if err != nil {
			t.Fatalf("Marshal: %v", err)
		}
		if !strings.Contains(string(b), `"user_defined":true`) {
			t.Fatalf("expected user_defined in JSON, got %s", string(b))
		}

		var back Endpoint
		if err := json.Unmarshal(b, &back); err != nil {
			t.Fatalf("Unmarshal: %v", err)
		}
		if !back.UserDefined {
			t.Fatalf("expected UserDefined=true, got %v", back.UserDefined)
		}

		// omitempty: false UserDefined produces no key.
		e2 := Endpoint{Method: "POST", Path: "/y"}
		b2, _ := json.Marshal(e2)
		if strings.Contains(string(b2), "user_defined") {
			t.Fatalf("expected omitempty to drop user_defined, got %s", string(b2))
		}
	*/
}

// TestEndpoint_DeprecatedJSONRoundTrip pins CONT-04: Endpoint.Deprecated
// bool + Endpoint.DeprecatedReason string with `json:"deprecated,omitempty"`
// and `json:"deprecated_reason,omitempty"`.
func TestEndpoint_DeprecatedJSONRoundTrip(t *testing.T) {
	t.Skip("RED — turns GREEN in 02-03 (contract-merge); Endpoint.Deprecated/DeprecatedReason added there")
	/*
		e := Endpoint{Method: "DELETE", Path: "/z", Deprecated: true, DeprecatedReason: "removed upstream"}
		b, err := json.Marshal(e)
		if err != nil {
			t.Fatalf("Marshal: %v", err)
		}
		if !strings.Contains(string(b), `"deprecated":true`) {
			t.Fatalf("expected deprecated in JSON, got %s", string(b))
		}
		if !strings.Contains(string(b), `"deprecated_reason":"removed upstream"`) {
			t.Fatalf("expected deprecated_reason in JSON, got %s", string(b))
		}

		var back Endpoint
		if err := json.Unmarshal(b, &back); err != nil {
			t.Fatalf("Unmarshal: %v", err)
		}
		if !back.Deprecated || back.DeprecatedReason != "removed upstream" {
			t.Fatalf("unexpected round trip: %#v", back)
		}

		// omitempty: defaults produce no keys.
		e2 := Endpoint{Method: "DELETE", Path: "/z"}
		b2, _ := json.Marshal(e2)
		if strings.Contains(string(b2), "deprecated") {
			t.Fatalf("expected omitempty to drop deprecated keys, got %s", string(b2))
		}
	*/
}
