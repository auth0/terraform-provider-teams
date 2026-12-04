NAME=teams
NAMESPACE=auth0
BINARY=terraform-provider-$(NAME)
VERSION?=0.1.0
OS_ARCH?=$(shell go env GOOS)_$(shell go env GOARCH)
INSTALL_PATH=$(HOME)/.terraform.d/plugins/registry.terraform.io/$(NAMESPACE)/$(NAME)/$(VERSION)/$(OS_ARCH)

GOLANGCI_LINT_VERSION?=v2.15.0

# FILTER — test name regex filter (e.g. FILTER=TestAccTenant_basic)
FILTER?=.
# PKG — package path filter (e.g. PKG=./internal/services/tenant/...)
PKG?=./...
# TIMEOUT — test timeout duration
TIMEOUT?=120s

default: fmt lint build

deps:
	@command -v golangci-lint >/dev/null 2>&1 || \
		(echo "Installing golangci-lint $(GOLANGCI_LINT_VERSION)..." && \
		go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION))

build:
	go build -ldflags "-X main.version=$(VERSION)" -o $(BINARY)

install: build
	mkdir -p $(INSTALL_PATH)
	mv $(BINARY) $(INSTALL_PATH)/

fmt:
	gofmt -s -w .

lint: deps
	golangci-lint run ./...

lint-fix: deps
	golangci-lint run --fix ./...

# Run tests in VCR replay mode (no network calls)
# Examples:
#   make test                                    — run all tests
#   make test FILTER=TestAccTenant_basic         — run one test
#   make test PKG=./internal/services/tenant/... — run one package
test:
	go test -race -cover -v -timeout=$(TIMEOUT) -run "$(FILTER)" $(PKG)

# Record VCR cassettes (requires real credentials)
# Examples:
#   make test-record                              — record all
#   make test-record FILTER=TestAccTenant_basic   — record one
test-record:
	RECORD=1 go test -race -v -timeout=$(TIMEOUT) -run "$(FILTER)" $(PKG)

# Run e2e acceptance tests against live API (no VCR)
# Requires AUTH0_TEAMS_API_TOKEN + AUTH0_TEAMS_BASE_URL
test-e2e:
	LIVE=1 go test -race -v -timeout=120m -run "$(FILTER)" $(PKG)

# Run tests with coverage report
test-cover:
	go test -race -coverprofile=coverage.out -timeout=$(TIMEOUT) -run "$(FILTER)" $(PKG)
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

docs:
	cd tools && go run github.com/hashicorp/terraform-plugin-docs/cmd/tfplugindocs generate -provider-name $(NAME) -provider-dir ..

check-docs: docs
	@if [ -n "$$(git status --porcelain docs)" ]; then \
		echo "Generated docs are out of date. Run 'make docs' and commit the result:"; \
		git --no-pager diff docs; \
		exit 1; \
	fi

help:
	@echo "Usage:"
	@echo ""
	@echo "  make build                                  Build the provider binary"
	@echo "  make install                                Install to local Terraform plugins"
	@echo "  make fmt                                    Format Go source files"
	@echo "  make lint                                   Run golangci-lint"
	@echo "  make lint-fix                               Run golangci-lint with auto-fix"
	@echo ""
	@echo "  make test                                   Run all tests (VCR replay)"
	@echo "  make test FILTER=TestAccTenant_basic        Run a single test"
	@echo "  make test PKG=./internal/services/tenant/.. Run tests in one package"
	@echo ""
	@echo "  make test-record                            Record all VCR cassettes"
	@echo "  make test-record FILTER=TestAccTenant_basic Record one cassette"
	@echo ""
	@echo "  make test-e2e                               Run live e2e tests (no VCR)"
	@echo "  make test-e2e FILTER=TestAccTenant_basic    Run one e2e test"
	@echo ""
	@echo "  make test-cover                             Run tests with coverage report"
	@echo "  make docs                                   Generate provider documentation"
	@echo "  make check-docs                             Fail if generated docs are out of date"
	@echo ""
	@echo "Variables:"
	@echo "  FILTER=<regex>   Test name filter (default: . = all)"
	@echo "  PKG=<path>       Package filter (default: ./internal/services/...)"
	@echo "  TIMEOUT=<dur>    Test timeout (default: 120s)"

.PHONY: default deps build install fmt lint lint-fix test test-record test-e2e test-cover docs check-docs help
