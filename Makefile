BINARY ?= burrow
PKG    ?= ./cmd/burrow

VERSION ?= dev
COMMIT  ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo none)
DATE    ?= $(shell date -u +%Y-%m-%dT%H:%M:%SZ)

LDFLAGS = -X main.version=$(VERSION) -X main.commit=$(COMMIT) -X main.date=$(DATE)

MAN_DIR ?= man/man1
MAN_FILE = $(MAN_DIR)/burrow.1

.PHONY: build test coverage install manpages clean-manpages

build:
	mkdir -p bin
	go build -ldflags '$(LDFLAGS)' -o bin/$(BINARY) $(PKG)

test:
	go test ./...

coverage:
	go test ./... -coverprofile=coverage.out
	go tool cover -func=coverage.out

install:
	go install -ldflags '$(LDFLAGS)' $(PKG)

manpages: $(MAN_FILE)

$(MAN_FILE): cmd/burrow-manpages/main.go
	mkdir -p $(MAN_DIR)
	go run ./cmd/burrow-manpages > $@

clean-manpages:
	rm -rf $(MAN_DIR)
