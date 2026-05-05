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
	// Manpage generation. Imported by cmd/burrow-manpages/main.go and
	// invoked via `make manpages`.
	//
	// burrow uses the stdlib `flag` package (not cobra) and walks its own
	// cli.Command tree directly to construct mango.Commands — neither
	// mango-cobra nor mango/mflag are referenced in the call site.
	_ "github.com/muesli/mango"
	_ "github.com/muesli/roff"
)
