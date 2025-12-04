# Architecture

## 1. System Overview

Cargo Tracker is a RESTful API service for logistics management that tracks cargo shipments via vessels. The system follows **Clean Architecture** principles organized as a **Modular Monolith**, emphasizing clear layer separation, domain-driven design, and testability.

**Key Capabilities:**
- Vessel management and tracking
- Cargo lifecycle management (creation, status updates, assignment to vessels)
- Immutable tracking history with audit trail
- Paginated list operations for scalability
- Health monitoring and graceful shutdown

**Architecture Style:**
- **Modular Monolith**: Clear domain boundaries with independent modules
- **Clean Architecture**: Dependency inversion with interface-based abstractions
- **Domain-Driven Design**: Business logic encapsulated in domain modules

## 2. Architecture Principles

The system adheres to the following architectural principles:

**Clean Architecture with Layer Separation**
- Dependencies point inward toward domain logic
- Outer layers depend on inner layers, never the reverse
- Domain layer has no external dependencies

**Interface-Based Contracts**
- Service and storage layers use interface abstractions
- Enables testability through dependency injection
- Facilitates mocking and unit testing

**Domain-Driven Design**
- Business logic organized by domain concepts (Cargo, Vessel, Tracking)
- Domain models represent core business entities
- Domain-specific errors for type-safe error handling

**Explicit Over Implicit**
- SQL queries written explicitly (no heavy ORM)
- Manual model-to-domain mapping for control
- Clear error handling and propagation

## 3. Component Architecture

```mermaid
graph TB
    Client[HTTP Client]
    API[API Server<br/>cmd/api]
    Server[Server Infrastructure<br/>internal/server<br/>Router, Middleware, Health]

    subgraph "Domain Modules"
        Cargo[Cargo Domain<br/>internal/cargo]
        Vessel[Vessel Domain<br/>internal/vessel]
        Tracking[Tracking Domain<br/>internal/tracking]
    end

    subgraph "Infrastructure Layer"
        Config[Configuration<br/>internal/cfg]
        DB[Database<br/>internal/database]
        Pagination[Pagination<br/>internal/pagination]
        Response[Response Utils<br/>internal/response]
    end

    Postgres[(PostgreSQL<br/>Database)]
    Migrate[Migration CLI<br/>cmd/migrate]

    Client -->|HTTP Requests| Server
    API --> Config
    API --> DB
    API --> Server
    API --> Cargo
    API --> Vessel
    API --> Tracking
    Server --> Cargo
    Server --> Vessel
    Server --> Tracking
    Server --> Response
    Server --> Pagination
    Cargo --> DB
    Vessel --> DB
    Tracking --> DB
    DB --> Postgres
    Migrate -->|Schema Migrations| Postgres
```

**Component Responsibilities:**

- **API Server** (`cmd/api`): Application entry point, dependency injection, graceful shutdown
- **Server Infrastructure** (`internal/server`): HTTP routing, middleware, request lifecycle
- **Domain Modules**: Business logic, domain rules, data operations (cargo, vessel, tracking)
- **Infrastructure Layer**: Cross-cutting concerns (config, database, pagination, responses)
- **PostgreSQL**: Persistent data storage with relational integrity
- **Migration CLI** (`cmd/migrate`): Database schema version management

## 4. Layer Architecture

```mermaid
graph LR
    subgraph "Handler Layer"
        H[handler.go<br/>HTTP Handlers<br/>Request/Response DTOs<br/>IService Interface]
    end

    subgraph "Service Layer"
        S[service.go<br/>Business Logic<br/>Domain Rules<br/>Orchestration]
    end

    subgraph "Domain Layer"
        D[domain.go<br/>Core Entities<br/>Status/Event Enums]
        E[error.go<br/>Domain Errors]
    end

    subgraph "Storage Layer"
        ST[storage.go<br/>Storage Interface<br/>PostgresStorage<br/>Model Mapper]
    end

    subgraph "Infrastructure"
        I[Config<br/>Database<br/>Pagination<br/>Response]
    end

    DB[(PostgreSQL)]

    H -->|Uses Interface| S
    S -->|Uses| D
    S -->|Throws| E
    S -->|Uses Interface| ST
    ST -->|Maps to/from| D
    ST -->|SQL Queries| DB
    H -->|Uses| I
    ST -->|Uses| I
```

