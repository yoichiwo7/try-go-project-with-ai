# Every recipe runs the tools pinned in mise.toml, whether or not mise is active
# in the calling shell.
X := mise exec --
COMPOSE := docker compose -f dev/compose.yaml
TEST_DATABASE_DSN ?= root:root@tcp(127.0.0.1:3306)/
LOCK_PLATFORMS := linux-x64,linux-arm64,macos-arm64

.DEFAULT_GOAL := help
.PHONY: help setup generate check \
	lint lint-proto lint-backend lint-frontend lint-repo fix \
	test test-backend test-backend-unit test-backend-integration test-frontend \
	build build-backend build-frontend \
	dev-up dev-down dev-reset dev-logs audit-log mask smoke-test tools-lock actions-lock

help: ## Show this help
	@awk -F ':.*## ' '/^[a-z-]+:.*## / {printf "%-25s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

setup: ## Install the pinned tools and all dependencies
	mise install
	cd backend && $(X) go mod download
	cd frontend && $(X) bun install --frozen-lockfile

generate: ## Generate Go and TypeScript code from proto/
	$(X) buf generate

check: lint test build ## Run every CI check except the one for stale generated code

lint: lint-proto lint-backend lint-frontend lint-repo ## Run every linter

lint-proto:
	$(X) buf lint
	$(X) buf format --diff --exit-code

lint-backend:
	cd backend && $(X) golangci-lint run

lint-frontend:
	cd frontend && $(X) bun run lint
	cd frontend && $(X) bun run typecheck

lint-repo: ## Lint GitHub Actions, dependabot.yml, shell scripts, and skill links
	$(X) arbitre
	$(X) gh-actions-lock --verify-local
	$(X) shellcheck $$(git ls-files '*.sh')
	@for skill in .agents/skills/*; do \
		test "$$(readlink ".claude/skills/$${skill##*/}")" = "../../$$skill" || \
			{ echo "Run: ln -s ../../$$skill .claude/skills/"; exit 1; }; \
	done

fix: ## Format the code and apply automatic lint fixes
	$(X) buf format --write
	cd backend && $(X) golangci-lint run --fix
	cd frontend && $(X) bun run fix

test: test-backend test-frontend ## Run every test

test-backend: test-backend-unit test-backend-integration ## Run every backend test

test-backend-unit: ## Run the backend unit tests, which need no Docker
	cd backend && $(X) go test -race ./cmd/... ./internal/...

# Go cannot see that the database changed, so -count=1 turns off its test cache.
test-backend-integration: ## Run the backend integration tests against MySQL in Docker
	$(COMPOSE) up --detach --wait mysql
	cd backend && TEST_DATABASE_DSN='$(TEST_DATABASE_DSN)' $(X) go test -race -count=1 ./integration/...

test-frontend:
	cd frontend && $(X) bun run test

build: build-backend build-frontend ## Build every program

build-backend:
	cd backend && $(X) go build -o bin/ ./cmd/...

build-frontend:
	cd frontend && $(X) bun run build

dev-up: ## Start the local environment in the background and wait until it is ready
	$(X) dev/up.sh

dev-down: ## Stop the local environment and keep its data
	$(X) dev/down.sh

dev-reset: dev-down ## Stop the local environment and delete its data
	$(COMPOSE) down --volumes

dev-logs: ## Follow the logs of the local environment
	cd dev && $(X) tilt logs --follow

audit-log: ## Print the audit log that the collector stored
	@$(COMPOSE) cp otel-collector:/var/log/audit/audit.jsonl - | tar -xO

mask: ## Run the masking batch job locally. Override with MASK_RETENTION=0s.
	cd backend && env $$(grep -v '^#' ../dev/dev.env) $(X) go run ./cmd/mask-offboarded

smoke-test: ## Check the running local environment end to end
	$(X) scripts/smoke-test.sh

tools-lock: ## Update mise.lock after an edit of mise.toml
	mise lock --platform $(LOCK_PLATFORMS)

actions-lock: ## Update actions.lock after an edit of a "uses:" line
	$(X) gh-actions-lock
