GO := go
GOTOOLCHAIN ?= go1.26.3
export GOTOOLCHAIN
PREFIX ?= $(HOME)/.local
DEV_ROOT ?= _workspace
GO_BUILD_CACHE := $(CURDIR)/$(DEV_ROOT)/go-build-cache
GOLANGCI_LINT_CACHE := $(CURDIR)/$(DEV_ROOT)/golangci-lint-cache
COVERAGE_OUT ?= /tmp/iris-coverage.out

.PHONY: build install uninstall fmt test test-integration test-bridge test-systemd test-coverage lint lint-strict check verify docs-check check-go-style check-package-readmes contracts-check acceptance-check test-install clean-dev

build:
	@CGO_ENABLED=0 $(GO) build -trimpath -buildvcs=false -ldflags=-buildid= -o $(DEV_ROOT)/bin/iris .

install: build
	@python3 scripts/install.py install --prefix "$(PREFIX)" --binary "$(CURDIR)/$(DEV_ROOT)/bin/iris"

uninstall:
	@python3 scripts/install.py uninstall --prefix "$(PREFIX)"

fmt:
	@$(GO) fmt ./...

test:
	@$(GO) test ./...

test-integration:
	@$(GO) test -tags=integration ./internal/iris -run '^TestProcess' -count=1

test-systemd:
	@$(GO) test -v -tags=systemd ./internal/iris -run '^TestSystemd' -count=1 -timeout=2m

test-bridge:
	@$(GO) test -v -tags=bridge ./internal/iris -run '^TestBridgeLive' -count=1 -timeout=5m

test-coverage:
	@$(GO) test -coverprofile=$(COVERAGE_OUT) ./...
	@$(GO) tool cover -func=$(COVERAGE_OUT)

lint:
	@scripts/check-go-func-signatures.sh
	@scripts/check-package-readmes.sh
	@golangci-lint run ./...

lint-strict:
	@scripts/check-go-func-signatures.sh
	@scripts/check-package-readmes.sh
	@golangci-lint run --timeout=5m ./...

check-go-style:
	@scripts/check-go-func-signatures.sh

check-package-readmes:
	@scripts/check-package-readmes.sh

check: fmt check-go-style test

contracts-check:
	@$(GO) run ./scripts/iris-check contracts

acceptance-check:
	@$(GO) run ./scripts/iris-check acceptance

test-install:
	@python3 scripts/test-install.py

verify: lint-strict test contracts-check acceptance-check test-install

docs-check:
	@files="$$(git ls-files --cached --others --exclude-standard '*.md')"; test -n "$$files"; for document in $$files; do test -s "$$document"; done
	@files="$$(git ls-files --cached --others --exclude-standard '*.md')"; if grep -nE '[[:blank:]]+$$' $$files; then exit 1; fi

clean-dev:
	@rm -rf $(DEV_ROOT)