**Layer Responsibilities:**

1. **Handler Layer** (HTTP/Presentation)
   - HTTP request/response handling
   - Input validation and parsing
   - Response formatting (DTOs)
   - Service interface definitions (to avoid circular dependencies)

2. **Service Layer** (Business Logic)
   - Domain operations orchestration
   - Business rule enforcement
   - Error handling and propagation
   - Interface implementation

3. **Domain Layer** (Models)
   - Core business entities
   - Domain-specific types and enums
   - Domain errors with semantic meaning
   - No external dependencies

4. **Storage Layer** (Data Access)
   - Repository pattern implementation
   - Database operations (CRUD)
   - SQL query execution
   - Model-to-domain mapping
   - Error translation

**Dependency Rules:**
- Handler depends on Service interface (not implementation)
- Service depends on Storage interface and Domain models
- Storage depends on Domain models
- Domain layer is independent
- All layers can use Infrastructure utilities

## 5. Domain Modules

The system is organized into three domain modules, each following the same structural pattern.

### Cargo Domain

**Responsibilities:**
- Manage cargo lifecycle (create, track, status updates)
- Associate cargo with vessels
- Track cargo journey from origin to destination

**Core Entity:**
```go
type Cargo struct {
    ID          int
    VesselID    string  // UUID reference to vessel
    Description string
    Origin      string
    Destination string
    Status      Status  // Pending, InTransit, Delivered
}
```

**Status Enum:**
- `Pending`: Cargo awaiting shipment
- `InTransit`: Cargo currently being transported
- `Delivered`: Cargo successfully delivered to destination

**Operations:**
- `Create(cargo)` - Create new cargo shipment
- `GetAll(params)` - List all cargos with pagination
- `GetByID(id)` - Retrieve specific cargo by ID
- `UpdateStatus(id, status)` - Update cargo status

**Storage:**
- Table: `cargos`
- Primary Key: SERIAL integer (auto-increment)
- Foreign Key: `vessel_id` → `vessels(id)`
- Indexes: `vessel_id`, `status`

**Domain Errors:**
- `ErrCargoNotFound` - Cargo with given ID does not exist
- `ErrVesselNotFound` - Referenced vessel does not exist
- `ErrMissingOrigin` - Origin location not provided
- `ErrMissingDestination` - Destination location not provided

### Vessel Domain

**Responsibilities:**
- Provide vessel information for cargo assignment
- Track vessel capacity and location
- Support cargo operations

**Core Entity:**
```go
type Vessel struct {
    ID              string  // UUID
    Name            string
    Capacity        int
    CurrentLocation string
}
```

**Operations:**
- `Create(vessel)` - Register new vessel
- `GetAll(params)` - List all vessels with pagination
- `GetByID(id)` - Retrieve specific vessel by ID

**Storage:**
- Table: `vessels`
- Primary Key: UUID (auto-generated)
- Indexes: `name`, `current_location`

**Domain Errors:**
- `ErrVesselNotFound` - Vessel with given ID does not exist
- `ErrMissingName` - Vessel name not provided
- `ErrInvalidCapacity` - Vessel capacity invalid

### Tracking Domain

**Responsibilities:**
- Record cargo movement events and location updates
- Maintain immutable audit trail of cargo journey
- Associate tracking events with cargo and vessels

**Core Entity:**
```go
type Tracking struct {
    ID        string    // UUID
    CargoID   int       // Reference to cargo
    Location  string
    Status    Status    // Pending, InTransit, Delivered
    Timestamp time.Time
}
```

**Status Enum:**
- `Pending`, `InTransit`, `Delivered` (same as Cargo)

**EventType Enum** (defined but not yet used):
- `Loaded`, `Departed`, `Arrived`, `InTransit`, `Delivered`, `CustomsCleared`

**Operations:**
- `Create(tracking)` - Create tracking entry (append-only)
- `GetAll(params)` - List all tracking entries with pagination
- `GetByID(id)` - Retrieve specific tracking entry
- `GetByCargoID(cargoID)` - Get tracking history for specific cargo

