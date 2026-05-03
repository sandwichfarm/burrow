package credentials

import "testing"

// TestIsCI_TruthTable pins the STAB-06 contract for the IsCI helper.
//
// Truth table:
//   - nil env                  → false
//   - both unset               → false
//   - CI=true                  → true
//   - GITHUB_ACTIONS=true      → true
//   - both true                → true
//   - CI=garbage               → false
//   - CI=1                     → false (only literal "true" qualifies)
func TestIsCI_TruthTable(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		env    func(string) string
		wantCI bool
	}{
		{
			name:   "nil env",
			env:    nil,
			wantCI: false,
		},
		{
			name:   "both unset",
			env:    func(string) string { return "" },
			wantCI: false,
		},
		{
			name: "CI=true",
			env: func(k string) string {
				if k == "CI" {
					return "true"
				}
				return ""
			},
			wantCI: true,
		},
		{
			name: "GITHUB_ACTIONS=true",
			env: func(k string) string {
				if k == "GITHUB_ACTIONS" {
					return "true"
				}
				return ""
			},
			wantCI: true,
		},
		{
			name: "both true",
			env: func(k string) string {
				if k == "CI" || k == "GITHUB_ACTIONS" {
					return "true"
				}
				return ""
			},
			wantCI: true,
		},
		{
			name: "CI=garbage",
			env: func(k string) string {
				if k == "CI" {
					return "garbage"
				}
				return ""
			},
			wantCI: false,
		},
		{
			name: "CI=1 (only literal 'true' qualifies)",
			env: func(k string) string {
				if k == "CI" {
					return "1"
				}
				return ""
			},
			wantCI: false,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := IsCI(tt.env)
			if got != tt.wantCI {
				t.Fatalf("IsCI() = %v, want %v", got, tt.wantCI)
			}
		})
	}
}
