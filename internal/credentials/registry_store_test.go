package credentials

import "testing"

func TestParseRegQuery(t *testing.T) {
	t.Parallel()

	out := `
HKEY_CURRENT_USER\\Software\\burrow
    BunnyApiKey    REG_SZ    ABCDEF==
`
	v, ok := parseRegQuery(out, "BunnyApiKey")
	if !ok {
		t.Fatalf("expected ok")
	}
	if v != "ABCDEF==" {
		t.Fatalf("unexpected value: %q", v)
	}
}

