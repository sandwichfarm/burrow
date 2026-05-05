# Deferred Items — Phase 05 (OSS Hygiene + Release + CI/CD)

Pre-existing issues observed during plan execution that are NOT in the scope of the
current plan and will not be auto-fixed by this executor (per gsd-executor scope rules).

## 05-06 Execution Run (2026-05-05)

### gofmt drift — system Go 1.26 vs project go directive 1.21

`gofmt -l .` (run with system Go 1.26.2) flags 15 source files as needing
re-formatting. The reported diff is the well-known trailing-blank-line normalization
that newer gofmt applies but Go 1.21's gofmt does not.

Files affected:
- cmd/burrow/main.go
- cmd/burrow-analyzer/main.go
- internal/bunny/client.go
- internal/burrow/contracts_import_openapi_test.go
- internal/burrow/http_mock_test.go
- internal/config/config_test.go
- internal/credentials/credentials.go
- internal/credentials/credentials_test.go
- internal/credentials/file_store_test.go
- internal/credentials/pass_store.go
- internal/credentials/registry_store_test.go
- internal/credentials/secret_tool_store.go
- internal/executil/runner.go
- internal/scrape/extract_test.go
- internal/scrape/queue.go

Why deferred:
- Not introduced by 05-06 (plan only adds tools.go + go.mod/go.sum updates).
- Project's `go directive` is 1.21; CI matrix (per 05-CONTEXT.md) runs Go 1.21
  and 1.22 — those toolchains' gofmt produces the existing format and pass
  `gofmt -l . | (! grep .)`.
- Plan 05-06 acceptance criterion is `gofmt -l tools.go` returns empty —
  satisfied (tools.go is gofmt-clean under both 1.21 and 1.26 gofmt).
- Re-formatting all 15 files would be a massive cross-cutting style change
  unrelated to REL-07; should be handled in a dedicated plan if/when burrow's
  go directive bumps to 1.22+.

Action: none for 05-06. Re-evaluate if/when go directive bumps.