**Storage:**
- Table: `trackings`
- Primary Key: UUID (auto-generated)
- Foreign Key: `cargo_id` → `cargos(id)`
- Indexes: `cargo_id`, `timestamp`

**Domain Errors:**
- `ErrTrackingNotFound` - Tracking entry does not exist
- `ErrMissingTrackingID` - Tracking ID not provided
- `ErrMissingLocation` - Location not provided

**Design Note:**
Tracking entries are **immutable** and **append-only**. No update or delete operations to maintain audit trail integrity.

### Domain Module Structure Pattern

Each domain module follows this consistent structure:

```
internal/<domain>/
├── <domain>.go        # Domain entity and enums
├── error.go           # Domain-specific errors
├── handler.go         # HTTP handlers, DTOs, IService interface
├── service.go         # Service implementation (business logic)
├── storage.go         # Storage interface, PostgresStorage, Model, mapper
├── handler_test.go    # HTTP handler tests with mocked service
├── storage_test.go    # Integration tests with testcontainers
└── mocks/
    ├── mock_IService.go   # Generated service mock
    └── mock_Storage.go    # Generated storage mock
```

**Storage Layer Details:**

Each domain implements a Storage interface with common operations:

```go
type Storage interface {
    GetAll(ctx context.Context, params pagination.Params) (*pagination.Result[Entity], error)
    GetByID(ctx context.Context, id Type) (*Entity, error)
    Create(ctx context.Context, entity Entity) (*Entity, error)
    // Additional domain-specific operations
}
```

**PostgresStorage** implementation:
- Wraps `*sqlx.DB` for database operations
- Defines `Model` struct with `db` tags for column mapping
- Provides `ToEntity()` mapper method to convert Model to domain entity
- Uses context-aware operations (`GetContext`, `QueryRowContext`, `ExecContext`)
- Translates database errors to domain errors (e.g., `sql.ErrNoRows` → `ErrNotFound`)
- Handles foreign key constraint violations with semantic error messages

## 6. Infrastructure Components

### Server Infrastructure (`internal/server`)

**Components:**
- `server.go` - Server lifecycle, dependency injection, route registration
- `middleware.go` - Request middleware (Recovery, Logging)
- `health.go` - Health check endpoint

**Server Configuration:**
- Read timeout: 15 seconds
- Write timeout: 15 seconds
- Idle timeout: 60 seconds
- Graceful shutdown: 30 second timeout

**Middleware Stack** (applied in order):
1. **Recovery**: Catches panics, logs with zerolog, returns 500 response
2. **Logging**: Logs request method, path, status code, duration

**Router:**
- Library: `gorilla/mux`
- Routes registered centrally in `registerRoutes()`
- RESTful endpoint patterns

### Configuration Management (`internal/cfg`)

Environment-based configuration with sensible defaults:

**Configuration Fields:**
- `DBHost` - Database host (default: `localhost`)
- `DBPort` - Database port (default: `5432`)
- `DBUser` - Database user (default: `cargo_user`)
- `DBPassword` - Database password (default: `cargo_pass`)
- `DBName` - Database name (default: `cargo_tracker`)
- `DBSSLMode` - SSL mode (default: `disable`)
- `DatabaseDSN` - Full connection string (computed or from `DATABASE_URL`)
- `ServerPort` - HTTP server port (default: `8080`)
- `LogLevel` - Logging level (default: `info`)

**Loading Strategy:**
- Checks `DATABASE_URL` environment variable first (for containerized environments)
- Falls back to building DSN from individual `DB_*` variables
- Supports `getEnv(key, default)` helper for default values

### Database Connection (`internal/database`)

**Function:**
```go
func ConnectPostgres(dsn string) (*sqlx.DB, error)
```

**Features:**
- Uses `jmoiron/sqlx` for enhanced `database/sql`
- PostgreSQL driver via `lib/pq`
- Returns `*sqlx.DB` for struct scanning and named queries
- Shared connection pool across storage implementations

### Pagination Utility (`internal/pagination`)

