-- Test vessels
INSERT INTO vessels (id, name, capacity, current_location, created_at, updated_at) VALUES
    ('11111111-1111-1111-1111-111111111111', 'Test Vessel 1', 1000, 'Port A', NOW(), NOW()),
    ('22222222-2222-2222-2222-222222222222', 'Test Vessel 2', 2000, 'Port B', NOW(), NOW());

-- Test cargos
INSERT INTO cargos (id, vessel_id, description, origin, destination, status, created_at, updated_at) VALUES
    (1, '11111111-1111-1111-1111-111111111111', 'Electronics', 'Shanghai', 'Rotterdam', 'Pending', NOW(), NOW()),
    (2, '11111111-1111-1111-1111-111111111111', 'Furniture', 'Singapore', 'Los Angeles', 'In Transit', NOW(), NOW()),
    (3, '22222222-2222-2222-2222-222222222222', 'Machinery', 'Hamburg', 'New York', 'Delivered', NOW(), NOW());

-- Reset sequence to avoid conflicts
SELECT setval('cargos_id_seq', 3, true);
