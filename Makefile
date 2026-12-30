# This Makefile is shared by every Go repository of the evcore engine. Keep
# the copies the same: the module path comes from go.mod, and a test
# target runs nothing in a repository that has no test of its kind. This
# copy adds the end-to-end target (test-e2e) and the "Conformance rig"
# targets.

MODULE := $(shell go list -m)
NAME := $(notdir $(MODULE))
DATE := $(shell date +%Y)
FUZZ_TIME ?= 5s
FUZZPROCS ?= 4
BENCH_TIME ?= 1s
# Bash with pipefail, so a test run piped to tee still fails the target.
SHELL := /bin/bash
.SHELLFLAGS := -o pipefail -c
# Coverage floors of docs/testing.md section 8, per package, all levels.
COVER_FLOOR ?= 70
COVER_FLOOR_CMD ?= 50
# Packages held to no floor: test helpers, scripts and generated code.
COVER_SKIP ?= /internal/testutil$$|/scripts(/|$$)|/gen(/|$$)
# Test tooling from github.com/evcorehq/testkit, at one version.
TESTKIT_VERSION ?= latest
COVERFLOOR ?= go run github.com/evcorehq/testkit/cmd/coverfloor@$(TESTKIT_VERSION)
TESTLEVELS ?= go run github.com/evcorehq/testkit/cmd/testlevels@$(TESTKIT_VERSION)
# pkgreadme writes and checks the README of each package.
PKGREADME_VERSION ?= v0.0.0-20261228164303-c4f7300aeef0
PKGREADME ?= go run github.com/evcorehq/testkit/cmd/pkgreadme@$(PKGREADME_VERSION)
# Longest end-to-end run: it pulls and starts a whole target.
E2E_TIMEOUT ?= 60m
# The end-to-end tests to run, as a go test -run pattern: every target by
# default, TestEngineStoriesPass or TestCitrineOSStoriesPass for one.
E2E_RUN ?= .
# markdownlint-cli version for lint-md, the same as in CI.
MARKDOWNLINT_VERSION ?= 0.45.0

##@ Helpers
help: ## Display this help message, listing all available targets and their descriptions.
	@awk 'BEGIN {FS = ":.*##"; printf "\n\033[1;34m$(NAME)\033[0m\tCopyright (c) ${DATE} Alexis Sanchez\n \n\033[1;32mUsage:\033[0m\n  make \033[1;34m<target>\033[0m\n"} /^[a-zA-Z_-]+:.*?##/ { printf "  \033[1;34m%-18s\033[0m %s\n", $$1, $$2 } /^##@/ { printf "\n\033[1;33m%s\033[0m\n", substr($$0, 5) } ' $(MAKEFILE_LIST)

##@ Build
build: ## Compile every package, and every command under ./cmd into bin/.
	@go build ./...
	@if [ -d cmd ]; then mkdir -p bin && go build -o bin/ ./cmd/...; fi

##@ Testing (docs/testing.md)
test: test-coverage test-fuzz ## Every level but bench and e2e: the coverage run, then the fuzzers.

check: lint lint-readmes test-unit test-functional test-integration build ## Lint, unit, functional and integration tests, and build: what CI checks.

test-unit: ## Unit tests only (*_test.go, -tags=unit). No Docker.
	@echo -e "\n--- \033[1;32mUnit tests\033[0m ---"
	@go test -mod=readonly -count=1 -tags=unit ./...

test-functional: ## Functional tests only (*_functional_test.go, -tags=functional). No Docker.
	@echo -e "\n--- \033[1;32mFunctional tests\033[0m ---"
	@go test -mod=readonly -count=1 -tags=functional ./...

test-integration: ## Integration tests only (*_integration_test.go, -tags=integration). Needs Docker.
	@echo -e "\n--- \033[1;32mIntegration tests\033[0m ---"
	@TESTDB_REQUIRE_DOCKER=1 go test -mod=readonly -count=1 -tags=integration ./...

test-race: ## Every level under the race detector. Integration tests skip without Docker.
	@echo -e "\n--- \033[1;32mRace detector\033[0m ---"
	@go test -mod=readonly -race -count=1 ./...