Generic pagination support with type parameters:

**Constants:**
- `DefaultLimit = 20`
- `MaxLimit = 100`
- `DefaultOffset = 0`

**Types:**
```go
type Params struct {
    Limit  int
    Offset int
}

type Response struct {
    Limit   int  `json:"limit"`
    Offset  int  `json:"offset"`
    HasNext bool `json:"has_next"`
}

type Result[T any] struct {
    Data       []T      `json:"data"`
    Pagination Response `json:"pagination"`
}
```

**Function:**
- `ParseParams(r *http.Request)` - Extracts `limit` and `offset` from query parameters
- Enforces `MaxLimit` cap
- Validates positive values

**Usage in Storage:**
- Storage queries fetch `limit + 1` records
- `HasNext` set to `true` if extra record exists
- Extra record discarded before returning results

### Response Utilities (`internal/response`)

Consistent JSON response formatting:

**Functions:**
- `JSON(w, status, data)` - Encodes data as JSON with status code
- `Text(w, status, message)` - Sends plain text response
- `BadRequest(w, message)` - Returns 400 with error JSON
- `NotFound(w, message)` - Returns 404 with error JSON
- `InternalError(w, message)` - Returns 500 with error JSON

**Error Response Format:**
```json
{
  "error": "error message"
}
```

**Features:**
- Sets `Content-Type: application/json` header
- Logs encoding failures with zerolog

### Logging Infrastructure

**Library:** `rs/zerolog`

**Configuration:**
- Structured JSON logging to stderr
- Console-friendly output in development
- Contextual logging with fields (error, id, path, method, duration)

**Usage:**
- Middleware logs every request/response
- Storage layer logs database errors
- Panic recovery logs stack traces

## 7. Data Flow

```mermaid
sequenceDiagram
    participant Client
    participant Router as Router<br/>(gorilla/mux)
    participant MW as Middleware<br/>(Recovery → Logging)
    participant Handler as Handler Layer<br/>(handler.go)
    participant Service as Service Layer<br/>(service.go)
    participant Storage as Storage Layer<br/>(storage.go)
    participant DB as PostgreSQL

    Client->>Router: HTTP Request
    Router->>MW: Route to handler
    Note over MW: Recovery middleware<br/>Logging middleware
    MW->>Handler: Process request
    Handler->>Handler: Validate input
    Handler->>Handler: Parse request DTO
    Handler->>Service: Call business method
    Service->>Service: Apply business rules
    Service->>Service: Validate domain logic
    Service->>Storage: Query/Persist data
    Storage->>Storage: Build SQL query
    Storage->>DB: Execute SQL
    DB-->>Storage: Return rows
    Storage->>Storage: Scan to Model struct
    Storage->>Storage: Map Model to domain entity
    Storage-->>Service: Return domain entity
    Service->>Service: Process result
    Service-->>Handler: Return result or error
    Handler->>Handler: Map to response DTO
    Handler->>Handler: Format JSON
    Handler-->>MW: HTTP Response
    MW->>MW: Log request/response
    MW-->>Client: Return response
```

**Data Transformations:**

1. **Inbound (Client → Database):**
   - Request JSON → Request DTO → Domain Entity → Storage Model → SQL

2. **Outbound (Database → Client):**
   - SQL Rows → Storage Model → Domain Entity → Response DTO → Response JSON

**Error Propagation:**
- Storage errors translated to domain errors
- Service layer propagates domain errors
- Handler maps domain errors to HTTP status codes:
  - `ErrNotFound` → 404 Not Found
  - Validation errors → 400 Bad Request
  - Unknown errors → 500 Internal Server Error

## 8. Database Design

```mermaid
erDiagram
    VESSELS ||--o{ CARGOS : "has many"
    CARGOS ||--o{ TRACKINGS : "has many"

    VESSELS {
        uuid id PK
        text name
        integer capacity
        text current_location
        timestamp created_at
        timestamp updated_at
    }

    CARGOS {
        serial id PK
        uuid vessel_id FK
        text description
        text origin
        text destination
        text status
        timestamp created_at
        timestamp updated_at
    }

    TRACKINGS {
        uuid id PK
        integer cargo_id FK
        text location
        text status
        timestamp timestamp
        timestamp created_at
    }
```

