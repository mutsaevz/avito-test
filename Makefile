.PHONY: help up down build test test-cover integration seed seed-local clean

# Match docker-compose defaults (override with env or make VAR=value)
POSTGRES_USER ?= zubajrmucaev
POSTGRES_PASSWORD ?= 280908
POSTGRES_DB ?= avito_test
POSTGRES_PORT ?= 5432

help:
	@echo "Targets:"
	@echo "  make up          - docker compose up --build -d"
	@echo "  make down        - docker compose down"
	@echo "  make build       - go build ./cmd/server -> bin/server"
	@echo "  make test        - go test ./... (unit only)"
	@echo "  make test-cover  - coverage report"
	@echo "  make integration - integration tests (needs Postgres on localhost:$(POSTGRES_PORT))"
	@echo "  make seed        - load demo data via docker compose exec db"
	@echo "  make seed-local  - same seed via psql on localhost (requires psql client)"
	@echo "  make clean       - remove bin/server"

up:
	docker compose up --build -d

down:
	docker compose down

build:
	mkdir -p bin
	go build -o bin/server ./cmd/server

test:
	go test ./... -count=1

test-cover:
	go test ./... -coverprofile=coverage.out -covermode=atomic -count=1
	go tool cover -func=coverage.out | tail -20

integration:
	DATABASE_URL='host=localhost port=$(POSTGRES_PORT) user=$(POSTGRES_USER) password=$(POSTGRES_PASSWORD) dbname=$(POSTGRES_DB) sslmode=disable' \
		go test -tags=integration ./internal/integration/... -count=1 -v

seed:
	docker compose exec -T db psql -U "$(POSTGRES_USER)" -d "$(POSTGRES_DB)" -v ON_ERROR_STOP=1 < scripts/seed.sql

seed-local:
	psql "host=localhost port=$(POSTGRES_PORT) user=$(POSTGRES_USER) password=$(POSTGRES_PASSWORD) dbname=$(POSTGRES_DB) sslmode=disable" -v ON_ERROR_STOP=1 -f scripts/seed.sql

clean:
	rm -rf bin
