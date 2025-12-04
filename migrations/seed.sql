-- Seed data for cargo-tracker development

-- Insert vessels
INSERT INTO vessels (id, name, capacity, current_location, created_at, updated_at) VALUES
    ('550e8400-e29b-41d4-a716-446655440001', 'Pacific Voyager', 5000, 'Los Angeles', NOW(), NOW()),
    ('550e8400-e29b-41d4-a716-446655440002', 'Atlantic Explorer', 7500, 'New York', NOW(), NOW()),
    ('550e8400-e29b-41d4-a716-446655440003', 'Mediterranean Star', 4000, 'Barcelona', NOW(), NOW()),
    ('550e8400-e29b-41d4-a716-446655440004', 'Asia Gateway', 10000, 'Singapore', NOW(), NOW()),
    ('550e8400-e29b-41d4-a716-446655440005', 'Nordic Wind', 3000, 'Hamburg', NOW(), NOW())
ON CONFLICT (id) DO NOTHING;

-- Insert cargos
INSERT INTO cargos (vessel_id, description, origin, destination, status, created_at, updated_at) VALUES
    ('550e8400-e29b-41d4-a716-446655440001', 'Electronics - 50 pallets of smartphones and laptops', 'Shanghai', 'Los Angeles', 'In Transit', NOW() - INTERVAL '5 days', NOW() - INTERVAL '1 day'),
    ('550e8400-e29b-41d4-a716-446655440001', 'Automotive Parts - Engine components', 'Tokyo', 'Los Angeles', 'In Transit', NOW() - INTERVAL '3 days', NOW() - INTERVAL '1 day'),
    ('550e8400-e29b-41d4-a716-446655440002', 'Textiles - 100 containers of fabric', 'Mumbai', 'New York', 'Pending', NOW() - INTERVAL '2 days', NOW() - INTERVAL '2 days'),
    ('550e8400-e29b-41d4-a716-446655440002', 'Pharmaceuticals - Medical supplies', 'Rotterdam', 'New York', 'Delivered', NOW() - INTERVAL '30 days', NOW() - INTERVAL '5 days'),
    ('550e8400-e29b-41d4-a716-446655440003', 'Wine - 500 cases of Spanish wine', 'Barcelona', 'Miami', 'In Transit', NOW() - INTERVAL '7 days', NOW() - INTERVAL '2 days'),
    ('550e8400-e29b-41d4-a716-446655440004', 'Industrial Machinery - Manufacturing equipment', 'Seoul', 'Singapore', 'Delivered', NOW() - INTERVAL '15 days', NOW() - INTERVAL '1 day'),
    ('550e8400-e29b-41d4-a716-446655440004', 'Consumer Goods - Household appliances', 'Singapore', 'Sydney', 'Pending', NOW() - INTERVAL '1 day', NOW() - INTERVAL '1 day'),
    ('550e8400-e29b-41d4-a716-446655440005', 'Furniture - Oak and pine furniture sets', 'Hamburg', 'London', 'In Transit', NOW() - INTERVAL '4 days', NOW()),
    ('550e8400-e29b-41d4-a716-446655440005', 'Chemicals - Industrial cleaning supplies', 'Hamburg', 'Oslo', 'Delivered', NOW() - INTERVAL '20 days', NOW() - INTERVAL '3 days'),
    ('550e8400-e29b-41d4-a716-446655440001', 'Food Products - Frozen seafood', 'Busan', 'Los Angeles', 'Pending', NOW(), NOW());

-- Insert tracking events for cargos
-- Cargo 1: In Transit from Shanghai to Los Angeles
INSERT INTO trackings (cargo_id, location, status, timestamp, created_at) VALUES
    (1, 'Shanghai', 'Pending', NOW() - INTERVAL '5 days', NOW() - INTERVAL '5 days'),
    (1, 'Shanghai Port', 'In Transit', NOW() - INTERVAL '4 days 18 hours', NOW() - INTERVAL '4 days 18 hours'),
    (1, 'Pacific Ocean - En Route', 'In Transit', NOW() - INTERVAL '3 days', NOW() - INTERVAL '3 days'),
    (1, 'Pacific Ocean - Midway', 'In Transit', NOW() - INTERVAL '1 day', NOW() - INTERVAL '1 day');

-- Cargo 2: In Transit from Tokyo to Los Angeles
INSERT INTO trackings (cargo_id, location, status, timestamp, created_at) VALUES
    (2, 'Tokyo', 'Pending', NOW() - INTERVAL '3 days', NOW() - INTERVAL '3 days'),
    (2, 'Tokyo Port', 'In Transit', NOW() - INTERVAL '2 days 12 hours', NOW() - INTERVAL '2 days 12 hours'),
    (2, 'Pacific Ocean - En Route', 'In Transit', NOW() - INTERVAL '1 day', NOW() - INTERVAL '1 day');

-- Cargo 3: Pending in Mumbai
INSERT INTO trackings (cargo_id, location, status, timestamp, created_at) VALUES
    (3, 'Mumbai', 'Pending', NOW() - INTERVAL '2 days', NOW() - INTERVAL '2 days');

-- Cargo 4: Delivered to New York
INSERT INTO trackings (cargo_id, location, status, timestamp, created_at) VALUES
    (4, 'Rotterdam', 'Pending', NOW() - INTERVAL '30 days', NOW() - INTERVAL '30 days'),
    (4, 'Rotterdam Port', 'In Transit', NOW() - INTERVAL '28 days', NOW() - INTERVAL '28 days'),
    (4, 'Atlantic Ocean', 'In Transit', NOW() - INTERVAL '20 days', NOW() - INTERVAL '20 days'),
    (4, 'New York Port', 'In Transit', NOW() - INTERVAL '6 days', NOW() - INTERVAL '6 days'),
    (4, 'New York', 'Delivered', NOW() - INTERVAL '5 days', NOW() - INTERVAL '5 days');

