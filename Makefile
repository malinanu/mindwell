.PHONY: dev dev-up dev-down dev-api dev-worker dev-web test test-go test-web lint lint-go lint-web migrate migrate-down gen gen-sqlc gen-openapi gen-check

dev: dev-up
	@echo "Infrastructure started. Run 'make dev-api', 'make dev-worker', and 'make dev-web' in separate terminals."

dev-up:
	docker compose -f infra/docker-compose.dev.yml up -d

dev-down:
	docker compose -f infra/docker-compose.dev.yml down

dev-api:
	cd services/core && go run ./cmd/api

dev-worker:
	cd services/core && go run ./cmd/worker

dev-web:
	cd apps/web && npm run dev

test: test-go test-web

test-go:
	cd services/core && go test -cover ./...

test-web:
	cd apps/web && npm test

lint: lint-go lint-web

lint-go:
	cd services/core && golangci-lint run ./...

lint-web:
	cd apps/web && npm run lint

migrate:
	cd services/core && go run ./cmd/migrate up

migrate-down:
	cd services/core && go run ./cmd/migrate down

gen: gen-sqlc gen-openapi

gen-sqlc:
	cd services/core && sqlc generate

gen-openapi:
	cd services/core && oapi-codegen -config oapi-codegen.yaml ../../api/openapi.yaml
	cd apps/web && npx openapi-typescript ../../api/openapi.yaml -o src/lib/api/schema.d.ts

gen-check: gen
	git diff --exit-code services/core/internal/platform/db/sqlcgen services/core/internal/platform/httpx/api_gen.go apps/web/src/lib/api/schema.d.ts
