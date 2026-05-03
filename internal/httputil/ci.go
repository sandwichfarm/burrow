package httputil

// IsCI reports whether the current environment looks like a CI runner.
//
// Per STAB-06, only the literal string "true" in CI or GITHUB_ACTIONS counts;
// values like "1" or "yes" are intentionally rejected. CI providers that set
// CI=true (Travis, CircleCI, etc.) are matched by the CI clause; the explicit
// GITHUB_ACTIONS clause is a backstop for runners that set only that variable.
//
// A nil env returns false.
//
// NOTE: 01-06 (credential warnings) defines a SEPARATE IsCI in
// internal/credentials/ci.go. The two implementations are identical 5-line
// truth tables; the duplication avoids a cross-package import. If a third
// consumer emerges, promote to internal/envutil.
func IsCI(env func(string) string) bool {
	if env == nil {
		return false
	}
	return env("CI") == "true" || env("GITHUB_ACTIONS") == "true"
}
