# Deferred Items — Phase 01

Out-of-scope discoveries logged during execution. These are NOT fixed by the
current plan and should be addressed in a dedicated repo-hygiene plan or as
opportunistic cleanups in future phases.

## Pre-existing gofmt drift

Discovered during 01-00 Task 3 execution. The following files had gofmt
violations BEFORE Task 3 began (verified via `git stash` then re-running
`gofmt -l`); fixing them is out of scope per the SCOPE BOUNDARY rule:

- `internal/credentials/credentials.go` (trailing blank line)
- `internal/credentials/credentials_test.go` (trailing blank line)
- `internal/credentials/file_store_test.go`
- `internal/credentials/pass_store.go`
- `internal/credentials/registry_store_test.go`
- `internal/credentials/secret_tool_store.go`
- ~~`internal/burrow/commands.go` (import ordering: `flag` after `fmt`)~~ — fixed in 01-07 (file was being edited for Diagnostics warning text)
- `internal/burrow/contracts_import_openapi_test.go` (trailing blank line)
- ~~`internal/burrow/doctor_cmd.go` (trailing blank line)~~ — fixed in 01-07 (file was being edited for WARNING + CI notice)
- `internal/burrow/http_mock_test.go` (trailing blank line)
- ~~`internal/burrow/scrape_cmd.go` (struct tag/field alignment in `analyzerInput`)~~ — fixed in 01-06 (file was already being edited for BoundedRead migration)

**Recommendation:** Run `gofmt -w internal/` as a one-shot hygiene commit
between Wave 1 and Wave 2 of Phase 01, or fold into 01-07 (transport-wireup)
which already touches `commands.go` and `app.go`. CI's `gofmt -l .` gate will
fail until these are fixed.

**Status:** Logged, mostly not fixed (pre-existing, out of scope per SCOPE
BOUNDARY rule). 01-06 opportunistically fixed `scrape_cmd.go` because that
file was being modified anyway and the acceptance criterion required
`gofmt -l internal/burrow/scrape_cmd.go` to be empty.