### Table Schemas

#### `vessels`
```sql
CREATE TABLE vessels (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT NOT NULL,
    capacity INTEGER NOT NULL,
    current_location TEXT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_vessels_name ON vessels(name);
CREATE INDEX idx_vessels_current_location ON vessels(current_location);
```

**Design Notes:**
- UUID primary key for global uniqueness
- Indexes on `name` and `current_location` for common queries
- Timestamps for audit trail

#### `cargos`
```sql
CREATE TABLE cargos (
    id SERIAL PRIMARY KEY,
    vessel_id UUID NOT NULL REFERENCES vessels(id),
    description TEXT NOT NULL,
    origin TEXT NOT NULL,
    destination TEXT NOT NULL,
    status TEXT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_cargos_vessel_id ON cargos(vessel_id);
CREATE INDEX idx_cargos_status ON cargos(status);
```

**Design Notes:**
- SERIAL primary key for simpler integer IDs
- Foreign key constraint ensures vessel exists
- Indexes on `vessel_id` (for joins) and `status` (for filtering)
- `updated_at` updated on status changes

#### `trackings`
```sql
CREATE TABLE trackings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    cargo_id INTEGER NOT NULL REFERENCES cargos(id),
    location TEXT NOT NULL,
    status TEXT NOT NULL,
    timestamp TIMESTAMP NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_trackings_cargo_id ON trackings(cargo_id);
CREATE INDEX idx_trackings_timestamp ON trackings(timestamp);
```

**Design Notes:**
- UUID primary key for unique tracking events
- Foreign key to `cargos` for cargo history queries
- No `updated_at` field (append-only, immutable)
- Indexes on `cargo_id` (for history) and `timestamp` (for ordering)

### Migration Strategy

**Tool:** `golang-migrate/migrate`

**Location:** `/migrations` directory

**Naming Convention:**
- `000001_create_vessels_table.up.sql`
- `000001_create_vessels_table.down.sql`
- `000002_create_cargos_table.up.sql`
- `000002_create_cargos_table.down.sql`
- `000003_create_trackings_table.up.sql`
- `000003_create_trackings_table.down.sql`

**Migration CLI:** `cmd/migrate/main.go`

**Flags:**
- `--direction` - Migration direction (`up` or `down`, default: `up`)
- `--steps` - Number of migration steps (`0` for all, default: `0`)

**Environment Variables:**
- `MIGRATIONS_PATH` - Path to migration files (default: `file://migrations`)
- `DATABASE_URL` or individual `DB_*` variables

**Features:**
- Version tracking with `schema_migrations` table
- Dirty state detection (failed migration)
- Rollback support with down migrations
- Step-by-step or all-at-once migration

**Commands:**
```bash
go run cmd/migrate/main.go -direction up         # Apply all up migrations
go run cmd/migrate/main.go -direction down       # Rollback all migrations
go run cmd/migrate/main.go -direction up -steps 1   # Apply next migration
```

## 9. Design Patterns

### Dependency Injection

Services injected at server initialization in `cmd/api/main.go`:

```go
// Create storage implementations
cargoStore := cargo.NewPostgresStorage(db)
vesselStore := vessel.NewPostgresStorage(db)
trackingStore := tracking.NewPostgresStorage(db)

// Create services with storage dependencies
cargoService := cargo.NewService(cargoStore)
vesselService := vessel.NewService(vesselStore)
trackingService := tracking.NewService(trackingStore)

// Create server with service dependencies
srv := server.New("8080", vesselService, cargoService, trackingService)
```

**Benefits:**
- Decouples component construction from usage
- Enables testing with mock implementations
- Centralizes dependency graph
- Simplifies configuration

### Interface Segregation

Service interfaces defined in **handler packages** (not service packages) to avoid circular dependencies:

```go
// In internal/cargo/handler.go
type IService interface {
    Create(ctx context.Context, cargo Cargo) (*Cargo, error)
    GetAll(ctx context.Context, params pagination.Params) (*pagination.Result[Cargo], error)
    GetByID(ctx context.Context, id int) (*Cargo, error)
    UpdateStatus(ctx context.Context, id int, status Status) (*Cargo, error)
}
```

