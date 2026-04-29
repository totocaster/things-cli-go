BINARY ?= th
CMD_PATH ?= ./cmd/th
BUILD_DIR ?= bin
INSTALL_DIR ?= $(HOME)/.local/bin
GO ?= go
GOLANGCI_LINT ?= golangci-lint
GORELEASER ?= goreleaser

VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
COMMIT := $(shell git rev-parse --short HEAD 2>/dev/null || echo none)
DATE := $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
LDFLAGS := -s -w -X main.version=$(VERSION) -X main.commit=$(COMMIT) -X main.date=$(DATE)

.PHONY: build install test test-race fmt lint tidy smoke check clean release-check release-snapshot help

build:
	@mkdir -p $(BUILD_DIR)
	$(GO) build -ldflags "$(LDFLAGS)" -o $(BUILD_DIR)/$(BINARY) $(CMD_PATH)

install: build
	@mkdir -p $(INSTALL_DIR)
	cp $(BUILD_DIR)/$(BINARY) $(INSTALL_DIR)/$(BINARY)

test:
	$(GO) test ./...

test-race:
	$(GO) test -race ./...

fmt:
	$(GO) fmt ./...

lint:
	$(GOLANGCI_LINT) run

tidy:
	$(GO) mod tidy

smoke: build
	$(BUILD_DIR)/$(BINARY) --help >/dev/null
	$(BUILD_DIR)/$(BINARY) version >/dev/null
	$(BUILD_DIR)/$(BINARY) doctor >/dev/null
	$(BUILD_DIR)/$(BINARY) doctor --json >/dev/null
	$(BUILD_DIR)/$(BINARY) add --help >/dev/null
	$(BUILD_DIR)/$(BINARY) rename --help >/dev/null
	$(BUILD_DIR)/$(BINARY) notes --help >/dev/null
	$(BUILD_DIR)/$(BINARY) complete --help >/dev/null
	$(BUILD_DIR)/$(BINARY) cancel --help >/dev/null
	$(BUILD_DIR)/$(BINARY) get --help >/dev/null
	$(BUILD_DIR)/$(BINARY) list --help >/dev/null
	$(BUILD_DIR)/$(BINARY) inbox --help >/dev/null
	$(BUILD_DIR)/$(BINARY) today --help >/dev/null
	$(BUILD_DIR)/$(BINARY) logbook --help >/dev/null
	$(BUILD_DIR)/$(BINARY) search --help >/dev/null
	$(BUILD_DIR)/$(BINARY) schedule --help >/dev/null
	$(BUILD_DIR)/$(BINARY) deadline --help >/dev/null
	$(BUILD_DIR)/$(BINARY) due --help >/dev/null
	$(BUILD_DIR)/$(BINARY) move --help >/dev/null
	$(BUILD_DIR)/$(BINARY) delete --help >/dev/null
	$(BUILD_DIR)/$(BINARY) show --help >/dev/null
	$(BUILD_DIR)/$(BINARY) trash --help >/dev/null
	$(BUILD_DIR)/$(BINARY) trash empty --help >/dev/null
	$(BUILD_DIR)/$(BINARY) config --help >/dev/null
	$(BUILD_DIR)/$(BINARY) config path >/dev/null
	$(BUILD_DIR)/$(BINARY) config template >/dev/null
	$(BUILD_DIR)/$(BINARY) completion --help >/dev/null
	$(BUILD_DIR)/$(BINARY) completion zsh >/dev/null

check: fmt tidy test smoke

clean:
	rm -rf $(BUILD_DIR) dist coverage.out coverage.html

release-check:
	HOMEBREW_TAP_TOKEN=$${HOMEBREW_TAP_TOKEN:-local-check-token} $(GORELEASER) check

release-snapshot:
	HOMEBREW_TAP_TOKEN=$${HOMEBREW_TAP_TOKEN:-local-snapshot-token} $(GORELEASER) release --snapshot --clean

help:
	@echo "make build            Build the CLI into ./bin"
	@echo "make install          Install the CLI into ~/.local/bin"
	@echo "make test             Run unit tests"
	@echo "make test-race        Run tests with the race detector"
	@echo "make fmt              Format the codebase"
	@echo "make lint             Run golangci-lint"
	@echo "make tidy             Tidy go.mod/go.sum"
	@echo "make smoke            Run non-mutating CLI smoke checks"
	@echo "make check            Run fmt, tidy, test, and smoke"
	@echo "make clean            Remove build artifacts"
	@echo "make release-check    Validate GoReleaser configuration"
	@echo "make release-snapshot Build release artifacts locally with GoReleaser"