-- Cargo 5: In Transit from Barcelona to Miami
INSERT INTO trackings (cargo_id, location, status, timestamp, created_at) VALUES
    (5, 'Barcelona', 'Pending', NOW() - INTERVAL '7 days', NOW() - INTERVAL '7 days'),
    (5, 'Barcelona Port', 'In Transit', NOW() - INTERVAL '6 days', NOW() - INTERVAL '6 days'),
    (5, 'Atlantic Ocean', 'In Transit', NOW() - INTERVAL '2 days', NOW() - INTERVAL '2 days');

-- Cargo 6: Delivered to Singapore
INSERT INTO trackings (cargo_id, location, status, timestamp, created_at) VALUES
    (6, 'Seoul', 'Pending', NOW() - INTERVAL '15 days', NOW() - INTERVAL '15 days'),
    (6, 'Seoul Port', 'In Transit', NOW() - INTERVAL '14 days', NOW() - INTERVAL '14 days'),
    (6, 'South China Sea', 'In Transit', NOW() - INTERVAL '10 days', NOW() - INTERVAL '10 days'),
    (6, 'Singapore Port', 'In Transit', NOW() - INTERVAL '2 days', NOW() - INTERVAL '2 days'),
    (6, 'Singapore', 'Delivered', NOW() - INTERVAL '1 day', NOW() - INTERVAL '1 day');

-- Cargo 7: Pending in Singapore
INSERT INTO trackings (cargo_id, location, status, timestamp, created_at) VALUES
    (7, 'Singapore', 'Pending', NOW() - INTERVAL '1 day', NOW() - INTERVAL '1 day');

-- Cargo 8: In Transit from Hamburg to London
INSERT INTO trackings (cargo_id, location, status, timestamp, created_at) VALUES
    (8, 'Hamburg', 'Pending', NOW() - INTERVAL '4 days', NOW() - INTERVAL '4 days'),
    (8, 'Hamburg Port', 'In Transit', NOW() - INTERVAL '3 days 12 hours', NOW() - INTERVAL '3 days 12 hours'),
    (8, 'North Sea', 'In Transit', NOW() - INTERVAL '1 day', NOW());

-- Cargo 9: Delivered to Oslo
INSERT INTO trackings (cargo_id, location, status, timestamp, created_at) VALUES
    (9, 'Hamburg', 'Pending', NOW() - INTERVAL '20 days', NOW() - INTERVAL '20 days'),
    (9, 'Hamburg Port', 'In Transit', NOW() - INTERVAL '19 days', NOW() - INTERVAL '19 days'),
    (9, 'North Sea', 'In Transit', NOW() - INTERVAL '15 days', NOW() - INTERVAL '15 days'),
    (9, 'Oslo Port', 'In Transit', NOW() - INTERVAL '4 days', NOW() - INTERVAL '4 days'),
    (9, 'Oslo', 'Delivered', NOW() - INTERVAL '3 days', NOW() - INTERVAL '3 days');

-- Cargo 10: Just pending
INSERT INTO trackings (cargo_id, location, status, timestamp, created_at) VALUES
    (10, 'Busan', 'Pending', NOW(), NOW());

-- Insert cargo events for status changes
INSERT INTO cargo_events (id, cargo_id, old_status, new_status, timestamp, created_at) VALUES
    ('650e8400-e29b-41d4-a716-446655440001', 1, 'Pending', 'In Transit', NOW() - INTERVAL '4 days 18 hours', NOW() - INTERVAL '4 days 18 hours'),
    ('650e8400-e29b-41d4-a716-446655440002', 2, 'Pending', 'In Transit', NOW() - INTERVAL '2 days 12 hours', NOW() - INTERVAL '2 days 12 hours'),
    ('650e8400-e29b-41d4-a716-446655440003', 4, 'Pending', 'In Transit', NOW() - INTERVAL '28 days', NOW() - INTERVAL '28 days'),
    ('650e8400-e29b-41d4-a716-446655440004', 4, 'In Transit', 'Delivered', NOW() - INTERVAL '5 days', NOW() - INTERVAL '5 days'),
    ('650e8400-e29b-41d4-a716-446655440005', 5, 'Pending', 'In Transit', NOW() - INTERVAL '6 days', NOW() - INTERVAL '6 days'),
    ('650e8400-e29b-41d4-a716-446655440006', 6, 'Pending', 'In Transit', NOW() - INTERVAL '14 days', NOW() - INTERVAL '14 days'),
    ('650e8400-e29b-41d4-a716-446655440007', 6, 'In Transit', 'Delivered', NOW() - INTERVAL '1 day', NOW() - INTERVAL '1 day'),
    ('650e8400-e29b-41d4-a716-446655440008', 8, 'Pending', 'In Transit', NOW() - INTERVAL '3 days 12 hours', NOW() - INTERVAL '3 days 12 hours'),
    ('650e8400-e29b-41d4-a716-446655440009', 9, 'Pending', 'In Transit', NOW() - INTERVAL '19 days', NOW() - INTERVAL '19 days'),
    ('650e8400-e29b-41d4-a716-446655440010', 9, 'In Transit', 'Delivered', NOW() - INTERVAL '3 days', NOW() - INTERVAL '3 days')
ON CONFLICT (id) DO NOTHING;
