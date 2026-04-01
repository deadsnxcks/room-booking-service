ifneq (,$(wildcard ./.env))
    include .env
    export
endif

CONFIG_PATH ?= .env
MIGRATE_PATH = migrations

.PHONY: migrate-create migrate-up migrate-down up seed

migrate-create:
	migrate create -ext sql -dir $(MIGRATE_PATH) -seq $(name)

migrate-up:
	migrate -path $(MIGRATE_PATH) -database "${POSTGRES_URI}" up

migrate-down:
	migrate -path $(MIGRATE_PATH) -database "${POSTGRES_URI}" down

up:
	docker compose up --build