ifneq (,$(wildcard ./.env))
    include .env
    export
endif

CONFIG_PATH ?= .env
MIGRATE_PATH = migrations

.PHONY: migrate-create migrate-up migrate-down run up down seed test lint

migrate-create:
	migrate create -ext sql -dir $(MIGRATE_PATH) -seq $(name)

migrate-up:
	migrate -path $(MIGRATE_PATH) -database "${POSTGRES_URI}" up

migrate-down:
	migrate -path $(MIGRATE_PATH) -database "${POSTGRES_URI}" down

run:
	go run cmd/test-backend/main.go

up:
	docker compose up --build

down:
	docker compose down

seed:
	go run cmd/seeder/main.go

test:
	go test -coverprofile=coverage.out ./...
	go tool cover -func=coverage.out | grep total