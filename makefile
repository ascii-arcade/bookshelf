MIGRATIONS_DIR := ./database/internal/migrations
GOOSE ?= goose

.PHONY: migrate-up migrate-status migrate-down migrate-create

migrate-up:
	$(GOOSE) -dir "$(MIGRATIONS_DIR)" postgres "$(DATABASE_URL)" up

migrate-status:
	$(GOOSE) -dir "$(MIGRATIONS_DIR)" postgres "$(DATABASE_URL)" status

migrate-down:
	$(GOOSE) -dir "$(MIGRATIONS_DIR)" postgres "$(DATABASE_URL)" down

migrate-create:
	$(GOOSE) -dir "$(MIGRATIONS_DIR)" create "$(NAME)" sql

generate:
	@go generate ./...
