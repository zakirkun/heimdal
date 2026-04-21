.PHONY: help bootstrap infra-up infra-down infra-logs infra-reset build test lint clean proto migrate

SERVICES := engine-api engine-ingestor engine-parser engine-enricher engine-correlator \
            engine-anomaly engine-ti engine-soar engine-notifier engine-honeypot \
            engine-canary engine-retro engine-assistant engine-scheduler

help:
	@echo "Heimdal SIEM - Available targets:"
	@echo "  bootstrap      Install tools and dependencies"
	@echo "  infra-up       Start Docker Compose infrastructure"
	@echo "  infra-down     Stop Docker Compose infrastructure"
	@echo "  infra-logs     Tail infrastructure logs"
	@echo "  infra-reset    Reset infrastructure (drops data)"
	@echo "  proto          Generate proto stubs"
	@echo "  migrate        Run database migrations"
	@echo "  build          Build all services and dashboard"
	@echo "  test           Run all tests"
	@echo "  lint           Run linters"
	@echo "  clean          Clean build artifacts"

bootstrap:
	@echo "==> Installing JS deps (bun)"
	bun install
	@echo "==> Syncing Go modules"
	go work sync

infra-up:
	docker compose -f deploy/compose/docker-compose.yml --env-file deploy/compose/.env up -d

infra-down:
	docker compose -f deploy/compose/docker-compose.yml down

infra-logs:
	docker compose -f deploy/compose/docker-compose.yml logs -f

infra-reset:
	docker compose -f deploy/compose/docker-compose.yml down -v
	docker compose -f deploy/compose/docker-compose.yml --env-file deploy/compose/.env up -d

proto:
	buf generate proto

migrate:
	bun run scripts/migrate.ts

build: build-go build-ts

build-go:
	@for svc in $(SERVICES); do \
		echo "==> Building $$svc"; \
		(cd apps/$$svc && go build -o ../../bin/$$svc ./cmd/server) || exit 1; \
	done

build-ts:
	bun run build

test:
	@for svc in $(SERVICES); do \
		echo "==> Testing $$svc"; \
		(cd apps/$$svc && go test ./...) || exit 1; \
	done
	bun run test

lint:
	@echo "==> Go lint"
	@for svc in $(SERVICES); do \
		(cd apps/$$svc && go vet ./...) || exit 1; \
	done
	@echo "==> TS lint"
	bun run lint

clean:
	rm -rf bin/ dist/ .turbo/
	@for svc in $(SERVICES); do \
		(cd apps/$$svc && go clean ./...); \
	done
