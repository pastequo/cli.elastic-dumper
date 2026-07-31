.DEFAULT_GOAL := help

SHELL := /bin/bash

##################
# Common variables
###################

# Colors used in this Makefile
escape       := $(shell printf '\033')
RESET_FORMAT := $(escape)[0m
COLOR_RED    := $(escape)[91m
COLOR_YELLOW := $(escape)[38;5;220m
COLOR_GREEN  := $(escape)[0;32m
COLOR_BLUE   := $(escape)[94m
BOLD         := $(escape)[1m

# build variables
GIT_COMMIT := $(shell git rev-list -1 HEAD --abbrev-commit)
BUILD_DIR := $(CURDIR)/build
APP_VERSION := $(shell git branch --show-current)


#####################
## High level targets
######################

.PHONY: help format build check run

help: help.all
format: format.imports format.code
build: build.local
check: check.fmt check.imports check.lint
run: run.dump


#########
## Helper
##########

.PHONY: help.all

## help.all: Display this help message
help.all:
	@echo "List of make commands:"
	@grep -hE '^[a-z]+:|^## ' $(MAKEFILE_LIST) | sed 's/## //p' | uniq | \
	awk 'BEGIN {FS = ":";} { \
	if ($$0 ~ /:/) printf("  $(COLOR_BLUE)%-21s$(RESET_FORMAT) %s\n", $$1, $$2); \
	else  printf("\n$(BOLD)%s$(RESET_FORMAT)\n", $$1);    \
	}'


########
## Tools
#########

GO_TOOL=go tool -modfile=$(CURDIR)/tools/go.mod
GO_TOOL_LINTER=go tool -modfile=$(CURDIR)/tools/golangci-lint.mod


#################
## Format targets
##################

GO_MODULE := $(shell head -n 1 go.mod | cut -d ' ' -f 2)
FILES_LIST := $(shell ls -d */ | grep -v -E "build|tools|vendor")

.PHONY: format.imports format.code

## format.imports: Format go imports
format.imports:
	@$(GO_TOOL) goimports -w -local $(GO_MODULE) $(FILES_LIST)

## format.code: Format go code
format.code:
	@$(GO_TOOL) gofumpt -w $(FILES_LIST)


################
## Check targets
#################

.PHONY: check.imports check.fmt check.lint check.test

## check.imports: Check if imports are well formated: builtin -> external -> rome -> repo
check.imports:
	@$(GO_TOOL) goimports -l -local $(GO_MODULE) $(FILES_LIST) | wc -l | grep 0

## check.fmt: Check if code is formated according gofumpt rules
check.fmt:
	@$(GO_TOOL) gofumpt -l $(FILES_LIST) | wc -l | grep 0

## check.lint: Run Go linter across the code base without fixing issues
check.lint:
	@$(GO_TOOL_LINTER) golangci-lint run

## check.test: Run unit tests and generate coverage report
check.test: build.prepare
	go test ./... -cover -coverprofile=$(BUILD_DIR)/coverage.out
	go tool cover -func $(BUILD_DIR)/coverage.out


########
## Build
#########

BUILD_ENV=CGO_ENABLED=0

.PHONY: build.prepare build.local

## build.prepare: Create build/ folder
build.prepare:
	@mkdir -p $(BUILD_DIR)

## build.local: Build binary app
build.local: build.prepare
	@$(BUILD_ENV) go build \
		-mod readonly     \
		-ldflags "-s -w -extldflags -static \
		  -X 'github.com/pastequo/cli.elastic-dumper/internal/version.Version=$(APP_VERSION)'                    \
		  -X 'github.com/pastequo/cli.elastic-dumper/internal/version.Revision=$(GIT_COMMIT)'                    \
		  -X 'github.com/pastequo/cli.elastic-dumper/internal/version.Branch=$(shell git branch --show-current)' \
		  -X 'github.com/pastequo/cli.elastic-dumper/internal/version.BuildUser=$(shell whoami)'                 \
		  -X 'github.com/pastequo/cli.elastic-dumper/internal/version.BuildDate=$(shell date)'                   \
		" \
		-o $(BUILD_DIR)/elastic-dumper \
		$(CURDIR)/cmd/elastic-dumper/main.go


######
## Run
#######

.PHONY: run.dump run.import run.usage

INDEX=test
FILE=$(CURDIR)/output.data

## run.dump: Dump index
run.dump:
	@$(BUILD_DIR)/elastic-dumper dump --config $(CURDIR)/deploy/config/.app.yaml --index $(INDEX) --output-file $(FILE)

## run.import: Import index
run.import:
	@$(BUILD_DIR)/elastic-dumper import --config $(CURDIR)/deploy/config/.app.yaml --index $(INDEX) --input-file $(FILE)

## run.usage: Read disk usage file
run.usage:
	@$(BUILD_DIR)/elastic-dumper usage --config $(CURDIR)/deploy/config/.app.yaml -i $(USAGE_IN) -o $(USAGE_OUT)
