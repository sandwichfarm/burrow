package readme

import (
	"os"
	"testing"
)

// loadFixture reads a testdata file or fails the test. Centralised so each
// test stays focused on the behaviour under assertion.
func loadFixture(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatalf("loadFixture %q: %v", name, err)
	}
	return b
}

func TestSSR_WellFormed(t *testing.T) {
	t.Parallel()

	html := loadFixture(t, "wellformed.html")
	props, err := ParseInitialProps(html)
	if err != nil {
		t.Fatalf("ParseInitialProps: unexpected error: %v", err)
	}
	if len(props.APIDefinitions) == 0 {
		t.Fatalf("expected at least one APIDefinition, got 0")
	}
	if len(props.Sidebar) == 0 {
		t.Fatalf("expected at least one Sidebar section, got 0")
	}
}

// TestSSR_RegexFallback exercises the regex fallback path that 01-05 introduces
// (extractDataInitialPropsRegex). Until 01-05 lands the renamed fallback
// function, this test fails to compile; that is intentional RED state.
func TestSSR_RegexFallback(t *testing.T) {
	t.Parallel()

	html := loadFixture(t, "wellformed.html")
	raw, err := extractDataInitialPropsRegex(html)
	if err != nil {
		t.Fatalf("extractDataInitialPropsRegex: unexpected error: %v", err)
	}
	if len(raw) == 0 {
		t.Fatalf("expected non-empty SSR JSON via regex fallback, got 0 bytes")
	}
}

func TestSSR_MissingTag(t *testing.T) {
	t.Parallel()

	html := loadFixture(t, "missing_ssr.html")
	_, err := ParseInitialProps(html)
	if err == nil {
		t.Fatalf("expected error for missing ssr-props tag, got nil")
	}
}

func TestSSR_MalformedHTML(t *testing.T) {
	t.Parallel()

	html := loadFixture(t, "malformed.html")
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("ParseInitialProps panicked on malformed HTML: %v", r)
		}
	}()
	props, err := ParseInitialProps(html)
	// Either an error OR an empty result is acceptable; the contract is
	// "must not panic".
	if err == nil {
		// Empty/zero-value props on the fall-through path is also acceptable.
		_ = props
	}
}

func TestSSR_ShapeChangeWarning(t *testing.T) {
	t.Parallel()

	html := loadFixture(t, "shape_changed.html")
	raw, err := extractDataInitialProps(html)
	if err != nil {
		t.Fatalf("extractDataInitialProps: %v", err)
	}
	changed, got, err := CheckShape(raw)
	if err != nil {
		t.Fatalf("CheckShape: %v", err)
	}
	if !changed {
		t.Fatalf("expected shape change to be detected, got changed=false (hash=%s)", got)
	}
	if got == ExpectedShapeHash() {
		t.Fatalf("CheckShape reported changed but hashes match — internal contradiction")
	}
}

func TestShapeHash_StableAcrossContent(t *testing.T) {
	t.Parallel()

	a := []byte(`{"apiDefinitions":[{"x":1}],"sidebar":[],"document":{},"oasPublicUrl":"a","reqUrl":"b"}`)
	b := []byte(`{"apiDefinitions":[],"sidebar":[{"y":2}],"document":{"slug":"z"},"oasPublicUrl":"c","reqUrl":"d"}`)

	hashA, err := ShapeHash(a)
	if err != nil {
		t.Fatalf("ShapeHash(a): %v", err)
	}
	hashB, err := ShapeHash(b)
	if err != nil {
		t.Fatalf("ShapeHash(b): %v", err)
	}
	if hashA != hashB {
		t.Fatalf("ShapeHash should be stable across content changes:\n  a=%s\n  b=%s", hashA, hashB)
	}
}

func TestShapeHash_DetectsKeyAddRemove(t *testing.T) {
	t.Parallel()

	full := []byte(`{"apiDefinitions":[],"sidebar":[],"document":{},"oasPublicUrl":"","reqUrl":""}`)
	missing := []byte(`{"sidebar":[],"document":{},"oasPublicUrl":"","reqUrl":""}`) // dropped apiDefinitions
	added := []byte(`{"apiDefinitions":[],"sidebar":[],"document":{},"oasPublicUrl":"","reqUrl":"","migratedFlag":true}`)

	hashFull, err := ShapeHash(full)
	if err != nil {
		t.Fatalf("ShapeHash(full): %v", err)
	}
	hashMissing, err := ShapeHash(missing)
	if err != nil {
		t.Fatalf("ShapeHash(missing): %v", err)
	}
	hashAdded, err := ShapeHash(added)
	if err != nil {
		t.Fatalf("ShapeHash(added): %v", err)
	}

	if hashFull == hashMissing {
		t.Fatalf("ShapeHash should differ when a top-level key is removed (got %s for both)", hashFull)
	}
	if hashFull == hashAdded {
		t.Fatalf("ShapeHash should differ when a top-level key is added (got %s for both)", hashFull)
	}
}

// TestShapeHash_BakedHashMatchesFixture is the test-fails-once baseline-bake
// gate per 01-RESEARCH Pattern 6. On first run it MUST fail with the
// computed hash printed; the human (or 01-05 Task 3) copies the hex into the
// expectedShapeHash const in shape.go and subsequent runs pass.
func TestShapeHash_BakedHashMatchesFixture(t *testing.T) {
	t.Parallel()

	html := loadFixture(t, "wellformed.html")
	raw, err := extractDataInitialProps(html)
	if err != nil {
		t.Fatalf("extractDataInitialProps: %v", err)
	}
	got, err := ShapeHash(raw)
	if err != nil {
		t.Fatalf("ShapeHash: %v", err)
	}
	want := ExpectedShapeHash()
	if got != want {
		t.Fatalf("baked shape hash mismatch — copy this into expectedShapeHash const in shape.go:\n  got:  %q\n  want: %q", got, want)
	}
}
