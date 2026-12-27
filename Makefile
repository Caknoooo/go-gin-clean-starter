APP = docker compose exec app
DB = docker compose exec postgres

.PHONY: dep run build run-build fmt vet test test-race test-integration test-coverage module \
	migrate migrate-rollback migrate-rollback-batch migrate-rollback-all migrate-status migrate-create \
	seed migrate-seed script init-docker up down logs container-go container-postgres create-db \
	migrate-docker migrate-rollback-docker migrate-rollback-batch-docker migrate-rollback-all-docker \
	migrate-status-docker migrate-create-docker seed-docker migrate-seed-docker go-tidy-docker build-image

dep:
	go mod tidy

run:
	go run ./cmd/api

build:
	go build -o bin/ ./cmd/...

run-build: build
	./bin/api

fmt:
	gofmt -w cmd internal migrations

vet:
	go vet ./...

test:
	go test ./...

test-race:
	go test -race ./...

test-integration:
	@./scripts/test_integration.sh

test-coverage:
	go test -coverpkg=./internal/... -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out

module:
	@if [ -z "$(name)" ]; then echo "Usage: make module name=<module_name> [table=<table_name>]"; exit 1; fi
	@./scripts/create_module.sh $(name) $(table)

migrate:
	go run ./cmd/migrate up

migrate-rollback:
	go run ./cmd/migrate down

migrate-rollback-batch:
	@if [ -z "$(batch)" ]; then echo "Usage: make migrate-rollback-batch batch=<batch_number>"; exit 1; fi
	go run ./cmd/migrate down $(batch)

migrate-rollback-all:
	go run ./cmd/migrate reset

migrate-status:
	go run ./cmd/migrate status

migrate-create:
	@if [ -z "$(name)" ]; then echo "Usage: make migrate-create name=<migration_name>"; exit 1; fi
	go run ./cmd/migrate create $(name)

seed:
	go run ./cmd/seed

migrate-seed: migrate seed

script:
	@if [ -z "$(name)" ]; then echo "Usage: make script name=<script_name>"; exit 1; fi
	go run ./cmd/script $(name)

init-docker:
	docker compose up -d --build --wait

up:
	docker compose up -d

down:
	docker compose down

logs:
	docker compose logs -f

container-go:
	$(APP) /bin/sh

container-postgres:
	$(DB) /bin/sh

create-db:
	$(DB) sh -c 'createdb --username="$$POSTGRES_USER" "$$POSTGRES_DB"'

migrate-docker:
	$(APP) go run ./cmd/migrate up

migrate-rollback-docker:
	$(APP) go run ./cmd/migrate down

migrate-rollback-batch-docker:
	@if [ -z "$(batch)" ]; then echo "Usage: make migrate-rollback-batch-docker batch=<batch_number>"; exit 1; fi
	$(APP) go run ./cmd/migrate down $(batch)

migrate-rollback-all-docker:
	$(APP) go run ./cmd/migrate reset

migrate-status-docker:
	$(APP) go run ./cmd/migrate status

migrate-create-docker:
	@if [ -z "$(name)" ]; then echo "Usage: make migrate-create-docker name=<migration_name>"; exit 1; fi
	$(APP) go run ./cmd/migrate create $(name)

seed-docker:
	$(APP) go run ./cmd/seed

migrate-seed-docker: migrate-docker seed-docker

go-tidy-docker:
	$(APP) go mod tidy

build-image:
	docker build -f docker/Dockerfile --target production -t go-gin-clean-starter .
