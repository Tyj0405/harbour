-- Dummy reference data for the Create shipping label form.
-- Run in your Harbour PostgreSQL database.
-- Replace t1 below if your tenant uses a different schema.
-- Both company fields reference companies; there is no separate shipping-company table.
-- This script lets PostgreSQL generate IDs and skips matching dummy rows on reruns.

BEGIN;

-- 5 cargo companies and 5 shipping companies.
INSERT INTO t1.companies (name, registration_code, email, phone_number)
SELECT seed.name, seed.registration_code, seed.email, seed.phone_number
FROM (VALUES
    ('Demo Kencana Manufacturing', 'DUMMY-C001', 'kencana@example.com', '+60300001001'),
    ('Demo Selangor Agro Exports', 'DUMMY-C002', 'agro@example.com', '+60300001002'),
    ('Demo Metro Cold Chain', 'DUMMY-C003', 'metro@example.com', '+60300001003'),
    ('Demo Klang Steel Supply', 'DUMMY-C004', 'steel@example.com', '+60300001004'),
    ('Demo Pacific Electronics', 'DUMMY-C005', 'electronics@example.com', '+60300001005'),
    ('Demo Straits Blue Logistics', 'DUMMY-S001', 'straits@example.com', '+60300002001'),
    ('Demo Ocean Meridian Lines', 'DUMMY-S002', 'meridian@example.com', '+60300002002'),
    ('Demo Northstar Maritime', 'DUMMY-S003', 'northstar@example.com', '+60300002003'),
    ('Demo Borneo Coastal Shipping', 'DUMMY-S004', 'borneo@example.com', '+60300002004'),
    ('Demo Harbour Express Shipping', 'DUMMY-S005', 'harbour@example.com', '+60300002005')
) AS seed(name, registration_code, email, phone_number)
WHERE NOT EXISTS (
    SELECT 1 FROM t1.companies existing
    WHERE existing.registration_code = seed.registration_code
);

-- 5 addresses, usable as either origin or destination.
INSERT INTO t1.addresses (unit_no, address1, city, state, postcode, country_code)
SELECT seed.unit_no, seed.address1, seed.city, seed.state, seed.postcode, seed.country_code
FROM (VALUES
    ('Lot 1', '10 Demo Harbour Road', 'Port Klang', 'Selangor', '42000', 'MY'),
    ('Lot 2', '20 Demo Warehouse Road', 'Shah Alam', 'Selangor', '40000', 'MY'),
    ('Lot 3', '30 Demo Logistics Road', 'Johor Bahru', 'Johor', '80000', 'MY'),
    ('Unit 4', '40 Demo Terminal Road', 'George Town', 'Penang', '10300', 'MY'),
    ('Unit 5', '50 Demo Shipping Road', 'Singapore', 'Singapore', '018956', 'SG')
) AS seed(unit_no, address1, city, state, postcode, country_code)
WHERE NOT EXISTS (
    SELECT 1 FROM t1.addresses existing
    WHERE existing.unit_no = seed.unit_no
      AND existing.address1 = seed.address1
      AND existing.postcode = seed.postcode
      AND existing.country_code = seed.country_code
);

COMMIT;

-- Show generated IDs for the dummy data.
SELECT id, name, registration_code
FROM t1.companies
WHERE registration_code LIKE 'DUMMY-C%' OR registration_code LIKE 'DUMMY-S%'
ORDER BY registration_code;

SELECT id, unit_no, address1, city, state, postcode, country_code
FROM t1.addresses
WHERE address1 IN (
    '10 Demo Harbour Road', '20 Demo Warehouse Road', '30 Demo Logistics Road',
    '40 Demo Terminal Road', '50 Demo Shipping Road'
)
ORDER BY id;
