.PHONY: clean mock test up down logs-api logs-db logs-migrate migrate-up migrate-down seed

BINARY_NAME=cargo-tracker
BUILD_DIR=bin

clean:
	@rm -rf $(BUILD_DIR)
	@docker compose down -v --remove-orphans
	@docker system prune -f

mock:
	@mockery

test:
	@go test -race -cover ./...

up:
	@docker compose up --build -d

down:
	@docker compose down

logs-api:
	@docker compose logs app

logs-db:
	@docker compose logs postgres

logs-migrate:
	@docker compose logs migrate

migrate-up:
	@go run cmd/migrate/main.go -direction up

migrate-down:
	@go run cmd/migrate/main.go -direction down -steps 1

seed:
	@PGPASSWORD=cargo_pass psql -h localhost -U cargo_user -d cargo_tracker -f migrations/seed.sql
