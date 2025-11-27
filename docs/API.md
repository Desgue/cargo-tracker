# API Reference

Base URL: `http://localhost:8080`

## Health Check

### Get Health Status

```http
GET /health
```

**Response 200 OK**
```json
{
  "status": "ok"
}
```

## Vessels

### List All Vessels

```http
GET /vessels
GET /vessels?limit=20&offset=0
```

**Query Parameters** (optional)
- `limit` (integer) - Number of results per page (default: 20, max: 100)
- `offset` (integer) - Number of results to skip (default: 0)

**Response 200 OK** (without pagination)
```json
[
  {
    "id": "vessel-1",
    "name": "Atlantic Star",
    "capacity": 50000,
    "current_location": "Port of Rotterdam"
  },
  {
    "id": "vessel-2",
    "name": "Pacific Dream",
    "capacity": 75000,
    "current_location": "Port of Singapore"
  }
]
```

**Response 200 OK** (with pagination)
```json
{
  "data": [
    {
      "id": "vessel-1",
      "name": "Atlantic Star",
      "capacity": 50000,
      "current_location": "Port of Rotterdam"
    }
  ],
  "pagination": {
    "limit": 20,
    "offset": 0,
    "has_next": true
  }
}
```

### Get Vessel by ID

```http
GET /vessels/{id}
```

**Path Parameters**
- `id` (string, required) - Vessel ID

**Response 200 OK**
```json
{
  "id": "vessel-1",
  "name": "Atlantic Star",
  "capacity": 50000,
  "current_location": "Port of Rotterdam"
}
```

**Response 404 Not Found**
```json
{
  "error": "vessel not found"
}
```

### Create Vessel

```http
POST /vessels
Content-Type: application/json
```

**Request Body**
```json
{
  "name": "Pacific Dream",
  "capacity": 75000,
  "current_location": "Port of Singapore"
}
```

**Fields**
- `name` (string, required) - Vessel name
- `capacity` (integer, required) - Vessel capacity (must be greater than 0)
- `current_location` (string, required) - Current location of the vessel

**Response 201 Created**
```json
{
  "id": "a1b2c3d4-e5f6-4a5b-8c9d-0e1f2a3b4c5d",
  "name": "Pacific Dream",
  "capacity": 75000,
  "current_location": "Port of Singapore"
}
```

**Response 400 Bad Request**
```json
{
  "error": "name is required"
}
```

Possible validation errors:
- `"name is required"` - Missing or empty name
- `"capacity must be greater than zero"` - Invalid capacity
- `"current location is required"` - Missing or empty location

## Cargos

### List All Cargos

```http
GET /cargos
GET /cargos?limit=20&offset=0
```

**Query Parameters** (optional)
- `limit` (integer) - Number of results per page (default: 20, max: 100)
- `offset` (integer) - Number of results to skip (default: 0)

**Response 200 OK** (without pagination)
```json
[
  {
    "id": "cargo-123",
    "description": "Electronics shipment",
    "origin": "Shanghai",
    "destination": "Los Angeles",
    "status": "In Transit",
    "vessel_id": "vessel-1"
  }
]
```

**Response 200 OK** (with pagination)
```json
{
  "data": [
    {
      "id": "cargo-123",
      "description": "Electronics shipment",
      "origin": "Shanghai",
      "destination": "Los Angeles",
      "status": "In Transit",
      "vessel_id": "vessel-1"
    }
  ],
  "pagination": {
    "limit": 20,
    "offset": 0,
    "has_next": false
  }
}
```

### Create Cargo

```http
POST /cargos
Content-Type: application/json
```

**Request Body**
```json
{
  "description": "Electronics shipment",
  "origin": "Shanghai",
  "destination": "Los Angeles",
  "vessel_id": "vessel-1"
}
```

**Fields**
- `description` (string, required) - Cargo description
- `origin` (string, required) - Origin location
- `destination` (string, required) - Destination location
- `vessel_id` (string, required) - Assigned vessel ID

**Response 201 Created**
```json
{
  "id": "cargo-123",
  "description": "Electronics shipment",
  "origin": "Shanghai",
  "destination": "Los Angeles",
  "status": "Pending",
  "vessel_id": "vessel-1"
}
```

**Response 400 Bad Request**
```json
{
  "error": "invalid request body"
}
```

### Get Cargo by ID

```http
GET /cargos/{id}
```

**Path Parameters**
- `id` (string, required) - Cargo ID

**Response 200 OK**
```json
{
  "id": "cargo-123",
  "description": "Electronics shipment",
  "origin": "Shanghai",
  "destination": "Los Angeles",
  "status": "In Transit",
  "vessel_id": "vessel-1"
}
```

**Response 404 Not Found**
```json
{
  "error": "cargo not found"
}
```

### Update Cargo Status

```http
PUT /cargos/{id}/status
Content-Type: application/json
```

**Path Parameters**
- `id` (string, required) - Cargo ID

**Request Body**
```json
{
  "status": "delivered"
}
```

**Fields**
- `status` (string, required) - New cargo status
  - Valid values: `Pending`, `In Transit`, `Delivered`

**Response 200 OK**
```json
{
  "id": "cargo-123",
  "description": "Electronics shipment",
  "origin": "Shanghai",
  "destination": "Los Angeles",
  "status": "Delivered",
  "vessel_id": "vessel-1"
}
```

**Response 400 Bad Request**
```json
{
  "error": "invalid status"
}
```

