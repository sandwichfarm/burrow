# Phase 03 Deferred Items

Out-of-scope discoveries logged during plan execution per SCOPE BOUNDARY rule.

## From 03-04 (color-and-no-color)

### Build conflict: `internal/burrow/debug.go` vs `internal/burrow/phase3_placeholders.go`

**Status:** Not caused by 03-04. Owned by parallel-running 03-05 executor.

**Detected:** 2026-05-04 during full-tree `go build ./...` after 03-04 implementation.

**Symptom:**
```
internal/burrow/phase3_placeholders.go:23:6: DebugTransport redeclared in this block
        internal/burrow/debug.go:20:6: other declaration of DebugTransport
internal/burrow/phase3_placeholders.go:32:26: method DebugTransport.RoundTrip already declared at internal/burrow/debug.go:58:26
internal/burrow/phase3_placeholders.go:43:6: redactHeaders redeclared in this block
        internal/burrow/debug.go:40:6: other declaration of redactHeaders
```

**Cause:** A parallel 03-05 executor created `internal/burrow/debug.go` (still untracked at that time) with real `DebugTransport` and `redactHeaders` definitions, while the 03-00 RED-stubbed versions in `internal/burrow/phase3_placeholders.go` still exist. Resolution belongs to 03-05's commit sequence — that plan should remove or modify the stubs in `phase3_placeholders.go` when it lands `debug.go`.

**Action by 03-04:** None. The 03-04 plan owns ONLY `internal/format/color.go` and `internal/format/color_test.go`; both files build cleanly in isolation (`go build ./internal/format/...` passes, `go test ./internal/format/... -count=1` is green). Per the SCOPE BOUNDARY rule in execute-plan.md ("Only auto-fix issues DIRECTLY caused by the current task's changes"), this is logged here for 03-05 to resolve.

**Verification 03-04 still satisfies its plan gates:**
- `grep -q "func IsTTY" internal/format/color.go && grep -q "func ColorEnabled" internal/format/color.go && grep -q "ModeCharDevice" internal/format/color.go` → all match
- `go test ./internal/format/... -run '^TestColor_' -count=1` → `ok  github.com/sandwich/burrow/internal/format`
- `gofmt -l internal/format/color.go internal/format/color_test.go` → empty
- `! grep -rn "x/term" internal/format/*.go | grep -v "_test.go" | grep -v "//"` → empty (only comments mention x/term to explain its absence)
