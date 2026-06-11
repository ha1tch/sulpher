# sulpher — Cypher parser for Go
# Copyright (c) 2026 haitch — Apache 2.0

# ── toolchain ─────────────────────────────────────────────────────────────────

GO      := go
GOFLAGS := -count=1

# ── version ───────────────────────────────────────────────────────────────────

VERSION := $(shell cat VERSION)

# ── targets ───────────────────────────────────────────────────────────────────

.PHONY: all build test test-verbose test-integration bench lint vet clean \
        sync-version release-check release example

all: build test

## sync-version: copy VERSION into pkg/version/version.txt (required before build)
sync-version:
	cp VERSION pkg/version/version.txt

## build: compile all packages
build: sync-version
	$(GO) build ./...

## test: run the full test suite
test:
	$(GO) test $(GOFLAGS) ./...

## test-verbose: run tests with verbose output
test-verbose:
	$(GO) test $(GOFLAGS) -v ./...

## test-integration: run only the corpus integration tests
test-integration:
	$(GO) test $(GOFLAGS) -v ./parser/... -run TestCorpusIntegration

## test-samples: run per-file corpus subtests
test-samples:
	$(GO) test $(GOFLAGS) -v ./parser/... -run TestCorpusSamples

## bench: run parser benchmarks
bench:
	$(GO) test -bench=. -benchmem -benchtime=3s ./parser/...

## vet: run go vet
vet:
	$(GO) vet ./...

## lint: run staticcheck (install with: go install honnef.co/go/tools/cmd/staticcheck@latest)
lint:
	staticcheck ./...

## example: build and run the example program
example:
	$(GO) run ./cmd/example/

## release-check: verify everything is clean and passing before a release
release-check: sync-version vet test test-integration
	@echo ""
	@echo "All checks passed for v$(VERSION)."
	@echo "Run 'make release' when ready."

## release: tag and push a release (calls scripts/release.sh)
release: release-check
	@scripts/release.sh $(VERSION)

## clean: remove build artefacts
clean:
	$(GO) clean ./...

# ── help ──────────────────────────────────────────────────────────────────────

## help: print this message
help:
	@echo "sulpher v$(VERSION)"
	@echo ""
	@grep -E '^## ' Makefile | sed 's/## /  make /'
