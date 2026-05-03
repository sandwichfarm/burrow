package credentials

import "testing"

// TestIsCI_TruthTable pins the STAB-06 contract for the IsCI helper. The
// helper does not exist yet; Wave 1 (06-credential-warnings) introduces it
// in internal/credentials/ci.go per orchestrator decision (D-IsCI-Location).
//
// Truth table to encode when IsCI exists:
//   - nil env                  → false
//   - both unset               → false
//   - CI=true                  → true
//   - GITHUB_ACTIONS=true      → true
//   - both true                → true
//   - CI=garbage               → false
//   - CI=1                     → false (only literal "true" qualifies)
func TestIsCI_TruthTable(t *testing.T) {
	t.Parallel()
	t.Skip("RED: IsCI introduced in Wave 1 (06-credential-warnings); 01-06 Task 1 turns GREEN.")
}