test-coverage: ## Every level once, under -race, each package held to COVER_FLOOR (cmd/* to COVER_FLOOR_CMD). Needs Docker.
	@echo -e "\n--- \033[1;32mCoverage\033[0m ---"
	@mkdir -p reports
	@TESTDB_REQUIRE_DOCKER=1 go test -mod=readonly -race -count=1 -covermode=atomic \
		-coverprofile=reports/coverage.out ./... | tee reports/test.txt
	@$(COVERFLOOR) -floor $(COVER_FLOOR) -cmd-floor $(COVER_FLOOR_CMD) -skip '$(COVER_SKIP)' reports/test.txt

test-coverage-html: test-coverage ## Write the coverage report to reports/coverage.html.
	@go tool cover -html=reports/coverage.out -o reports/coverage.html
	@echo "Coverage report: reports/coverage.html"

test-example: ## Run the runnable examples (Example functions) only.
	@echo -e "\n--- \033[1;32mExamples\033[0m ---"
	@go test -mod=readonly -count=1 -run '^Example' ./...

test-fuzz: ## Run each fuzz target for FUZZ_TIME (default 5s), one at a time.
	@echo -e "\n--- \033[1;32mFuzz\033[0m ---"
	@pkgs="$$(go list ./...)" || exit 1; \
	for pkg in $$pkgs; do \
		targets="$$(go test -list '^Fuzz' "$$pkg")" || { echo "$$targets"; exit 1; }; \
		for target in $$(grep '^Fuzz' <<<"$$targets"); do \
			echo ">>> $$pkg $$target"; \
			GOMAXPROCS=$(FUZZPROCS) go test -run '^$$' -fuzz="^$$target\$$" -fuzztime=$(FUZZ_TIME) -parallel=2 "$$pkg" || exit $$?; \
		done; \
	done

test-bench: ## Run the benchmarks for BENCH_TIME (default 1s) into reports/bench.txt. Never part of test.
	@echo -e "\n--- \033[1;32mBenchmarks\033[0m ---"
	@mkdir -p reports
	@go test -mod=readonly -run '^$$' -bench=. -benchtime=$(BENCH_TIME) -benchmem ./... | tee reports/bench.txt

test-e2e: ## End-to-end tests only (*_e2e_test.go, -tags=e2e): Octane stories against each rig target. Needs Docker.
	@echo -e "\n--- \033[1;32mEnd-to-end tests\033[0m ---"
	@go test -mod=readonly -count=1 -tags=e2e -timeout $(E2E_TIMEOUT) -run '$(E2E_RUN)' -v ./rig/...

# The folders of ocpp, ocppgateway and ocpp.md for make test-strict, and a
# changed module to test with them, for example MODULE_DIR=../ocpp201.
OCPP_DIR ?= ../ocpp
GATEWAY_DIR ?= ../ocppgateway
SPEC_DIR ?= ../ocpp.md
MODULE_DIR ?=

test-strict: ## The strictness suite against ocpp and ocppgateway in the folders next to this one. MODULE_DIR adds a changed library. Needs Docker.
	@mkdir -p bin/strict
	@scripts/strict-engine.sh bin/strict $(OCPP_DIR) $(GATEWAY_DIR) $(MODULE_DIR)
	@STRICT_CORE=$(CURDIR)/bin/strict/core STRICT_GATEWAY=$(CURDIR)/bin/strict/gateway \
		STRICT_SPEC=$(abspath $(SPEC_DIR)) $(MAKE) --no-print-directory strict-rules

# go test writes JSON, so that strict.sh can see a rule that did not run.
strict-rules:
	@echo -e "\n--- \033[1;32mStrictness\033[0m ---"
	@mkdir -p reports
	@go test -mod=readonly -count=1 -tags=e2e -json ./strict > reports/strict.json; status=$$?; \
	jq -rj 'select(.Action == "output") | .Output | select(test("^(=== |\\s*--- PASS)|fails on a wrong CSMS") | not)' reports/strict.json; \
	scripts/strict.sh report reports/strict.json || exit 1; exit $$status

test-scripts: ## Run the bats tests of the shell scripts (scripts/*.bats). Needs bats.
	@echo -e "\n--- \033[1;32mScript tests\033[0m ---"
	@bats scripts