**Benefits:**
- Handlers depend only on service interface
- Service implementations live in service package
- No circular dependency between handler and service packages
- Clean mocking for handler tests

### Repository Pattern (Storage Layer)

Storage interfaces abstract data access with repository semantics:

```go
// In internal/cargo/storage.go
type Storage interface {
    GetAll(ctx context.Context, params pagination.Params) (*pagination.Result[Cargo], error)
    GetByID(ctx context.Context, id int) (*Cargo, error)
    Create(ctx context.Context, cargo Cargo) (*Cargo, error)
    UpdateStatus(ctx context.Context, id int, status Status) (*Cargo, error)
}

type PostgresStorage struct {
    db *sqlx.DB
}
```

**Key Elements:**
- **Interface**: Defines repository contract
- **PostgresStorage**: Concrete implementation with `*sqlx.DB`
- **Model struct**: Database representation with `db` tags
- **Mapper methods**: `ToEntity()` converts Model to domain entity
- **Error translation**: Database errors → domain errors

**Benefits:**
- Decouples domain logic from database specifics
- Enables testing with mock storage
- SQL-first approach (no heavy ORM abstraction)
- Explicit control over queries and mapping

### Response DTOs

Separate API contract from domain models with dedicated response DTOs:

```go
// In internal/cargo/handler.go
type cargoResponse struct {
    ID          int    `json:"id"`
    VesselID    string `json:"vessel_id"`
    Description string `json:"description"`
    Origin      string `json:"origin"`
    Destination string `json:"destination"`
    Status      string `json:"status"`
}

func ConversionResponse(c Cargo) cargoResponse {
    return cargoResponse{
        ID:          c.ID,
        VesselID:    c.VesselID,
        Description: c.Description,
        Origin:      c.Origin,
        Destination: c.Destination,
        Status:      string(c.Status),
    }
}
```

**Benefits:**
- Decouples API contract from domain evolution
- Allows domain model changes without breaking API
- Controls JSON serialization explicitly
- Prevents accidental exposure of internal fields

### Domain Errors

Type-safe error handling with domain-specific errors:

```go
// In internal/cargo/error.go
var (
    ErrCargoNotFound     = errors.New("cargo not found")
    ErrVesselNotFound    = errors.New("vessel not found")
    ErrMissingOrigin     = errors.New("missing origin")
    ErrMissingDestination = errors.New("missing destination")
)
```

**Usage with `errors.Is()`:**
```go
cargo, err := s.storage.GetByID(ctx, id)
if err != nil {
    if errors.Is(err, ErrCargoNotFound) {
        response.NotFound(w, "Cargo not found")
        return
    }
    response.InternalError(w, "Internal server error")
    return
}
```

**Benefits:**
- Type-safe error checking with `errors.Is()`
- Clear error semantics
- Enables proper HTTP status code mapping
- Consistent error handling across layers

## 10. Testing Strategy

The project uses a comprehensive multi-layer testing approach with both unit and integration tests.

### Testing Layers

#### Handler Tests (`handler_test.go`)
**Framework:** `httptest` for HTTP testing, `testify/assert` for assertions

**Mocking:** Service layer mocked using `mockery`-generated mocks

**Pattern:** Table-driven tests

**Coverage:**
- Request validation (missing fields, invalid formats)
- Response formatting (DTOs, status codes)
- Error handling (domain errors → HTTP errors)
- Pagination parameter parsing

**Example:**
```go
func TestListCargos(t *testing.T) {
    tests := []struct {
        name           string
        queryParams    string
        mockReturn     *pagination.Result[Cargo]
        mockError      error
        expectedStatus int
        expectedBody   string
    }{
        // Test cases...
    }
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            mockService := new(mocks.MockIService)
            mockService.On("GetAll", mock.Anything, mock.Anything).Return(tt.mockReturn, tt.mockError)
            // Test implementation...
        })
    }
}
```

