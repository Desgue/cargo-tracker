-- Vessels table (for FK chain)
CREATE TABLE IF NOT EXISTS vessels (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT NOT NULL,
    capacity INTEGER NOT NULL,
    current_location TEXT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

-- Cargos table (for FK)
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

-- Trackings table
CREATE TABLE IF NOT EXISTS trackings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    cargo_id INTEGER NOT NULL REFERENCES cargos(id),
    location TEXT NOT NULL,
    status TEXT NOT NULL,
    timestamp TIMESTAMP NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_trackings_cargo_id ON trackings(cargo_id);
CREATE INDEX idx_trackings_timestamp ON trackings(timestamp);
