# Cargo Tracker

RESTful API for logistics management - tracking cargo shipments via vessels.

## Prerequisites

- Go 1.21+
- Docker and Docker Compose
- Make
- PostgreSQL (for local development without Docker)

## Setup

### Option 1: Docker (Recommended)

```bash
# Start all services (API + PostgreSQL)
make up

# View API logs
make logs-api

# View database logs
make logs-db

# Stop all services
make down
```

The API will be available at `http://localhost:8080`

### Option 2: Local Development

```bash
# 1. Install dependencies
go mod download

# 2. Ensure PostgreSQL is running and create a database
createdb cargo_tracker

# 3. Run migrations
make migrate-up

# 4. Run the application
go run cmd/api/main.go
```

The API will be available at `http://localhost:8080`

## Make Commands

| Command | Description |
|---------|-------------|
| `make up` | Start Docker containers |
| `make down` | Stop Docker containers |
| `make logs-api` | View API logs |
| `make logs-db` | View database logs |
| `make migrate-up` | Run database migrations |
| `make migrate-down` | Rollback last migration |
| `make test` | Run all tests with race detection |
| `make mock` | Generate test mocks |
| `make clean` | Clean build artifacts and Docker resources |

## Running the Project

### With Docker
```bash
make up
```

### Local
```bash
# Terminal 1: Ensure PostgreSQL is running
# Terminal 2: Run the API
go run cmd/api/main.go
```

### Verify it's working
```bash
curl http://localhost:8080/health
```

Expected response:
```json
{"status":"ok"}
```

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
- **[Design Decisions](docs/DESIGN_DECISIONS.md)** - Explanation of key design choices *(coming soon)*

## Technology Stack

- **Language**: Go 1.24.5
- **HTTP Router**: gorilla/mux
- **Database**: PostgreSQL
- **Database Driver**: sqlx
- **Migrations**: golang-migrate
- **Logging**: zerolog
