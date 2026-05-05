# Phase 02 Deferred Items

Items discovered during execution but out of scope for the current plan.


## Discovered during 02-01 (2026-05-04)

### Pre-existing gofmt issues (NOT introduced by 02-01)

The following files have gofmt issues that pre-date Phase 2 (committed in
the initial commit `9344bba`). They are out of scope for 02-01 (which only
touches `internal/contracts/`):

- cmd/burrow/main.go
- cmd/burrow-analyzer/main.go
- internal/bunny/client.go
- internal/burrow/contracts_import_openapi_test.go
- internal/burrow/http_mock_test.go
- internal/cli/cli_test.go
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

The issues are mostly trailing-newline differences (e.g., `cmd/burrow/main.go`
has a stray blank line at EOF). All are pre-existing per `git log -1 -- <file>`.

**Suggested fix:** run `gofmt -w .` in a dedicated cleanup commit (perhaps
during Phase 5 release prep). Not blocking 02-01.

## 02-05 deferred-items

**Pre-existing gofmt failures (out-of-scope):**
The following 16 files fail `gofmt -l .` but are NOT touched by 02-05:
- cmd/burrow/main.go
- cmd/burrow-analyzer/main.go
- internal/bunny/client.go
- internal/burrow/contracts_import_openapi_test.go
- internal/burrow/http_mock_test.go
- internal/cli/cli_test.go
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

These pre-date 02-05 and likely accumulated across earlier phases. Recommend a separate
"gofmt sweep" plan (or include in Phase 5 release prep) rather than blowing scope here.
## 02-06 Deferred (out of scope)

- gofmt -l reports pre-existing trailing-newline drift in:
  - cmd/burrow/main.go
  - cmd/burrow-analyzer/main.go
  - internal/bunny/client.go
  - internal/burrow/contracts_import_openapi_test.go
  - internal/burrow/http_mock_test.go
- All files trace back to first commit (9344bba); not caused by 02-06 work.
- Files added/modified by 02-06 are gofmt-clean.
