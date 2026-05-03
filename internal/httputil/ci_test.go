package httputil

import "testing"

func TestIsCI_TruthTable(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		env  func(string) string
		want bool
	}{
		{
			name: "nil env returns false",
			env:  nil,
			want: false,
		},
		{
			name: "both unset returns false",
			env:  func(string) string { return "" },
			want: false,
		},
		{
			name: "CI=true returns true",
			env: func(k string) string {
				if k == "CI" {
					return "true"
				}
				return ""
			},
			want: true,
		},
		{
			name: "GITHUB_ACTIONS=true returns true",
			env: func(k string) string {
				if k == "GITHUB_ACTIONS" {
					return "true"
				}
				return ""
			},
			want: true,
		},
		{
			name: "both true returns true",
			env: func(k string) string {
				if k == "CI" || k == "GITHUB_ACTIONS" {
					return "true"
				}
				return ""
			},
			want: true,
		},
		{
			name: "CI=false returns false",
			env: func(k string) string {
				if k == "CI" {
					return "false"
				}
				return ""
			},
			want: false,
		},
		{
			name: "CI=1 returns false (only literal true)",
			env: func(k string) string {
				if k == "CI" {
					return "1"
				}
				return ""
			},
			want: false,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := IsCI(tt.env)
			if got != tt.want {
				t.Fatalf("IsCI: want %v, got %v", tt.want, got)
			}
		})
	}
}