#### Storage Integration Tests (`storage_test.go`)
**Framework:** `testcontainers-go` with PostgreSQL 16-alpine

**Setup:** Automatic container lifecycle management

**Migrations:** Applied via init scripts:
- `testdata/migration.sql` - Schema creation
- `testdata/seed.sql` - Test data

**Coverage:**
- CRUD operations
- Foreign key constraint validation
- Error cases (not found, constraint violations)
- Pagination logic

**Lifecycle:**
1. Start PostgreSQL container
2. Apply schema migrations
3. Seed test data
4. Run tests against real database
5. Automatically terminate container

**Benefits:**
- Real database interactions (no mocking)
- Validates SQL queries
- Tests foreign key constraints
- High confidence in data layer

#### Mock Generation
**Tool:** `mockery` (github.com/vektra/mockery)

**Mocked Interfaces:**
- `IService` (for handler tests)
- `Storage` (for service tests, if needed)

**Location:** `internal/<domain>/mocks/`

**Generation:**
```bash
make mock  # Regenerates all mocks
```

**Configuration:** Mocks generated per domain for:
- `IService` interface from handler.go
- `Storage` interface from storage.go

### Test Structure

```
internal/cargo/
├── handler_test.go       # HTTP handler unit tests
├── storage_test.go       # Database integration tests
├── testdata/
│   ├── migration.sql     # Test database schema
│   └── seed.sql          # Test data fixtures
└── mocks/
    ├── mock_IService.go  # Generated service mock
    └── mock_Storage.go   # Generated storage mock
```

### Test Execution

```bash
make test                     # All tests with race detection
go test -v ./internal/cargo/  # Single domain tests
go test -race -run TestName ./internal/cargo/  # Specific test
```

### Testing Conventions
- External package testing (`package cargo_test`) for handler tests
- Table-driven test structure for multiple scenarios
- Descriptive test names: `TestFunctionName_Scenario`
- Mock expectations set up before each test case
- Assert all relevant response fields

## 11. Configuration & Deployment

### Environment Variables

**Database Configuration:**
- `DATABASE_URL` - Full PostgreSQL connection string (overrides individual variables if set)
- `DB_HOST` - Database host (default: `localhost`)
- `DB_PORT` - Database port (default: `5432`)
- `DB_USER` - Database user (default: `cargo_user`)
- `DB_PASSWORD` - Database password (default: `cargo_pass`)
- `DB_NAME` - Database name (default: `cargo_tracker`)
- `DB_SSLMODE` - SSL mode (default: `disable`)

**Application Configuration:**
- `APP_PORT` - HTTP server port (default: `8080`)
- `LOG_LEVEL` - Logging level (default: `info`)

**Migration Configuration:**
- `MIGRATIONS_PATH` - Path to migration files (default: `file://migrations`)

### Server Configuration

**Timeouts:**
- Read timeout: 15 seconds
- Write timeout: 15 seconds
- Idle timeout: 60 seconds

**Graceful Shutdown:**
- Timeout: 30 seconds
- Triggered by: SIGINT, SIGTERM
- Waits for in-flight requests to complete

**Middleware Stack:**
1. Recovery - Panic recovery with logging
2. Logging - Request/response logging with duration

**Router:**
- Library: gorilla/mux
- Method-based routing (GET, POST, PUT)
- Path parameters: `{id}`, `{cargoID}`

### Commands

#### API Server (`cmd/api/main.go`)

**Run:**
```bash
go run cmd/api/main.go
```

**Docker:**
```bash
make up         # Start services with docker-compose
make down       # Stop services
```

**Initialization Sequence:**
1. Configure zerolog for console output
2. Load configuration from environment
3. Connect to PostgreSQL database
4. Create storage implementations
5. Create service instances
6. Initialize HTTP server with routes
7. Start server and listen for requests
8. Handle graceful shutdown on signals

**Responsibilities:**
- Application bootstrapping
- Dependency injection
- Server lifecycle management
- Signal handling (SIGINT, SIGTERM)

#### Migration CLI (`cmd/migrate/main.go`)

