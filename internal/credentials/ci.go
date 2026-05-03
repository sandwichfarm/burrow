package credentials

// IsCI reports whether the current environment looks like a CI runner.
// Per STAB-06: only the literal string "true" in CI or GITHUB_ACTIONS
// counts. Other CI providers that set CI=true (Travis, CircleCI, etc.)
// are matched by the CI=true clause.
//
// Note: a copy of this helper exists in internal/httputil/ci.go to
// avoid a cross-package import. See research Open Questions §2.
func IsCI(env func(string) string) bool {
	if env == nil {
		return false
	}
	return env("CI") == "true" || env("GITHUB_ACTIONS") == "true"
}
