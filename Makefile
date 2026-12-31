# Makefile bootstrap + Taskfile forwarder.

TASK_PACKAGE := github.com/go-task/task/v3/cmd/task@latest
GOBIN := $(shell if command -v go >/dev/null 2>&1; then gobin=$$(go env GOBIN); if [ -n "$$gobin" ]; then printf '%s' "$$gobin"; else printf '%s' "$$(go env GOPATH)/bin"; fi; fi)
TASK := PATH="$(if $(GOBIN),$(GOBIN):)$(PATH)" task
.PHONY: build menu-bar build-cross lint test install restart fmt tidy clean all ensure-task deps runner-image extension

extension:
	$(MAKE) -C extension build

ensure-task:
	@if ! PATH="$(if $(GOBIN),$(GOBIN):)$(PATH)" command -v task >/dev/null 2>&1; then \
		echo "Installing task ($(TASK_PACKAGE))"; \
		command -v go >/dev/null 2>&1 || { echo "go is required to install task"; exit 1; }; \
		GOBIN="$(GOBIN)" go install $(TASK_PACKAGE); \
	fi

deps: ensure-task
	@echo "Ensuring Go module dependencies are available"
	@go mod download

# A checkout build serves .bin/web-assets, so refresh it first when a frontend changed.
build: deps
	@env -u GOOS -u GOARCH $(TASK) ui:local
	@$(TASK) build

menu-bar: ensure-task
	@$(TASK) menu-bar

# Cross-compile .bin/gavel_<GOOS>_<GOARCH>: make build-cross GOOS=linux GOARCH=arm64
# It holds the web UIs, because the machine it is for has no checkout to serve them from.
build-cross: deps
	@test -n "$(GOOS)" || { echo "build-cross: GOOS is required (e.g. make build-cross GOOS=linux GOARCH=amd64)"; exit 1; }
	@test -n "$(GOARCH)" || { echo "build-cross: GOARCH is required (e.g. make build-cross GOOS=linux GOARCH=amd64)"; exit 1; }
	@env -u GOOS -u GOARCH $(TASK) ui:local
	@$(TASK) ui:embed UI_ASSETS=.bin/web-assets/dist
	@$(TASK) build:cross GOOS=$(GOOS) GOARCH=$(GOARCH) GO_TAGS=gavel_embed_assets

RUNNER_IMAGE ?= gavel-runner:dev
RUNNER_GOARCH ?= $(shell go env GOARCH)

# The image remote and sandbox jobs run in (see docs/sandbox.md): this tree's linux binary on
# flanksource/base-image-gavel-runner.
runner-image:
	@$(MAKE) build-cross GOOS=linux GOARCH=$(RUNNER_GOARCH)
	@mkdir -p .bin/runner-image
	cp .bin/gavel_linux_$(RUNNER_GOARCH) .bin/runner-image/gavel
	docker build --platform linux/$(RUNNER_GOARCH) -f remote/runner.Dockerfile -t $(RUNNER_IMAGE) .bin/runner-image

lint: deps
	@$(TASK) lint

test: deps
	@$(TASK) test

install: build
	@$(TASK) install:binary

restart: deps
	@$(TASK) restart

fmt: ensure-task
	@$(TASK) fmt

tidy: ensure-task
	@$(TASK) mod

clean: ensure-task
	@$(TASK) clean

all: deps
	@$(TASK) ci