##@ API changes
API_BASE ?= origin/main
APIDIFF ?= go run golang.org/x/exp/cmd/apidiff@latest
GORELEASE ?= go run golang.org/x/exp/cmd/gorelease@latest

api-diff: ## List exported API changes compared with API_BASE (a git ref, default origin/main). Reports only.
	@mkdir -p reports
	@git worktree remove --force reports/api-base >/dev/null 2>&1 || true
	@git worktree add --quiet --detach reports/api-base $(API_BASE) || exit $$?; \
	if [ ! -f reports/api-base/go.mod ]; then \
		echo "$(API_BASE) has no go.mod, so it has no API to compare with."; \
		git worktree remove --force reports/api-base; \
		exit 0; \
	fi; \
	(cd reports/api-base && $(APIDIFF) -m -w ../api-base.export $(MODULE)); \
	status=$$?; \
	if [ $$status -eq 0 ]; then $(APIDIFF) -m reports/api-base.export $(MODULE); status=$$?; fi; \
	git worktree remove --force reports/api-base; \
	exit $$status

release-check: ## List exported API changes since the latest release and suggest the next version. Reports only.
	@$(GORELEASE)

##@ Code Style and Static Analysis
lint: ## Run golangci-lint (it includes staticcheck), go vet and the test-levels check. Fails on any finding.
	@mkdir -p reports
	@golangci-lint --config golangci.yml run ./...; \
	status=$$?; cat reports/golangci-lint.txt; exit $$status
	@go vet ./...
	@GOOS=linux GOARCH=386 go vet ./...
	@go vet -tags=e2e ./rig/... ./strict
	@$(TESTLEVELS) .

lint-levels: ## Check that each test file belongs to one test level (docs/testing.md section 4).
	@$(TESTLEVELS) .

lint-readmes: ## Check that the README of each package matches its Go comments and examples.
	@$(PKGREADME) -check .

lint-md: ## Run markdownlint (MARKDOWNLINT_VERSION, needs npx) on every Markdown file. Fails on any finding.
	@npx --yes markdownlint-cli@$(MARKDOWNLINT_VERSION) --config .markdownlint.json --ignore node_modules --ignore reports '**/*.md'

format: ## Format Go code to maintain consistent styling across the codebase.
	@rg --files -g '*.go' | xargs gci write
	@rg --files -g '*.go' | xargs gofumpt -l -w
	@rg --files -g '*.go' | xargs golines -w
	@gofmt -w .

##@ Conformance rig
# The target of rig-up and rig-down: a folder under rig/.
RIG_TARGET ?= citrineos-v2.1.0

rig-citrineos: ## Run the rig stories against CitrineOS v2.1.0 and store the report in results/. make test-e2e runs the same and checks the report.
	@rig/run.sh citrineos-v2.1.0

rig-engine: ## Run the rig stories against the engine (gateway, core, tcsms) and store the report in results/.
	@rig/run.sh engine

rig-up: ## Start the RIG_TARGET target (default citrineos-v2.1.0) and leave it running.
	@rig/make-certificates.sh .cache/rig/tls
	@docker compose --file rig/$(RIG_TARGET)/compose.yaml up --detach --wait --build

rig-down: ## Stop the RIG_TARGET target (default citrineos-v2.1.0) and remove its data.
	@docker compose --file rig/$(RIG_TARGET)/compose.yaml down --volumes --remove-orphans

##@ Documentation
readmes: ## Write the README of each package inside the module from its Go comments and examples.
	@$(PKGREADME) .

pkgsite: ## Start a local pkgsite server to browse Go documentation interactively.
	@echo "Stopping any running pkgsite processes..."
	@pkill pkgsite || true
	@echo "Launching pkgsite in the background..."
	@nohup pkgsite -http=:8080 . > /dev/null 2>&1 &
	@echo "pkgsite server started. Open http://localhost:8080/$(MODULE)"

.PHONY: help build test check test-unit test-functional test-integration test-race test-coverage test-coverage-html test-example test-fuzz test-bench test-scripts test-e2e test-strict strict-rules api-diff release-check lint lint-levels lint-readmes lint-md format readmes pkgsite rig-citrineos rig-engine rig-up rig-down
