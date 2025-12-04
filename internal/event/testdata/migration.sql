-- Vessels table (for foreign key reference)
CREATE TABLE IF NOT EXISTS vessels (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT NOT NULL,
    capacity INTEGER NOT NULL,
    current_location TEXT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

-- Cargos table (for foreign key reference)
CREATE TABLE IF NOT EXISTS cargos (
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

-- Cargo events table
CREATE TABLE IF NOT EXISTS cargo_events (
    id UUID PRIMARY KEY,
    cargo_id INT NOT NULL REFERENCES cargos(id),
    old_status TEXT NOT NULL,
    new_status TEXT NOT NULL,
    timestamp TIMESTAMP NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_cargo_events_cargo_id ON cargo_events(cargo_id);
CREATE INDEX idx_cargo_events_timestamp ON cargo_events(timestamp);
