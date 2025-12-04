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
