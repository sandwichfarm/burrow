//go:build linux

package burrow

import (
	"context"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// probeUnshare returns nil if `unshare -rn true` succeeds within 2s.
// Returns an error otherwise (sandbox restrictions, missing binary,
// distro disabling unprivileged user namespaces, etc.). Tests call
// t.Skip when this returns non-nil — the offline guarantee is still
// proven by the panicTransport-injection unit test in 04-01; this
// file is a defense-in-depth assertion at the kernel boundary.
func probeUnshare(t *testing.T) error {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "unshare", "-rn", "true")
	return cmd.Run()
}

// buildBurrowBinary compiles `cmd/burrow` into t.TempDir()/burrow and
// returns the absolute path. Fails the test on build error. The build
// is excluded from the latency budget — only the `unshare` invocation
// is measured by the test that calls this helper.
func buildBurrowBinary(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	binPath := filepath.Join(dir, "burrow")
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	// The test's working directory is the package dir
	// (internal/burrow), so cmd/burrow lives at ../../cmd/burrow.
	cmd := exec.CommandContext(ctx, "go", "build", "-o", binPath, "../../cmd/burrow")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("failed to build burrow binary: %v\n%s", err, out)
	}
	return binPath
}

// TestCompletion_OfflineUnshareLatency_Bash asserts that
// `burrow completion bash` exits 0 in under 200ms when run inside a
// fresh user+net namespace (no networking possible). Defends D-06 at
// the kernel level: any future code path that opens a socket during
// completion script emission will fail this test loudly.
func TestCompletion_OfflineUnshareLatency_Bash(t *testing.T) {
	if err := probeUnshare(t); err != nil {
		t.Skipf("unshare -rn unavailable on this host: %v (test requires Linux user+net namespace support)", err)
	}
	binPath := buildBurrowBinary(t)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	start := time.Now()
	cmd := exec.CommandContext(ctx, "unshare", "-rn", binPath, "completion", "bash")
	out, err := cmd.CombinedOutput()
	elapsed := time.Since(start)

	if err != nil {
		t.Fatalf("`unshare -rn burrow completion bash` failed: %v\noutput:\n%s", err, out)
	}
	if elapsed > 200*time.Millisecond {
		t.Fatalf("completion bash took %v under unshare -rn, exceeds 200ms budget (TEST-08)", elapsed)
	}
	if len(out) == 0 || !strings.Contains(string(out), "complete -F _burrow burrow") {
		t.Fatalf("expected bash completion script in stdout; got %d bytes:\n%s", len(out), out)
	}
}

// TestCompletion_OfflineUnshareLatency_InternalComplete asserts that
// `burrow __complete endpoints` exits 0 in under 200ms inside a fresh
// user+net namespace. The bundled-fallback contract path is the
// deepest data path this command can take; it must remain offline by
// construction. Any future change that tries to refresh the contract
// over the network during completion will fail this test loudly.
func TestCompletion_OfflineUnshareLatency_InternalComplete(t *testing.T) {
	if err := probeUnshare(t); err != nil {
		t.Skipf("unshare -rn unavailable on this host: %v (test requires Linux user+net namespace support)", err)
	}
	binPath := buildBurrowBinary(t)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	start := time.Now()
	cmd := exec.CommandContext(ctx, "unshare", "-rn", binPath, "__complete", "endpoints")
	out, err := cmd.CombinedOutput()
	elapsed := time.Since(start)

	if err != nil {
		t.Fatalf("`unshare -rn burrow __complete endpoints` failed: %v\noutput:\n%s", err, out)
	}
	if elapsed > 200*time.Millisecond {
		t.Fatalf("__complete endpoints took %v under unshare -rn, exceeds 200ms budget (TEST-08)", elapsed)
	}
	// Bundled contract has 202 endpoints → expect plenty of lines.
	lines := strings.Split(strings.TrimRight(string(out), "\n"), "\n")
	if len(lines) < 100 {
		t.Fatalf("__complete endpoints produced %d lines, expected >= 100 (bundled contract should be reachable offline)", len(lines))
	}
}
