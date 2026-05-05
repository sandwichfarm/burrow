---
status: partial
phase: 02-contract-bundling-key-scope
source: [02-VERIFICATION.md]
started: 2026-05-04
updated: 2026-05-04
---

## Current Test

[awaiting human testing]

## Tests

### 1. Live `burrow contracts sync` against real Bunny.net docs (CONT-04)
expected: User-defined entries preserved; upstream changes surface stderr warnings; no spurious deprecation cascades; merged contract is reasonable.
result: [pending]
how_to_test: |
  1. Start with on-disk contract at `~/.config/burrow/contract.json` (e.g., `cp <bundled-export> ~/.config/burrow/contract.json`).
  2. Add a user-defined entry: edit JSON to insert an endpoint with `"user_defined": true` and a path that doesn't exist upstream.
  3. Run `burrow contracts sync` and capture stderr.
  4. Confirm: user_defined entry survives in the output; any upstream/local conflicts produce stderr warnings; deprecated entries (if any) are flagged not deleted.
  5. Diff the contract before/after; assess merge quality.

### 2. Network-isolated `burrow doctor` (CONT-07)
expected: 3 ✗ marks on connectivity (api.bunny.net, video.bunnycdn.com, storage.bunnycdn.com); doctor exits 0 within ~5s; no hangs.
result: [pending]
how_to_test: |
  Pick one of:
  - `unshare -n burrow doctor` (Linux, requires root or user namespace)
  - Disconnect Wi-Fi/Ethernet, then `burrow doctor`
  - Block via firewall: `sudo iptables -A OUTPUT -d api.bunny.net -j DROP` (cleanup after)
  Confirm: 3 connectivity probe failures shown; total elapsed wall time ≤6s; doctor exits 0 (aggregate-report mode).

### 3. Bundled contract regeneration pipeline (CONT-02 maintainer workflow)
expected: Running the regen step against the 5 official OpenAPI specs produces an updated `internal/contracts/data/contract.json` with ≥80 endpoints across PullZone, Storage Zone, Stream, Statistics, Purge, DNS; sources block has 5 entries; rebuild succeeds; bundled tests pass.
result: [pending]
how_to_test: |
  Maintainer-only workflow (refine in Phase 5 CONTRIBUTING.md):
  1. Fetch all 5 specs (URLs in 02-RESEARCH.md and 02-01-SUMMARY.md).
  2. Run `burrow contracts import-openapi <spec_file> --merge` per spec into a working contract file.
  3. Replace `internal/contracts/data/contract.json` with the merged result.
  4. `go test -count=1 -race ./...` should still pass; bundled count should be ≥80.
  5. Commit with message "data(contracts): regenerate bundled contract from <date> Bunny specs".

## Summary

total: 3
passed: 0
issues: 0
pending: 3
skipped: 0
blocked: 0

## Gaps

None — all functional gaps closed by 02-07. Remaining items are inherently manual (live network, maintainer workflow).
