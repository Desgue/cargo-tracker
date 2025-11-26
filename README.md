# Cargo Tracker

RESTful API for logistics management - tracking cargo shipments via vessels.

## Setup

### Prerequisites

- Go 1.21+
- Make

### Local Development

```bash
# Install dependencies
go mod download

# Build
make build

# Run
make run

# Test
make test
```

API runs at `http://localhost:8080`

## Documentation

- [Architecture](docs/ARCHITECTURE.md) - System design and structure
- [API Reference](docs/API.md) - Endpoints and examples

## Stack

- Go 1.24.5
- gorilla/mux
- zerolog
- PostgreSQL
- sqlx
- golang-migrate
