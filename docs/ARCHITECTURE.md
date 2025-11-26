# Architecture

## Overview

Cargo Tracker follows Clean Architecture principles with clear layer separation organized as a modular monolith.

## Layers

### 1. Handler Layer (HTTP/Presentation)
- HTTP request/response handling
- Input validation
- Response formatting
- Located in domain packages (`internal/cargo/handler.go`, `internal/vessel/handler.go`, `internal/tracking/handler.go`)

### 2. Service Layer (Business Logic)
- Domain operations orchestration
- Business rule enforcement
- Interface-based for testability
- Located in domain packages (`internal/cargo/service.go`, `internal/vessel/service.go`, `internal/tracking/service.go`)

### 3. Domain Layer (Models)
- Core business entities
- Domain-specific types and enums
- Domain errors
- Located in domain packages (`internal/cargo/cargo.go`, `internal/vessel/vessel.go`, `internal/tracking/tracking.go`)

## Project Structure

```
cargo-tracker/
├── cmd/
│   └── api/              # Application entry point
├── internal/
│   ├── cargo/            # Cargo domain
│   │   ├── cargo.go      # Domain model
│   │   ├── service.go    # Business logic
│   │   ├── handler.go    # HTTP handlers
│   │   └── error.go      # Domain errors
│   ├── vessel/           # Vessel domain
│   │   ├── vessel.go     # Domain model
│   │   ├── service.go    # Business logic
│   │   ├── handler.go    # HTTP handlers
│   │   └── error.go      # Domain errors
│   ├── tracking/         # Tracking domain
│   │   ├── tracking.go   # Domain model
│   │   ├── service.go    # Business logic
│   │   ├── handler.go    # HTTP handlers
│   │   └── error.go      # Domain errors
│   ├── server/           # HTTP server infrastructure
│   │   ├── server.go     # Server lifecycle
│   │   ├── middleware.go # Logging, recovery
│   │   └── health.go     # Health check
│   └── response/         # HTTP utilities
│       └── response.go   # Response helpers
└── bin/                  # Build artifacts
```

## Domain Modules

### Cargo Domain
**Responsibilities:**
- Manage cargo lifecycle (create, track, status updates)
- Associate cargo with vessels
- Track cargo journey from origin to destination

**Entities:**
- Cargo (ID, Description, Origin, Destination, Status, VesselID)
- Status enum (Pending, InTransit, Delivered)

**Operations:**
- Create cargo
- List all cargos
- Get cargo by ID
- Update cargo status

**Storage:** PostgreSQL with foreign key to vessels table

### Vessel Domain
**Responsibilities:**
- Provide vessel information
- Support cargo assignment operations

**Entities:**
- Vessel (ID, Name, Capacity, CurrentLocation)

**Operations:**
- List all vessels
- Get vessel by ID
- Create vessel

**Storage:** PostgreSQL with UUID primary keys

### Tracking Domain
**Responsibilities:**
- Record cargo movement events and location updates
- Maintain immutable audit trail of cargo journey
- Associate tracking events with cargo and vessels

**Entities:**
- Tracking (ID, CargoID, Location, Status, EventType, Timestamp, VesselID, Notes, CreatedAt)
- Status enum (Pending, InTransit, Delivered)
- EventType enum (Loaded, Departed, Arrived, InTransit, Delivered, CustomsCleared)

**Operations:**
- Create tracking entry (append-only)
- List all tracking entries
- Get tracking entry by ID
- Get tracking history by cargo ID

**Storage:** PostgreSQL with foreign key to cargos table

**Design Note:** Tracking entries are immutable and append-only. No update or delete operations to maintain audit trail integrity.

## Data Flow

```
HTTP Request
    ↓
Router (gorilla/mux)
    ↓
Middleware (Recovery → Logging)
    ↓
Handler (validates input, formats response)
    ↓
Service Interface (business logic abstraction)
    ↓
Service Implementation (domain operations)
    ↓
Domain Model
    ↓
Storage Layer (PostgreSQL via sqlx)
```

## Design Patterns

### Dependency Injection
Services injected at server initialization:

```go
vesselService := vessel.NewService()
cargoService := cargo.NewService()
trackingService := tracking.NewService()
srv := server.New("8080", vesselService, cargoService, trackingService)
```

### Interface Segregation
Service interfaces defined in handler packages to avoid circular dependencies:

```go
type ICargoService interface {
    Create(cargo Cargo) (Cargo, error)
    GetAll() []Cargo
    GetByID(id string) (Cargo, error)
    UpdateStatus(id string, status Status) (Cargo, error)
}
```

### Response DTOs
Separate API contract from domain models:

```go
type cargoResponse struct {
    ID          string `json:"id"`
    Description string `json:"description"`
    Origin      string `json:"origin"`
    Destination string `json:"destination"`
    Status      string `json:"status"`
    VesselID    string `json:"vessel_id"`
}
```

### Domain Errors
Type-safe error handling with domain-specific errors:

```go
var (
    ErrCargoNotFound = errors.New("cargo not found")
    ErrInvalidStatus = errors.New("invalid status")
)
```

## Current Implementation

### Server Configuration
- Port: 8080
- Read timeout: 15s
- Write timeout: 15s
- Idle timeout: 60s
- Graceful shutdown: 30s

### Middleware
1. Recovery - Panic recovery with logging
2. Logging - Request/response with duration tracking

### Error Responses
Consistent JSON format:

```json
{
  "error": "error message"
}
```

HTTP status code mapping:
- 400: Validation errors, invalid input
- 404: Resource not found
- 500: Internal server errors

### Testing Strategy
- Unit tests with interface mocking (mockery)
- Handler tests with httptest
- Integration tests with testcontainers-go
- Table-driven test structure

## Design Decisions

### Why PostgreSQL with sqlx?
Provides production-ready persistence with explicit SQL control, minimal abstraction, and excellent performance. sqlx offers struct scanning while maintaining a SQL-first approach that aligns with clean architecture.

### Why Interfaces in Handler Package?
Avoids circular dependencies between handler and service packages. Enables clean mocking for handler tests without importing service implementations.

### Why Separate Response DTOs?
Decouples API contract from domain evolution. Allows domain model changes without breaking API compatibility. Provides control over JSON serialization.

### Why Domain-Specific Errors?
Type-safe error handling with `errors.Is()`. Clear error semantics. Enables proper HTTP status code mapping.

### Why Modular Monolith?
Simple deployment and development. Clear domain boundaries. Reduced operational complexity.
