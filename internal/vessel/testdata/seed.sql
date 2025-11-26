-- Test vessel data
INSERT INTO vessels (id, name, capacity, current_location, created_at, updated_at) VALUES
    ('11111111-1111-1111-1111-111111111111', 'Test Vessel 1', 1000, 'Port A', NOW(), NOW()),
    ('22222222-2222-2222-2222-222222222222', 'Test Vessel 2', 2000, 'Port B', NOW(), NOW()),
    ('33333333-3333-3333-3333-333333333333', 'Test Vessel 3', 1500, 'Harbor C', NOW(), NOW());
