-- Test vessels
INSERT INTO vessels (id, name, capacity, current_location, created_at, updated_at) VALUES
    ('11111111-1111-1111-1111-111111111111', 'Test Vessel 1', 1000, 'Port A', NOW(), NOW()),
    ('22222222-2222-2222-2222-222222222222', 'Test Vessel 2', 2000, 'Port B', NOW(), NOW());

-- Test cargos
INSERT INTO cargos (id, vessel_id, description, origin, destination, status, created_at, updated_at) VALUES
    (1, '11111111-1111-1111-1111-111111111111', 'Electronics', 'Shanghai', 'Rotterdam', 'In Transit', NOW(), NOW()),
    (2, '11111111-1111-1111-1111-111111111111', 'Furniture', 'Singapore', 'Los Angeles', 'Delivered', NOW(), NOW()),
    (3, '22222222-2222-2222-2222-222222222222', 'Machinery', 'Hamburg', 'New York', 'Pending', NOW(), NOW());

-- Reset sequence to avoid conflicts
SELECT setval('cargos_id_seq', 3, true);

-- Test cargo events
INSERT INTO cargo_events (id, cargo_id, old_status, new_status, timestamp, created_at) VALUES
    ('aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa', 1, 'Pending', 'In Transit', NOW() - INTERVAL '2 days', NOW() - INTERVAL '2 days'),
    ('bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb', 2, 'Pending', 'In Transit', NOW() - INTERVAL '5 days', NOW() - INTERVAL '5 days'),
    ('cccccccc-cccc-cccc-cccc-cccccccccccc', 2, 'In Transit', 'Delivered', NOW() - INTERVAL '1 day', NOW() - INTERVAL '1 day');
