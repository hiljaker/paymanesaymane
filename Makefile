SHELL := /bin/sh

GOBIN := $(shell go env GOPATH)/bin
export PATH := $(GOBIN):$(PATH)

DOCKER ?= $(shell command -v docker 2>/dev/null || echo /Applications/Docker.app/Contents/Resources/bin/docker)
COMPOSE ?= $(DOCKER) compose
API_DIR := api
WEB_DIR := web
PNPM ?= pnpm
TEST_DATABASE_URL ?= postgres://paymanesaymane:paymanesaymane@localhost:5432/paymanesaymane_test?sslmode=disable

.PHONY: help test-load test-browser obs-up hooks dev db-up db-down db-reset test-db-create api-run api-build api-fmt \
	api-fmt-check api-vet api-lint api-test api-cover api-test-integration api-sqlc \
	migrate-up migrate-down migrate-status \
	web-install web-lint web-typecheck web-test web-build web-verify \
	openapi-lint verify ci security test-integration seed test-e2e

help: ## Tampilkan daftar target
	@awk 'BEGIN {FS = ":.*## ";} /^[a-zA-Z0-9_-]+:.*## / {printf "  \033[36m%-24s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST)

hooks: ## Aktifkan git hooks lokal (.githooks)
	git config core.hooksPath .githooks
	chmod +x .githooks/*
	@echo "Git hooks aktif: $$(git config --get core.hooksPath)"

dev: ## Start DB, migrate, API, dan web dev (SEED=1 untuk seed demo)
	./scripts/dev.sh

db-up: ## Jalankan PostgreSQL lokal (Docker Compose)
	$(COMPOSE) up -d db
	@printf "Menunggu Postgres siap"
	@until $(DOCKER) compose exec -T db pg_isready -U paymanesaymane -d paymanesaymane >/dev/null 2>&1; do printf "."; sleep 1; done; echo " ok"

db-down: ## Hentikan stack Compose
	$(COMPOSE) down

db-reset: ## Hapus volume database lalu jalankan ulang
	$(COMPOSE) down -v
	$(MAKE) db-up

test-db-create: db-up ## Buat database test (idempoten)
	@$(DOCKER) compose exec -T db psql -U paymanesaymane -d postgres -tAc "SELECT 1 FROM pg_database WHERE datname = 'paymanesaymane_test'" | grep -q 1 \
		|| $(DOCKER) compose exec -T db createdb -U paymanesaymane paymanesaymane_test
	@echo "Database test siap: paymanesaymane_test"

api-run: ## Jalankan API lokal (memuat .env bila ada)
	@set -a; if [ -f .env ]; then . ./.env; fi; set +a; cd $(API_DIR) && go run ./cmd/api

api-build: ## Kompilasi semua package Go (tanpa artefak di repo)
	cd $(API_DIR) && go build -o /dev/null ./cmd/api && go build ./...

api-fmt: ## Rapikan format Go
	cd $(API_DIR) && gofmt -w .

api-fmt-check: ## Gagal bila ada file Go belum diformat
	@files="$$(cd $(API_DIR) && gofmt -l .)"; \
	if [ -n "$$files" ]; then echo "gofmt needed:"; echo "$$files"; exit 1; fi

api-vet: ## go vet
	cd $(API_DIR) && go vet ./...

api-lint: ## golangci-lint
	cd $(API_DIR) && golangci-lint run --config ../.golangci.yml ./...

api-test: ## Unit/property test Go dengan race detector
	cd $(API_DIR) && go test -race ./...

api-cover: ## Coverage Go
	cd $(API_DIR) && go test -race -covermode=atomic -coverprofile=coverage.out ./...
	@cd $(API_DIR) && go tool cover -func=coverage.out | tail -1

api-test-integration: ## Integration test Go (butuh TEST_DATABASE_URL)
	cd $(API_DIR) && TEST_DATABASE_URL="$(TEST_DATABASE_URL)" go test -race -tags=integration -p 1 ./...

api-sqlc: ## Generate query sqlc
	cd $(API_DIR) && sqlc generate

migrate-up: ## Terapkan semua migration (memuat .env)
	@set -a; if [ -f .env ]; then . ./.env; fi; set +a; cd $(API_DIR) && go run ./cmd/migrate up

migrate-down: ## Rollback satu migration
	@set -a; if [ -f .env ]; then . ./.env; fi; set +a; cd $(API_DIR) && go run ./cmd/migrate down 1

migrate-status: ## Tampilkan status migration
	@set -a; if [ -f .env ]; then . ./.env; fi; set +a; cd $(API_DIR) && go run ./cmd/migrate status

web-install: ## Install dependency web sesuai lockfile
	cd $(WEB_DIR) && $(PNPM) install --frozen-lockfile

web-lint: ## ESLint web
	cd $(WEB_DIR) && $(PNPM) lint

web-typecheck: ## Typecheck TypeScript
	cd $(WEB_DIR) && $(PNPM) typecheck

web-test: ## Unit/component test web
	cd $(WEB_DIR) && $(PNPM) test

web-build: ## Build produksi Next.js
	cd $(WEB_DIR) && $(PNPM) build

web-verify: web-lint web-typecheck web-test web-build ## Semua pemeriksaan web

openapi-lint: ## Lint kontrak OpenAPI + cek coverage route
	@if [ ! -f $(API_DIR)/openapi.yaml ]; then echo "api/openapi.yaml belum ada"; exit 1; fi
	cd $(API_DIR) && npx --yes @redocly/cli@2.91.0 lint openapi.yaml
	node scripts/check-openapi-coverage.mjs

verify: api-fmt-check api-vet api-lint api-test api-build web-verify ## Verifikasi lengkap lokal

ci: verify ## Gate CI lokal (sama dengan workflow)

security: ## Secret scan, SAST, dan vulnerability scan
	gitleaks detect --source . --no-git --redact --config .gitleaks.toml -v
	cd $(API_DIR) && gosec -quiet -exclude-dir=internal/repository/sqlcgen ./...
	cd $(API_DIR) && govulncheck ./...

test-integration: test-db-create api-test-integration ## Integration test lengkap dengan DB test

seed: ## Isi data demo sintetis (idempoten; memuat .env)
	@set -a; if [ -f .env ]; then . ./.env; fi; set +a; cd $(API_DIR) && go run ./cmd/seed

test-e2e: db-up ## E2E API terhadap server hidup (butuh PostgreSQL lokal)
	./scripts/e2e-api.sh
test-load: ## Load test API terhadap server hidup (LOAD_BASE_URL default localhost:8080)
	./scripts/load-test.sh $(LOAD_ARGS)

test-browser: ## Playwright E2E + axe (butuh web/API hidup; E2E_WEB_URL default localhost:3000)
	./scripts/e2e-browser.sh $(E2E_ARGS)

obs-up: ## Jalankan API + Prometheus opsional via Docker Compose profile observability
	$(COMPOSE) -f docker-compose.yml -f docker-compose.observability.yml --profile observability up -d --build
