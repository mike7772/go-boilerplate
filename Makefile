include .env
export

MIGRATE=$(shell go env GOPATH)/bin/migrate
DB_URL=postgres://$(DB_USER):$(DB_PASSWORD)@$(DB_HOST):$(DB_PORT)/$(DB_NAME)?sslmode=$(DB_SSLMODE)

.PHONY: migrate-create migrate-up migrate-down migrate-force run build

## Create a new migration: make migrate-create name=create_users
migrate-create:
	go run scripts/migrate_create.go $(name)

## Run all pending migrations
migrate-up:
	go run scripts/migrate_run.go up

## Rollback the last migration
migrate-down:
	go run scripts/migrate_run.go down

## Force a specific migration version (use when dirty): make migrate-force version=1
migrate-force:
	$(MIGRATE) -path migrations -database "$(DB_URL)" force $(version)

## Run the API
run:
	go run ./cmd/api

## Build binary
build:
	go build -o bin/api ./cmd/api
