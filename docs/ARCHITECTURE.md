# Architecture

## Index

1. [System Design](#1-system-design)
2. [Database Model](#2-database-model)
3. [Events Model](#3-events-model)
4. [Layer Architecture](#4-layer-architecture)
5. [Folder Structure](#5-folder-structure)
6. [Data Flow](#6-data-flow)
7. [Migration Strategy](#7-migration-strategy)

## 1. System Design

```mermaid
graph TB
    Client[HTTP Client]

    subgraph Application["Cargo Tracker Application"]
        API[API Server<br/>HTTP Endpoints<br/>Request/Response]
    end

    DB[(PostgreSQL<br/>Primary Data Store)]
    Kafka[(Apache Kafka<br/>Message Broker)]

    Client -->|HTTP Requests| API
    API -->|Read/Write| DB
    API -->|Publish Events| Kafka
    Kafka -->|Consume Events| API
    API -->|Persist Events| DB
```

The system consists of three primary components:

**Application**: The Cargo Tracker API server is a single Go binary that handles all HTTP requests, business logic, and data operations. It exposes RESTful endpoints for managing vessels, cargo, and tracking information. The application implements Clean Architecture with clear separation between handlers, services, domain models, and storage layers.

**PostgreSQL Database**: Serves as the primary data store for all persistent data including vessels, cargo, tracking entries, and events. The database maintains referential integrity through foreign key constraints and uses indexes for query optimization. All transactional operations are performed directly against PostgreSQL, ensuring ACID compliance for critical business operations.

**Apache Kafka**: Functions as the message broker for event-driven architecture. When cargo status changes occur, the application publishes events to Kafka topics. Background consumers process these events asynchronously and persist them to the events table, creating an immutable audit trail. This decoupling ensures that domain operations succeed independently of event processing, providing system resilience and eventual consistency for audit requirements.

The data flow is straightforward: clients make HTTP requests to the API server, which processes business logic and persists changes to PostgreSQL. Status changes trigger event publication to Kafka, which are then consumed and stored back to PostgreSQL for audit purposes. This architecture balances simplicity with scalability, allowing the system to handle high throughput while maintaining operational simplicity.

## 2. Database Model

```mermaid
erDiagram
    VESSELS ||--o{ CARGOS : "has many"
    CARGOS ||--o{ TRACKINGS : "has many"
    CARGOS ||--o{ CARGO_EVENTS : "has many"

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

    CARGO_EVENTS {
        uuid id PK
        integer cargo_id FK
        text old_status
        text new_status
        timestamp timestamp
        timestamp created_at
    }
```

The database follows a relational design with four primary tables:

**vessels**: Stores vessel information with UUID primary keys for global uniqueness. Each vessel has a name, capacity, and current location. Indexes on name and current_location optimize common query patterns.

**cargos**: Contains shipment information with SERIAL primary keys for simplicity. Each cargo references a vessel via foreign key, includes origin/destination details, and tracks current status. The status field uses title case with spaces ("Pending", "In Transit", "Delivered"). Indexes on vessel_id enable efficient joins while status indexes support filtering operations.

**trackings**: Maintains an append-only audit trail of cargo movements with UUID primary keys. Each entry references a cargo and records location, status (lowercase with underscores: "pending", "in_transit", "delivered"), and timestamp. The table has no updated_at column as entries are immutable. Indexes on cargo_id and timestamp support history queries and temporal ordering.

**cargo_events**: Stores event-sourced status changes with UUID primary keys. Each event captures the transition from old_status to new_status, including both business timestamp (when the change occurred) and created_at (when the event was persisted). This table is populated asynchronously by Kafka consumers and maintains eventual consistency with the cargo state. The append-only design ensures complete audit trail reconstruction.

## 3. Events Model

The system uses event-driven architecture to maintain an immutable audit trail of cargo status changes.

**Event Type**: `CargoStatusChanged`

**Topic**: `cargo.status.changed`

**Event Structure**:
- `id` (UUID): Unique event identifier assigned by storage
- `cargo_id` (int): Reference to the cargo entity
- `old_status` (string): Previous status value
- `new_status` (string): New status value
- `timestamp` (time.Time): Business time when status change occurred
- `created_at` (time.Time): System time when event was persisted

**Event Flow**:
1. Service layer updates cargo status in PostgreSQL (synchronous, transactional)
2. After successful database update, service publishes event to Kafka topic
3. Event publishing is best-effort; failures are logged but don't prevent the operation
4. Kafka consumer running in background goroutine processes events from the topic
5. Consumer persists events to cargo_events table for audit trail
6. Failed message processing triggers nack, allowing Kafka to redeliver

**Design Characteristics**:
- **Eventual Consistency**: Events are persisted asynchronously after cargo state updates
- **Resilience**: Domain operations succeed even if event publishing fails
- **Idempotency**: Events use UUID identifiers to prevent duplicate processing
- **Durability**: Kafka provides message persistence and delivery guarantees
- **At-Least-Once Delivery**: Consumer group configuration ensures events are not lost

The event model supports complete audit trail reconstruction, regulatory compliance, and temporal queries. Events are never modified or deleted, ensuring historical integrity. The separation between cargo state (strong consistency) and event log (eventual consistency) provides system resilience while maintaining audit requirements.

## 4. Layer Architecture

```mermaid
graph TB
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
        I[Config<br/>Database<br/>Pagination<br/>Response<br/>Event]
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

## 5. Folder Structure

```
cargo-tracker/
├── cmd/
│   ├── api/                    # API server entry point
│   │   └── main.go             # Application initialization, dependency injection
│   └── migrate/                # Database migration CLI
│       └── main.go             # Migration command execution
│
├── internal/
│   ├── cargo/                  # Cargo domain module
│   │   ├── domain.go           # Cargo entity, Status enum
│   │   ├── error.go            # Domain-specific errors
│   │   ├── handler.go          # HTTP handlers, DTOs, IService interface
│   │   ├── service.go          # Business logic, Storage interface
│   │   ├── storage.go          # PostgresStorage, Model, mapper
│   │   ├── handler_test.go     # Handler unit tests
│   │   ├── service_test.go     # Service unit tests
│   │   ├── storage_test.go     # Integration tests
│   │   └── mocks/              # Generated mocks
│   │
│   ├── vessel/                 # Vessel domain module
│   │   └── (same structure as cargo)
│   │
│   ├── tracking/               # Tracking domain module
│   │   └── (same structure as cargo)
│   │
│   ├── event/                  # Event-driven architecture
│   │   ├── event.go            # Event type definitions
│   │   ├── publisher.go        # Publisher interface, Kafka implementation
│   │   ├── consumer.go         # Event consumer, message processing
│   │   └── storage.go          # Event persistence
│   │
│   ├── server/                 # HTTP server infrastructure
│   │   └── server.go           # Router, middleware, health endpoints
│   │
│   ├── cfg/                    # Configuration management
│   │   └── cfg.go              # Environment variable loading
│   │
│   ├── database/               # Database infrastructure
│   │   └── database.go         # Connection pooling, sqlx setup
│   │
│   ├── pagination/             # Pagination utilities
│   │   └── pagination.go       # Generic pagination logic
│   │
│   └── response/               # Response helpers
│       └── response.go         # JSON response formatting
│
└── migrations/                 # Database migrations
    ├── 000001_create_vessels.up.sql
    ├── 000001_create_vessels.down.sql
    └── ...
```

**Key Organizational Principles**:

**Domain Modules**: Each business domain (cargo, vessel, tracking) is organized as an independent module with consistent internal structure. All domain-related files are colocated, making it easy to understand and modify domain logic without navigating multiple directories.

**Entry Points**: The `cmd/` directory contains application entry points. `cmd/api/main.go` initializes the HTTP server with dependency injection, while `cmd/migrate/main.go` provides database migration commands.

**Infrastructure Separation**: Cross-cutting concerns (server, database, configuration, pagination, response) are separated from domain logic in dedicated packages under `internal/`. This separation ensures infrastructure changes don't impact business logic.

**Event System**: Event-driven architecture components are grouped in `internal/event/`, containing publisher interfaces, consumer logic, and event persistence. This isolation makes the event system easy to understand and maintain independently.

**Testing**: Tests are colocated with implementation files using Go's `_test.go` convention. Each domain module contains handler tests (with mocked services), service tests (with mocked storage), and integration tests (with real databases using testcontainers).

**Migrations**: Database schema changes are version-controlled in the `migrations/` directory using numbered files with descriptive names, supporting both forward (up) and rollback (down) migrations.

## 6. Data Flow

```mermaid
sequenceDiagram
    participant Client
    participant Handler as Handler Layer
    participant Service as Service Layer
    participant Storage as Storage Layer
    participant DB as PostgreSQL
    participant Kafka as Apache Kafka

    Client->>Handler: HTTP Request (JSON)
    Handler->>Handler: Parse and validate input
    Handler->>Service: Call business method
    Service->>Service: Apply business rules
    Service->>Storage: Execute data operation
    Storage->>DB: Execute SQL query
    DB-->>Storage: Return result set
    Storage->>Storage: Map rows to domain entity
    Storage-->>Service: Return domain entity
    Service->>Kafka: Publish event (async, best-effort)
    Service-->>Handler: Return result
    Handler->>Handler: Map entity to response DTO
    Handler-->>Client: JSON Response

    Note over Kafka: Background consumer
    Kafka->>Kafka: Process event message
    Kafka->>DB: Persist to cargo_events table
```

**Request Flow**:

1. **Client Request**: HTTP client sends JSON request to API endpoint
2. **Handler Processing**: Handler parses request body, validates input, and extracts parameters
3. **Service Invocation**: Handler calls service method through interface, passing domain entities
4. **Business Logic**: Service applies domain rules and orchestrates operations
5. **Data Access**: Service calls storage interface method to persist or query data
6. **Database Operation**: Storage executes SQL query against PostgreSQL
7. **Entity Mapping**: Storage maps database result rows to domain entities
8. **Event Publishing**: Service publishes status change events to Kafka (asynchronous, non-blocking)
9. **Response Mapping**: Handler converts domain entity to response DTO
10. **Client Response**: Handler serializes DTO to JSON and returns HTTP response

**Data Transformations**:
- **Inbound**: HTTP JSON → Request DTO → Domain Entity → Storage Model → SQL Parameters
- **Outbound**: SQL Result → Storage Model → Domain Entity → Response DTO → HTTP JSON

**Event Processing**:
- Events are published after successful database operations
- Publishing failures are logged but don't prevent request success
- Background Kafka consumer processes events from topic
- Consumer persists events to cargo_events table for audit trail
- Failed event processing triggers message redelivery

**Error Handling**:
- Storage layer translates database errors to domain errors
- Service layer propagates domain errors to handlers
- Handlers map domain errors to appropriate HTTP status codes (404, 400, 500)
- Event publishing errors are logged but don't fail requests

## 7. Migration Strategy

The application uses `golang-migrate/migrate` for database schema version management.

**Migration Files**: Located in `/migrations` directory with sequential numbering and descriptive names:
- Format: `NNNNNN_description.up.sql` (forward migration)
- Format: `NNNNNN_description.down.sql` (rollback migration)
- Example: `000001_create_vessels.up.sql`, `000001_create_vessels.down.sql`

**Version Tracking**: The migrate tool maintains a `schema_migrations` table in PostgreSQL that tracks:
- Current schema version number
- Dirty state flag (indicates incomplete migration)
- Last migration timestamp

**Migration Process**:
- Migrations run sequentially in numerical order
- Each migration wraps operations in a transaction where possible
- Failed migrations mark the database as "dirty" to prevent further changes
- Dirty state must be manually resolved before continuing

**Rollback Support**: Every migration includes a corresponding down file that reverses the changes, enabling safe rollback to previous schema versions. Down migrations should cleanly undo the corresponding up migration without data loss.
