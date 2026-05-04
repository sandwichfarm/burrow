package contracts

import (
	"testing"
)

// TestMerge_AddsNewUpstream pins CONT-04: merging an empty local with an
// upstream containing N endpoints yields a contract with all N. RED until
// 02-03 (contract-merge) lands Merge / MergeOpts / MergeReport / EndpointRef.
func TestMerge_AddsNewUpstream(t *testing.T) {
	t.Skip("RED — turns GREEN in 02-03 (contract-merge)")
	/*
		local := Default()
		upstream := Default()
		upstream.Endpoints = []Endpoint{
			{Method: "GET", Path: "/a", BaseURL: "https://api.bunny.net"},
			{Method: "GET", Path: "/b", BaseURL: "https://api.bunny.net"},
		}
		merged, report := Merge(local, upstream, MergeOpts{})
		if len(merged.Endpoints) != 2 {
			t.Fatalf("expected 2 endpoints, got %d", len(merged.Endpoints))
		}
		if len(report.Added) != 2 {
			t.Fatalf("expected 2 added, got %d", len(report.Added))
		}
	*/
}

// TestMerge_UpstreamWinsOnConflict pins CONT-04: when local and upstream
// have the same (method, path, base_url) identity but different content,
// upstream replaces local and the conflict is reported.
func TestMerge_UpstreamWinsOnConflict(t *testing.T) {
	t.Skip("RED — turns GREEN in 02-03 (contract-merge)")
	/*
		local := Default()
		local.Endpoints = []Endpoint{
			{Method: "GET", Path: "/a", BaseURL: "https://api.bunny.net", Description: "local"},
		}
		upstream := Default()
		upstream.Endpoints = []Endpoint{
			{Method: "GET", Path: "/a", BaseURL: "https://api.bunny.net", Description: "upstream"},
		}
		merged, report := Merge(local, upstream, MergeOpts{})
		if len(merged.Endpoints) != 1 {
			t.Fatalf("expected 1 endpoint, got %d", len(merged.Endpoints))
		}
		if merged.Endpoints[0].Description != "upstream" {
			t.Fatalf("expected upstream to win, got %q", merged.Endpoints[0].Description)
		}
		if len(report.UpstreamReplaced) != 1 {
			t.Fatalf("expected 1 replacement reported, got %d", len(report.UpstreamReplaced))
		}
	*/
}

// TestMerge_UserDefinedKept pins CONT-04: a local entry with
// user_defined=true is preserved verbatim even when upstream has the same
// identity.
func TestMerge_UserDefinedKept(t *testing.T) {
	t.Skip("RED — turns GREEN in 02-03 (contract-merge)")
	/*
		local := Default()
		local.Endpoints = []Endpoint{
			{Method: "GET", Path: "/a", BaseURL: "https://api.bunny.net", UserDefined: true, Description: "user"},
		}
		upstream := Default()
		upstream.Endpoints = []Endpoint{
			{Method: "GET", Path: "/a", BaseURL: "https://api.bunny.net", Description: "changed"},
		}
		merged, report := Merge(local, upstream, MergeOpts{})
		if len(merged.Endpoints) != 1 {
			t.Fatalf("expected 1 endpoint, got %d", len(merged.Endpoints))
		}
		if merged.Endpoints[0].Description != "user" || !merged.Endpoints[0].UserDefined {
			t.Fatalf("expected user-defined entry preserved, got %#v", merged.Endpoints[0])
		}
		if len(report.UserDefinedKept) != 1 {
			t.Fatalf("expected 1 user-defined kept, got %d", len(report.UserDefinedKept))
		}
		if len(report.UpstreamReplaced) != 0 {
			t.Fatalf("expected 0 upstream replacements, got %d", len(report.UpstreamReplaced))
		}
	*/
}

// TestMerge_DeprecatedMark pins CONT-04: when upstream removes an
// endpoint that local has, PreserveDeprecated=true keeps it locally with
// deprecated=true (rather than deleting).
func TestMerge_DeprecatedMark(t *testing.T) {
	t.Skip("RED — turns GREEN in 02-03 (contract-merge)")
	/*
		local := Default()
		local.Endpoints = []Endpoint{
			{Method: "GET", Path: "/old", BaseURL: "https://api.bunny.net", Description: "going away"},
		}
		upstream := Default() // empty — does not contain /old
		merged, report := Merge(local, upstream, MergeOpts{PreserveDeprecated: true})
		var found *Endpoint
		for i := range merged.Endpoints {
			if merged.Endpoints[i].Path == "/old" {
				found = &merged.Endpoints[i]
			}
		}
		if found == nil {
			t.Fatalf("expected /old to remain (deprecated), got: %#v", merged.Endpoints)
		}
		if !found.Deprecated {
			t.Fatalf("expected Deprecated=true, got %#v", *found)
		}
		if found.DeprecatedReason == "" {
			t.Fatalf("expected DeprecatedReason to be set")
		}
		if len(report.Deprecated) != 1 {
			t.Fatalf("expected 1 deprecated reported, got %d", len(report.Deprecated))
		}
	*/
}

// TestMerge_UndeprecatedAgain pins CONT-04: when local has an entry
// marked deprecated=true and upstream re-introduces it, the merged entry
// has deprecated=false.
func TestMerge_UndeprecatedAgain(t *testing.T) {
	t.Skip("RED — turns GREEN in 02-03 (contract-merge)")
	/*
		local := Default()
		local.Endpoints = []Endpoint{
			{Method: "GET", Path: "/old", BaseURL: "https://api.bunny.net", Deprecated: true, DeprecatedReason: "removed upstream"},
		}
		upstream := Default()
		upstream.Endpoints = []Endpoint{
			{Method: "GET", Path: "/old", BaseURL: "https://api.bunny.net", Description: "back"},
		}
		merged, report := Merge(local, upstream, MergeOpts{PreserveDeprecated: true})
		if len(merged.Endpoints) != 1 {
			t.Fatalf("expected 1 endpoint, got %d", len(merged.Endpoints))
		}
		if merged.Endpoints[0].Deprecated {
			t.Fatalf("expected Deprecated cleared, got %#v", merged.Endpoints[0])
		}
		if len(report.UndeprecatedAgain) != 1 {
			t.Fatalf("expected 1 undeprecated-again, got %d", len(report.UndeprecatedAgain))
		}
	*/
}

// TestMerge_IdentityIsTriple pins CONT-04: merge identity is the triple
// (method, path, base_url). Same path on different base URLs (e.g.,
// stream vs storage) are distinct entries.
func TestMerge_IdentityIsTriple(t *testing.T) {
	t.Skip("RED — turns GREEN in 02-03 (contract-merge)")
	/*
		local := Default()
		local.Endpoints = []Endpoint{
			{Method: "GET", Path: "/zone", BaseURL: "https://video.bunnycdn.com", KeyScope: "stream"},
		}
		upstream := Default()
		upstream.Endpoints = []Endpoint{
			{Method: "GET", Path: "/zone", BaseURL: "https://storage.bunnycdn.com", KeyScope: "storage"},
		}
		merged, _ := Merge(local, upstream, MergeOpts{})
		if len(merged.Endpoints) != 2 {
			t.Fatalf("expected 2 endpoints (different base_url = different entry), got %d: %#v", len(merged.Endpoints), merged.Endpoints)
		}
	*/
}
