ifneq (,$(wildcard .env))
include .env
export
endif

MIGRATE := go run -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

.PHONY: run db-up db-down migrate-up migrate-down migrate-install

run:
	go -C backend run ./cmd/api

db-up:
	docker compose up -d postgres

db-down:
	docker compose down

migrate-up:
	$(MIGRATE) -path backend/migrations -database "$(DATABASE_URL)" up

migrate-down:
	$(MIGRATE) -path backend/migrations -database "$(DATABASE_URL)" down 1

migrate-install:
	go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest