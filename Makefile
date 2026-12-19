# Load environment variables
-include .env
export

# Goose configuration
export GOOSE_DRIVER := postgres
export GOOSE_DBSTRING := $(DATABASE_URL)
export GOOSE_MIGRATION_DIR := migrations

.PHONY: run build test migrate-create migrate-up migrate-down migrate-status migrate-reset

# Application
run:
	go run ./cmd/api

build:
	go build -o bin/api.exe ./cmd/api

test:
	go test ./...

tidy:
	go mod tidy

format:
	go fmt ./...

seed:
	go run ./cmd/seed

# Database migrations
migrate-create:
	$(if $(name),,$(error name is requied, example: make migrate-create name=create_users))
	goose create $(name) sql

migrate-up:
	goose up

migrate-down:
	goose down

migrate-status:
	goose status

migrate-reset:
	goose reset