**Response 404 Not Found**
```json
{
  "error": "cargo not found"
}
```

## Tracking

### List All Tracking Entries

```http
GET /tracking
GET /tracking?limit=20&offset=0
```

**Query Parameters** (optional)
- `limit` (integer) - Number of results per page (default: 20, max: 100)
- `offset` (integer) - Number of results to skip (default: 0)

**Response 200 OK** (without pagination)
```json
[
  {
    "id": "tracking-uuid-1",
    "cargo_id": 1,
    "location": "Port of Rotterdam",
    "status": "pending",
    "timestamp": "2025-11-04T10:00:00Z"
  },
  {
    "id": "tracking-uuid-2",
    "cargo_id": 1,
    "location": "Atlantic Ocean",
    "status": "in_transit",
    "timestamp": "2025-11-05T10:00:00Z"
  }
]
```

**Response 200 OK** (with pagination)
```json
{
  "data": [
    {
      "id": "tracking-uuid-1",
      "cargo_id": 1,
      "location": "Port of Rotterdam",
      "status": "pending",
      "timestamp": "2025-11-04T10:00:00Z"
    }
  ],
  "pagination": {
    "limit": 20,
    "offset": 0,
    "has_next": true
  }
}
```

### Create Tracking Entry

```http
POST /tracking
Content-Type: application/json
```

**Request Body**
```json
{
  "cargo_id": 1,
  "location": "Port of New York",
  "status": "delivered",
  "timestamp": "2025-11-06T15:30:00Z"
}
```

**Fields**
- `cargo_id` (integer, required) - Associated cargo ID
- `location` (string, required) - Current/recorded location
- `status` (string, required) - Cargo status at this point
  - Valid values: `pending`, `in_transit`, `delivered`
- `timestamp` (string, required) - When this event occurred (ISO 8601)

**Response 201 Created**
```json
{
  "id": "tracking-uuid-3",
  "cargo_id": 1,
  "location": "Port of New York",
  "status": "delivered",
  "timestamp": "2025-11-06T15:30:00Z"
}
```

**Response 400 Bad Request**
```json
{
  "error": "cargo id is required"
}
```

### Get Tracking Entry by ID

```http
GET /tracking/{id}
```

**Path Parameters**
- `id` (string, required) - Tracking entry ID

**Response 200 OK**
```json
{
  "id": "tracking-uuid-1",
  "cargo_id": 1,
  "location": "Port of Rotterdam",
  "status": "pending",
  "timestamp": "2025-11-04T10:00:00Z"
}
```

**Response 404 Not Found**
```json
{
  "error": "tracking entry not found"
}
```

### Get Tracking Entries by Cargo ID

```http
GET /tracking/cargo/{cargoID}
GET /tracking/cargo/{cargoID}?limit=20&offset=0
```

**Path Parameters**
- `cargoID` (integer, required) - Cargo ID

**Query Parameters** (optional)
- `limit` (integer) - Number of results per page (default: 20, max: 100)
- `offset` (integer) - Number of results to skip (default: 0)

**Response 200 OK** (without pagination)
```json
[
  {
    "id": "tracking-uuid-1",
    "cargo_id": 1,
    "location": "Port of Rotterdam",
    "status": "pending",
    "timestamp": "2025-11-04T10:00:00Z"
  },
  {
    "id": "tracking-uuid-2",
    "cargo_id": 1,
    "location": "Atlantic Ocean",
    "status": "in_transit",
    "timestamp": "2025-11-05T10:00:00Z"
  }
]
```

**Response 200 OK** (with pagination)
```json
{
  "data": [
    {
      "id": "tracking-uuid-1",
      "cargo_id": 1,
      "location": "Port of Rotterdam",
      "status": "pending",
      "timestamp": "2025-11-04T10:00:00Z"
    }
  ],
  "pagination": {
    "limit": 20,
    "offset": 0,
    "has_next": true
  }
}
```

## Error Responses

All error responses follow a consistent format:

```json
{
  "error": "error message"
}
```

**HTTP Status Codes**
- `200 OK` - Request succeeded
- `201 Created` - Resource created
- `400 Bad Request` - Invalid input or validation error
- `404 Not Found` - Resource not found
- `500 Internal Server Error` - Server error

## Examples

### Create and track a cargo

```bash
# 1. List available vessels
curl http://localhost:8080/vessels

# 2. Create a new cargo
curl -X POST http://localhost:8080/cargos \
  -H "Content-Type: application/json" \
  -d '{
    "description": "Machinery parts",
    "origin": "Hamburg",
    "destination": "New York",
    "vessel_id": "vessel-1"
  }'

# 3. Get cargo details
curl http://localhost:8080/cargos/1

# 4. Add tracking entry
curl -X POST http://localhost:8080/tracking \
  -H "Content-Type: application/json" \
  -d '{
    "cargo_id": 1,
    "location": "Port of Hamburg",
    "status": "pending",
    "timestamp": "2025-11-06T10:00:00Z"
  }'

# 5. Update cargo status
curl -X PUT http://localhost:8080/cargos/1/status \
  -H "Content-Type: application/json" \
  -d '{"status": "In Transit"}'

# 6. View tracking history for cargo
curl http://localhost:8080/tracking/cargo/1

# 7. Check updated status
curl http://localhost:8080/cargos/1
```

## Rate Limiting

Not currently implemented. May be added in future iterations.

## Authentication

Not currently implemented. May be added in future iterations.