**Run:**
```bash
go run cmd/migrate/main.go -direction up         # Apply all migrations
go run cmd/migrate/main.go -direction down       # Rollback all migrations
go run cmd/migrate/main.go -direction up -steps 1   # Apply next migration
```

**Makefile:**
```bash
make migrate-up      # Apply all up migrations
make migrate-down    # Rollback all migrations
```

**Flags:**
- `-direction` - Migration direction (`up` or `down`, default: `up`)
- `-steps` - Number of steps (`0` for all, default: `0`)

**Features:**
- Connects to database using configuration
- Applies or rolls back schema migrations
- Reports current migration version
- Detects dirty state (failed migration)
- Supports custom migrations path

**Responsibilities:**
- Database schema version management
- Migration application and rollback
- Version status reporting

## 12. Design Decisions & Trade-offs

### Why PostgreSQL with sqlx?

**Decision:** Use PostgreSQL with `jmoiron/sqlx` instead of an ORM.

**Rationale:**
- **Production-ready**: PostgreSQL offers ACID compliance, reliability, and rich feature set
- **Explicit SQL control**: Write queries explicitly instead of relying on ORM magic
- **Minimal abstraction**: sqlx adds struct scanning without hiding SQL
- **Performance**: Direct SQL avoids N+1 queries and ORM overhead
- **Alignment with Clean Architecture**: Storage layer controls data access explicitly

**Trade-offs:**
- More boilerplate (manual query writing, struct mapping)
- No automatic schema migrations from models
- Requires understanding SQL

### Why Interfaces in Handler Package?

**Decision:** Define service interfaces (`IService`) in handler packages, not service packages.

**Rationale:**
- **Avoids circular dependencies**: Handlers import services; if services defined interfaces, services would need to import handlers for DTOs
- **Clean mocking**: Handlers depend on interface, making tests straightforward
- **Follows Dependency Inversion Principle**: High-level handler defines contract, low-level service implements it

**Trade-offs:**
- Interface and implementation in different packages
- Requires discipline to keep interface aligned with implementation

### Why Separate Response DTOs?

**Decision:** Use dedicated response DTOs instead of exposing domain models directly in HTTP responses.

**Rationale:**
- **Decouples API contract from domain evolution**: Domain models can change without breaking API
- **API stability**: Version API responses independently of internal changes
- **Control over serialization**: Explicit JSON tags, omitempty, computed fields
- **Security**: Prevents accidental exposure of internal fields

**Trade-offs:**
- Mapping boilerplate between domain models and DTOs
- Duplication of struct definitions

### Why Domain-Specific Errors?

**Decision:** Define domain-specific error variables (e.g., `ErrCargoNotFound`) instead of plain strings.

**Rationale:**
- **Type-safe error handling**: Use `errors.Is()` for reliable error checking
- **Clear error semantics**: Named errors convey meaning
- **HTTP status mapping**: Easy to map domain errors to HTTP status codes
- **Consistent error handling**: Same error across layers

**Trade-offs:**
- Requires defining error variables upfront
- Need to wrap or translate errors at layer boundaries

### Why Modular Monolith?

**Decision:** Organize as modular monolith with clear domain modules instead of microservices.

**Rationale:**
- **Simple deployment**: Single binary, single database
- **Development velocity**: No distributed system complexity
- **Clear domain boundaries**: Modules encapsulate domains without network overhead
- **Operational simplicity**: No service discovery, no distributed tracing
- **Easy to split later**: Modules can become microservices if needed

**Trade-offs:**
- Shared database coupling
- Single deployment unit (can't scale domains independently)
- Requires discipline to maintain module boundaries

### Why Append-Only Tracking?

**Decision:** Make tracking entries immutable and append-only (no update/delete operations).

**Rationale:**
- **Audit trail integrity**: Complete history of cargo movements preserved
- **Compliance**: Regulatory requirements for logistics tracking
- **Data integrity**: No risk of accidental data loss or tampering
- **Temporal queries**: Can reconstruct state at any point in time
- **Simplified concurrency**: No conflicts from concurrent updates

**Trade-offs:**
- Cannot correct mistakes (must add compensating entries)
- Storage grows over time (needs archival strategy)
- No soft delete for tracking entries
