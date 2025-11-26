-- Test vessel
INSERT INTO vessels (id, name, capacity, current_location, created_at, updated_at) VALUES
    ('11111111-1111-1111-1111-111111111111', 'Test Vessel 1', 1000, 'Port A', NOW(), NOW());

-- Test cargos
INSERT INTO cargos (id, vessel_id, description, origin, destination, status, created_at, updated_at) VALUES
    (1, '11111111-1111-1111-1111-111111111111', 'Electronics', 'Shanghai', 'Rotterdam', 'Pending', NOW(), NOW()),
    (2, '11111111-1111-1111-1111-111111111111', 'Furniture', 'Singapore', 'Los Angeles', 'In Transit', NOW(), NOW());

-- Test tracking entries
INSERT INTO trackings (id, cargo_id, location, status, timestamp, created_at) VALUES
    ('aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa', 1, 'Port A', 'pending', '2025-11-01 10:00:00', NOW()),
    ('bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb', 1, 'Atlantic Ocean', 'in_transit', '2025-11-02 10:00:00', NOW()),
    ('cccccccc-cccc-cccc-cccc-cccccccccccc', 2, 'Port B', 'delivered', '2025-11-03 10:00:00', NOW());

-- Reset sequence to avoid conflicts
SELECT setval('cargos_id_seq', 2, true);
