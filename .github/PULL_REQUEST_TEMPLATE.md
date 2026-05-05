## Summary

<!-- Briefly describe what this PR does and why. Link any related issues with "Fixes #N" or "Refs #N". -->

## Changes

<!-- Bullet list of the substantive changes. Skip noise (formatting-only, generated files). -->

-

## Test plan

<!-- How did you verify this works? Paste relevant `go test` output if non-trivial. -->

-

## Checklist

- [ ] Tests added or updated (`make test` passes locally)
- [ ] `gofmt -l . | (! grep .)` is clean
- [ ] `go vet ./...` is clean
- [ ] `CHANGELOG.md` updated under `## [Unreleased]` for any user-visible change (skip for internal refactors / docs-only)
- [ ] Commit messages follow [Conventional Commits](https://www.conventionalcommits.org/) (e.g. `feat(scope): ...`, `fix(scope): ...`, `docs:`, `test:`)
- [ ] No new runtime dependencies added (build-time tools in `tools.go` with `//go:build tools` are OK; see [`CONTRIBUTING.md`](../CONTRIBUTING.md))

## Notes for reviewers

<!-- Anything specific to call out — design tradeoffs, follow-ups, etc. -->
