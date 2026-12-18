# Makefile bootstrap + Taskfile forwarder.

TASK_PACKAGE := github.com/go-task/task/v3/cmd/task@latest
GOBIN := $(shell if command -v go >/dev/null 2>&1; then gobin=$$(go env GOBIN); if [ -n "$$gobin" ]; then printf '%s' "$$gobin"; else printf '%s' "$$(go env GOPATH)/bin"; fi; fi)
TASK := PATH="$(if $(GOBIN),$(GOBIN):)$(PATH)" task
UI_DIRS := testrunner/ui pr/ui editor/ui

.PHONY: build menu-bar build-cross lint test install restart fmt tidy clean all ensure-task deps runner-image extension

.PHONY: animations
animations:
	npm --prefix hack/remotion ci
	npm --prefix hack/remotion run render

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
	@command -v corepack >/dev/null 2>&1 || { echo "corepack (bundled with Node.js >= 16.9) is required to install UI dependencies"; exit 1; }
	@for dir in $(UI_DIRS); do \
		if [ ! -d "$$dir/node_modules" ]; then \
			echo "Installing $$dir dependencies"; \
			( cd "$$dir" && CI=true corepack pnpm install --no-frozen-lockfile ); \
		fi; \
	done

build: deps
	@$(TASK) build

menu-bar: ensure-task
	@$(TASK) menu-bar

# Cross-compile .bin/gavel_<GOOS>_<GOARCH>: make build-cross GOOS=linux GOARCH=arm64
build-cross: deps
	@test -n "$(GOOS)" || { echo "build-cross: GOOS is required (e.g. make build-cross GOOS=linux GOARCH=amd64)"; exit 1; }
	@test -n "$(GOARCH)" || { echo "build-cross: GOARCH is required (e.g. make build-cross GOOS=linux GOARCH=amd64)"; exit 1; }
	@$(TASK) build:cross GOOS=$(GOOS) GOARCH=$(GOARCH)

RUNNER_IMAGE ?= gavel-runner:dev

# The image sandbox jobs run in (see docs/sandbox.md).
runner-image:
	docker build -f sandbox/runner.Dockerfile -t $(RUNNER_IMAGE) .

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
