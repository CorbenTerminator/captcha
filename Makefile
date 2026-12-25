.DEFAULT_GOAL := demo

ADDR ?= 127.0.0.1:3000
COOLDOWN ?= 1m
IMAGE ?= captcha-demo:local

targets := demo build demo-local build-local test test-race cover vet lint fmt check help
.PHONY: $(targets)

# GNU Make treats the port in "make demo 2343" as another goal.
ifeq ($(firstword $(MAKECMDGOALS)),demo)
demo_port := $(filter-out $(targets),$(MAKECMDGOALS))
ifneq ($(demo_port),)
valid_port := $(shell printf '%s\n' '$(subst ','"'"',$(demo_port))' | awk '/^[1-9][0-9]*$$/ && $$0+0 <= 65535 { print $$0 }')
ifeq ($(valid_port),)
$(error Usage: make demo [port], where port is an integer from 1 to 65535)
endif
override ADDR := 127.0.0.1:$(valid_port)
.PHONY: $(valid_port)
$(valid_port): ;
endif
endif

demo: build ## Run the demo in Docker (default port 3000; e.g. make demo 2343)
	docker run --rm --init -p "$(ADDR):3000" "$(IMAGE)" -addr :3000 -sequence-cooldown "$(COOLDOWN)"

build: ## Build the demo Docker image
	docker build -t "$(IMAGE)" .

demo-local: ## Run the demo with a local Go toolchain
	go run ./cmd/demo -addr "$(ADDR)" -sequence-cooldown "$(COOLDOWN)"

build-local: ## Build the standalone server in bin/ with local Go
	go build -o bin/captcha-demo ./cmd/demo

test: ## Run all tests
	go test ./...

test-race: ## Run all tests with the race detector
	go test -race ./...

cover: ## Run tests and print per-package coverage
	go test -cover ./...

vet: ## Run Go static analysis
	go vet ./...

lint: ## Run golangci-lint including whitespace checks
	golangci-lint run ./...

fmt: ## Format Go source files
	go fmt ./...

check: vet test-race ## Run static analysis and race-enabled tests

help: ## List available commands
	@awk 'BEGIN {FS = ":.*## "} /^[a-z-]+:.*## / {printf "  make %-12s %s\n", $$1, $$2}' $(MAKEFILE_LIST)
