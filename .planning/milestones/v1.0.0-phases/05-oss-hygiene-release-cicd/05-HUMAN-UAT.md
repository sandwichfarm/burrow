---
status: partial
phase: 05-oss-hygiene-release-cicd
source: [05-VERIFICATION.md]
started: 2026-05-05T10:50:00Z
updated: 2026-05-05T10:50:00Z
---

## Current Test

[awaiting human testing]

## Tests

### 1. Maintainer creates the sandwich/homebrew-tap GitHub repo
expected: Repository sandwich/homebrew-tap exists with main branch; HOMEBREW_TAP_GITHUB_TOKEN PAT scoped to push there
result: [pending]

### 2. Maintainer creates AUR account, registers SSH key, configures AUR_KEY GitHub secret
expected: AUR account exists; SSH key registered; AUR_KEY secret holds the matching private key; ssh aur@aur.archlinux.org succeeds
result: [pending]

### 3. Maintainer creates sandwich/scoop-bucket repo (or PAT with auto-create scope) and configures SCOOP_GITHUB_TOKEN
expected: Repository sandwich/scoop-bucket exists OR PAT has repo-create scope; first release populates the bucket
result: [pending]

### 4. Maintainer enables branch protection on main per CONTRIBUTING.md
expected: Settings → Branches → main shows the rule with the 8 required status checks (test (Go 1.21/1.22 on ubuntu/macos/windows-latest), lint (golangci-lint), vuln (govulncheck))
result: [pending]

### 5. End-to-end goreleaser dry-run before tagging v1.0.0
expected: `goreleaser release --snapshot --clean --skip=publish,sign` produces 6 binaries (linux/darwin/windows × amd64/arm64); archives, checksums.txt, and *.sbom.json present in dist/
result: [pending]

### 6. Tag v1.0.0 and observe end-to-end release pipeline
expected: GitHub release page lists 6 archives + checksums.txt + 6 *.sbom.json + 6 *.sig + 6 *.crt; `brew install sandwich/tap/burrow`, `yay -S burrow-bin`, `scoop install burrow` each yield a working binary on respective platforms
result: [pending]

### 7. Verify cosign signature on a published archive
expected: `cosign verify-blob --certificate-identity-regexp 'https://github\.com/sandwich/burrow/' --certificate-oidc-issuer 'https://token.actions.githubusercontent.com' burrow_*.tar.gz` reports "Verified OK"
result: [pending]

### 8. Substitute YYYY-MM-DD placeholder in CHANGELOG.md before tagging v1.0.0
expected: CHANGELOG.md `## [1.0.0] - YYYY-MM-DD` line replaced with the actual release date (REVIEW CR-08 info-level)
result: [pending]

## Summary

total: 8
passed: 0
issues: 0
pending: 8
skipped: 0
blocked: 0

## Gaps
