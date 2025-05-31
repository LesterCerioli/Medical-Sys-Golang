-- Ensure the uuid-ossp extension is available
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Insert 3000 records into the subscriptions table
DO $$
DECLARE
    i INT;
    organization_id UUID;
BEGIN
    FOR i IN 1..3000 LOOP
        -- Fetch a random valid organization_id
        SELECT id INTO organization_id
        FROM organizations
        OFFSET FLOOR(RANDOM() * (SELECT COUNT(*) FROM organizations)) LIMIT 1;

        -- Insert a new record into the subscriptions table
        INSERT INTO subscriptions (
            id,
            organization_id,
            plan,
            start_date,
            end_date,
            status,
            created_at,
            updated_at
        )
        VALUES (
            uuid_generate_v4(), -- Unique subscription ID
            organization_id, -- Valid organization ID
            CASE 
                WHEN i % 3 = 0 THEN 'Basic Plan'
                WHEN i % 3 = 1 THEN 'Standard Plan'
                ELSE 'Premium Plan'
            END, -- Randomized plan names
            NOW() - (i || ' days')::INTERVAL, -- Start date offset by i days
            NOW() + ((i + 30) || ' days')::INTERVAL, -- End date 30 days after start date
            CASE
                WHEN i % 2 = 0 THEN 'Active'
                ELSE 'Inactive'
            END, -- Randomized status
            NOW(), -- Created timestamp
            NOW() -- Updated timestamp
        );
    END LOOP;
END $$;
