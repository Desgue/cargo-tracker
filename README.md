# Cargo Tracker

RESTful API for logistics management - tracking cargo shipments via vessels.

## Prerequisites

- Docker and Docker Compose
- Make

## Setup

```bash
# Start all services (API + PostgreSQL + Kafka)
# This automatically runs migrations and seeds test data
make up

# View API logs
make logs-api

# View database logs
make logs-db

# View migration logs
make logs-migrate

# Stop all services
make down
```

The API will be available at `http://localhost:8080`

**Note**: The database is automatically seeded with test data on startup

## Make Commands

| Command | Description |
|---------|-------------|
| `make up` | Start Docker containers (auto-runs migrations & seeds) |
| `make down` | Stop Docker containers |
| `make logs-api` | View API logs |
| `make logs-db` | View database logs |
| `make logs-migrate` | View migration logs |
| `make test` | Run all tests with race detection |
| `make mock` | Generate test mocks |
| `make clean` | Clean build artifacts and Docker resources |

## Running the Project

```bash
make up
```

### Verify it's working
```bash
curl http://localhost:8080/health
```

Expected response:
```json
{"status":"ok"}
```

## Testing

### Run All Tests
```bash
make test
```

This runs:
- Unit tests (handlers with mocked services)
- Integration tests (storage layer with test database via testcontainers)
- Race condition detection

### Run Specific Tests
```bash
# Test a specific package
go test ./internal/cargo/...

# Test with coverage
go test -cover ./...

# Test with coverage report
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out

# Run a specific test
go test -race -run TestCreateCargo ./internal/cargo/...
```

### Generate Mocks
```bash
make mock
```

Generates test mocks for service and storage interfaces using mockery.

## API Documentation

For detailed API documentation including all endpoints, request/response examples, and usage patterns:
- **[API Reference](docs/API.md)** - Complete API documentation with examples
- **[OpenAPI Specification](openapi.yaml)** - Machine-readable API specification (OpenAPI 3.0)

Quick example:
```bash
# List all vessels
curl http://localhost:8080/vessels

# Create a cargo
curl -X POST http://localhost:8080/cargos \
  -H "Content-Type: application/json" \
  -d '{
    "description": "Electronics",
    "origin": "Shanghai",
    "destination": "Los Angeles",
    "vessel_id": "vessel-1"
  }'
```

## Architecture & Design

For information about the system architecture, design patterns, and technical decisions:
- **[Architecture](docs/ARCHITECTURE.md)** - System design and structure

## Technology Stack

- **Language**: Go 1.21+
- **HTTP Router**: gorilla/mux
- **Database**: PostgreSQL
- **Database Driver**: sqlx
- **Migrations**: golang-migrate
- **Message Broker**: Apache Kafka
- **Event Processing**: Watermill
- **Logging**: zerolog
