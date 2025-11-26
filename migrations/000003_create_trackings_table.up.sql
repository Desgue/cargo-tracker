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
