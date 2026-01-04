package scrape

import "testing"

func TestExtractEndpoints(t *testing.T) {
	t.Parallel()

	html := `
<pre>
GET /pullzone
post /storagezone/123
</pre>
`
	eps := ExtractEndpoints(html, "https://docs.example.test")
	if len(eps) != 2 {
		t.Fatalf("expected 2 endpoints, got %d", len(eps))
	}
	if eps[0].Method == "" || eps[0].Path == "" {
		t.Fatalf("expected populated endpoints: %#v", eps[0])
	}
}

