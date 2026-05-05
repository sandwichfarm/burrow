# Plan 02-05 — BaseURLFor + Per-Service Env Vars + Unified Scan

**Phase:** 02-contract-bundling-key-scope
**Plan:** 05
**Status:** complete
**Completed:** 2026-05-04
**Tasks:** 3/3
**Duration:** ~7 min (across 2 sessions due to mid-plan agent quota exhaustion)

## Objective

Add `internal/bunny/baseurl.go` with `BaseURLFor` per-service base URL precedence chain (5 steps). Export `EnvStreamBaseURL` / `EnvStorageBaseURL` constants for 02-06 doctor reporting. Wire `endpoints call` to use `BaseURLFor` and unify the contract scan (replaces 02-04's gated `matchedEndpoint` capture with unconditional scan; removes `explicitBaseURL` variable).

## Outcomes

### Task 1 — `internal/bunny/baseurl.go` (commit `8e6fa0c`)

- New `BaseURLFor(flagBaseURL string, ep contracts.Endpoint, env func(string)string, fallback string) string` implementing 5-step precedence chain (most specific wins):
  1. `flagBaseURL` (per-call `--base-url` flag value, if non-empty)
  2. service-specific env: `BURROW_STREAM_BASE_URL` if `ep.KeyScope == "stream"`; `BURROW_STORAGE_BASE_URL` if `ep.KeyScope == "storage"`
  3. `ep.BaseURL` if non-empty
  4. global `BURROW_BASE_URL` env
  5. `fallback` arg (caller passes `cfg.BaseURL` from resolved config; ultimately defaults to `https://api.bunny.net`)
- Exported constants: `EnvStreamBaseURL = "BURROW_STREAM_BASE_URL"`, `EnvStorageBaseURL = "BURROW_STORAGE_BASE_URL"`. Existing `EnvBaseURL` preserved.
- Default constants: `DefaultAccountBaseURL = "https://api.bunny.net"`. Stream/Storage hostnames documented in code comments for 02-06 doctor surface but not exported as defaults (they ride on the contract's `base_url` field, not a hardcoded default).

### Task 2 — `internal/bunny/baseurl_test.go` (commit `42a21ca`)

- All 3 RED `TestBaseURLFor_*` stubs from 02-00 turned GREEN: `TestBaseURLFor_PrecedenceChain`, `TestBaseURLFor_StreamScopeHonored`, `TestBaseURLFor_StorageScopeHonored`.
- Each test passes a stub `env func(string)string` to avoid touching real OS env.

### Task 3 — `internal/burrow/endpoints_cmd.go` refactor (commit `ff9083d`)

- Removed `explicitBaseURL` variable; replaced gated `if !explicitBaseURL { ... }` block with unconditional contract scan.
- Set `effectiveBaseURL = bunny.BaseURLFor(callBaseURL, *matchedEndpoint OR Endpoint{}, a.Env, cfg.BaseURL)`.
- 02-04's `matchedEndpoint` capture preserved; scope/deprecated warning logic still works because `matchedEndpoint` is now set unconditionally (or stays nil if no endpoint matched).
- Existing `TestEndpointsCall_PerServiceEnv_StreamRoutes` and `TestEndpointsCall_PerServiceEnv_StorageRoutes` (already non-skipped from 02-00 scaffolding) now pass without modification — the refactor proves the wiring is correct.

## Commits

- `8e6fa0c`: feat(02-05): add bunny.BaseURLFor + KeyScope + service base-URL constants
- `42a21ca`: test(02-05): turn 3 TestBaseURLFor_* RED stubs GREEN
- `ff9083d`: feat(02-05): wire endpoints call to bunny.BaseURLFor + unify scan

## Verification

- `go build ./...` — clean
- `go test -count=1 -race ./...` — all 11 packages PASS (no regressions)
- `go test -count=1 ./internal/bunny/... -run TestBaseURLFor` — 3/3 GREEN
- `go test -count=1 ./internal/burrow/... -run TestEndpointsCall_PerServiceEnv` — 2/2 GREEN
- `gofmt -l internal/bunny/ internal/burrow/endpoints_cmd.go internal/burrow/endpoints_cmd_test.go` — empty (no new gofmt drift; pre-existing `internal/bunny/client.go` drift remains in deferred-items)

## Requirements Marked Complete

- **CONT-06**: per-service base URL overrides via `BURROW_STREAM_BASE_URL` / `BURROW_STORAGE_BASE_URL` honored without affecting global `BURROW_BASE_URL`.

## Deviations

None from plan intent. Mid-plan agent quota exhaustion required orchestrator-side completion of Task 3 (commit + SUMMARY) but no logic changed.

## Files Modified

- `/home/sandwich/Develop/burrow/internal/bunny/baseurl.go` (new)
- `/home/sandwich/Develop/burrow/internal/bunny/baseurl_test.go` (RED → GREEN)
- `/home/sandwich/Develop/burrow/internal/burrow/endpoints_cmd.go` (scan unified)
- `/home/sandwich/Develop/burrow/.planning/phases/02-contract-bundling-key-scope/02-05-SUMMARY.md` (this file)
