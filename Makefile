.PHONY: clean mock test up down logs-api logs-db migrate-up migrate-down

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

migrate-up:
	@go run cmd/migrate/main.go -direction up

migrate-down:
	@go run cmd/migrate/main.go -direction down -steps 1
