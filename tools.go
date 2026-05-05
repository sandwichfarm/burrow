//go:build tools
// +build tools

// Package tools tracks build-time-only dependencies in go.mod.
//
// The //go:build tools constraint ensures this file is NEVER compiled
// into the production binary — it exists solely so `go mod tidy` does
// not prune the blank imports below. Each import here is a tool used
// during the build (e.g., `make manpages`) but absent from the runtime
// closure of cmd/burrow.
//
// See https://github.com/golang/go/issues/25922 for the canonical
// pattern used by sqlc, sqlboiler, mockgen, and many others.
package tools

import (
	// Manpage generation. Invoked via `go run github.com/muesli/mango/...`
	// from `make manpages` (see Makefile target wired in 05-08-PLAN.md).
	//
	// Import paths reflect upstream module layout (verified via
	// proxy.golang.org Q2-2026):
	//   - github.com/muesli/mango v0.2.0     — root + mflag subpackage
	//   - github.com/muesli/mango-cobra      — cobra adapter (separate module)
	//   - github.com/muesli/roff             — low-level roff/man writer
	//
	// burrow uses the stdlib `flag` package (not cobra) so `mflag` is the
	// active call site for `make manpages`. `mango-cobra` is included for
	// forward-compat if the CLI ever migrates to cobra; with the tools
	// build tag set, unused imports stay benign (excluded from runtime).
	_ "github.com/muesli/mango"
	_ "github.com/muesli/mango-cobra"
	_ "github.com/muesli/mango/mflag"
	_ "github.com/muesli/roff"
)
