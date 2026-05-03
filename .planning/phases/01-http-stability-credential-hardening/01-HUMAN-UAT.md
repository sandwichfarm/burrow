---
status: partial
phase: 01-http-stability-credential-hardening
source: [01-VERIFICATION.md]
started: 2026-05-03
updated: 2026-05-03
---

## Current Test

[awaiting human testing]

## Tests

### 1. End-to-end 100 MB streaming truncation (STAB-01 / Success Criterion 1)
expected: Running `burrow api GET /large.bin` against an HTTP server streaming a >100 MB body exits non-zero with a clear truncation error referencing `ErrTruncated`. No OOM. Memory usage stays well under 200 MB.
result: [pending]
how_to_test: |
  1. Create a test directory and a 200 MB random file:
     ```
     mkdir -p /tmp/burrow-uat && cd /tmp/burrow-uat
     dd if=/dev/urandom of=large.bin bs=1M count=200
     ```
  2. Start a local HTTP server: `python3 -m http.server 8000`
  3. From another terminal, run:
     `BURROW_BASE_URL=http://localhost:8000 burrow api GET /large.bin > /dev/null`
  4. Confirm: exit code non-zero, stderr mentions truncation, no memory blowup (`top` or `htop` while running shows burrow stays small).

### 2. GitHub Actions macOS Keychain auto-skip (STAB-06 / Success Criterion 4)
expected: A workflow run on a GitHub Actions macOS runner with `BUNNY_API_KEY` set in env shows no Keychain prompts/dialogs in the log; `burrow doctor` output reports CI mode and recommends `BUNNY_API_KEY`.
result: [pending]
how_to_test: |
  Depends on Phase 5 (CI/CD setup) — once `.github/workflows/ci.yml` runs on macos-latest with the burrow binary:
  1. Add a step that runs `burrow doctor`
  2. Inspect the run log for "CI mode detected" or equivalent notice referencing BUNNY_API_KEY
  3. Confirm no Keychain dialog/prompt appears in the macOS runner log
  4. Confirm authenticated commands work using only the `BUNNY_API_KEY` env var
gates: depends_on_phase_5

### 3. Empirical Bunny rate-limit threshold validation (STAB-02 Risk)
expected: Sustained burst of ~30 concurrent `burrow api` calls against a real Bunny.net account does NOT trigger 429 spirals or account warnings. Default 5 req/s + burst 10 are conservative enough.
result: [pending]
how_to_test: |
  Requires: live Bunny.net test account + valid API key set via `burrow auth login`.
  1. Pick a low-cost read endpoint (e.g., `/pullzone`).
  2. Run a 30-call burst: `for i in {1..30}; do burrow api GET /pullzone & done; wait`
  3. Observe: do all 30 succeed? Are any 429s smoothly retried (not surfaced as errors)? Does Bunny dashboard show any unusual rate-limit alerts in the next 24h?
  4. If 429s are surfaced or account is warned, lower default `BURROW_RATE_LIMIT` and rerun. Document the working threshold in CHANGELOG once Phase 5 lands.
gates: requires_live_bunny_account

## Summary

total: 3
passed: 0
issues: 0
pending: 3
skipped: 0
blocked: 0

## Gaps

- **Defense-in-depth (non-blocking):** `internal/burrow/scrape_cmd.go` lines 115 and 219 use bare `&http.Client{Timeout: 30 * time.Second}` fallbacks without `httputil.NewTransport`. Production path via `NewApp` always sets `deps.HTTP` with the proper transport, so users never hit this fallback. Recommend folding the 5-line fix into a future hygiene cleanup or Phase 5 polish.
- **Pre-existing gofmt drift (out-of-scope):** 14 files have trailing-blank-line/alignment drift that pre-dates Phase 1. CI gate `gofmt -l .` would currently fail; needs a hygiene sweep before v1 ships.
