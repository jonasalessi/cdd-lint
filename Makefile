.PHONY: setup check build test test-scripts cover lint lint-workflows fmt check-literals

# The TypeScript analyzer embeds Tree-sitter through cgo; a C compiler is required.
export CGO_ENABLED = 1

GOLANGCI_LINT_VERSION = v2.15.0
GOLANGCI_LINT = bin/golangci-lint
ACTIONLINT_VERSION = v1.7.12

# The date is the commit time, not the build time, so two builds of one commit
# get the same version line.
VERSION ?= $(shell scripts/version.sh || echo v0.0.0-dev)
COMMIT  ?= $(shell git rev-parse --short=7 HEAD 2>/dev/null || echo none)
DATE    ?= $(shell TZ=UTC0 git log -1 --format=%cd --date=format-local:%Y-%m-%dT%H:%M:%SZ 2>/dev/null || echo unknown)
LDFLAGS  = -X github.com/jonasalessi/cdd-lint/cmd.version=$(VERSION) \
           -X github.com/jonasalessi/cdd-lint/cmd.commit=$(COMMIT) \
           -X github.com/jonasalessi/cdd-lint/cmd.date=$(DATE)

## setup: configure the local clone (installs the git hooks in .githooks)
setup:
	git config core.hooksPath .githooks
	chmod +x .githooks/*
	@echo "Git hooks installed from .githooks/"

## check: the definition of done — build, test, lint, and every Go file already gofmt-clean
check: build test test-scripts lint
	@unformatted=$$(gofmt -l .); if [ -n "$$unformatted" ]; then \
		echo "gofmt would change these files; run make fmt:"; \
		echo "$$unformatted"; \
		exit 1; \
	fi

## build: compile the cdd binary into bin/ with version info injected
build:
	go build -ldflags "$(LDFLAGS)" -o bin/cdd ./cmd/cdd

## test: run every test with the race detector on
test:
	go test ./... -race

## test-scripts: test the shell scripts (SemVer tag check, build version, Homebrew formula, install script, pipeline-reader guard; the guard needs jq)
test-scripts:
	sh scripts/version_test.sh
	sh scripts/homebrew-formula_test.sh
	sh scripts/install_test.sh
	sh .claude/hooks/pipeline-reader-guard_test.sh

## cover: run the tests and print per-function coverage
cover:
	go test ./... -race -coverprofile=coverage.out
	go tool cover -func=coverage.out

## lint: run golangci-lint (auto-installed into bin/), the vocabulary literal check and the workflow check
lint: check-literals lint-workflows $(GOLANGCI_LINT)
	$(GOLANGCI_LINT) run

## lint-workflows: check the GitHub workflows with actionlint
lint-workflows:
	go run github.com/rhysd/actionlint/cmd/actionlint@$(ACTIONLINT_VERSION)

$(GOLANGCI_LINT):
	curl -sSfL https://golangci-lint.run/install.sh | sh -s -- -b bin $(GOLANGCI_LINT_VERSION)

## fmt: rewrite every Go file with gofmt
fmt:
	gofmt -l -w .

## check-literals: vocabulary ids (languages, items, modes, formats) may only be spelled out in
## vocabulary.go and the language spec files, and language tables only in the language dirs
check-literals:
	go test ./internal/languages -count=1 -run '^TestLiterals$$'
