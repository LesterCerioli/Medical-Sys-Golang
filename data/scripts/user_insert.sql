CREATE EXTENSION IF NOT EXISTS "pgcrypto";


-- Ensure the UUID extension is enabled
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Insert 3000 records into the users table
INSERT INTO users (
    id,
    organization_id,
    name,
    email,
    password,
    role,
    created_at,
    updated_at
)
SELECT
    gen_random_uuid(), -- Generate a unique UUID
    (SELECT id FROM organizations ORDER BY RANDOM() LIMIT 1), -- Randomly select an organization ID
    'User ' || i, -- Generate user name
    'user' || i || '@example.com', -- Generate user email
    crypt('password' || i, gen_salt('bf')), -- Generate hashed password (requires the "pgcrypto" extension)
    CASE WHEN i % 5 = 0 THEN 'admin' ELSE 'user' END, -- Assign "admin" role for every fifth user, "user" for others
    NOW(), -- Set the current timestamp as created_at
    NOW() -- Set the current timestamp as updated_at
FROM generate_series(1, 3000) AS s(i);
SELECT * FROM USERS ORDER BY name;
