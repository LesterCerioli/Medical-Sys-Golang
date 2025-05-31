-- Ensure the uuid-ossp extension is available
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Insert 3000 records into the appointments table
DO $$
DECLARE
    i INT;
    organization_id UUID;
    patient_id UUID;
    user_id UUID;
BEGIN
    FOR i IN 1..3000 LOOP
        -- Fetch a random valid organization_id
        SELECT id INTO organization_id
        FROM organizations
        OFFSET FLOOR(RANDOM() * (SELECT COUNT(*) FROM organizations)) LIMIT 1;

        -- Fetch a random valid patient_id
        SELECT id INTO patient_id
        FROM patients
        OFFSET FLOOR(RANDOM() * (SELECT COUNT(*) FROM patients)) LIMIT 1;

        -- Fetch a random valid user_id
        SELECT id INTO user_id
        FROM users
        OFFSET FLOOR(RANDOM() * (SELECT COUNT(*) FROM users)) LIMIT 1;

        -- Insert a new record into the appointments table
        INSERT INTO appointments (
            id,
            organization_id,
            patient_id,
            user_id,
            date_time,
            notes,
            created_at,
            updated_at
        )
        VALUES (
            gen_random_uuid(), -- Unique appointment ID
            organization_id,   -- Valid organization ID
            patient_id,        -- Valid patient ID
            user_id,           -- Valid user ID
            NOW() + ((i % 10) || ' hours')::INTERVAL, -- Appointment date and time
            CONCAT('Notes for appointment #', i),    -- Random notes
            NOW(), -- Created timestamp
            NOW() -- Updated timestamp
        );
    END LOOP;
END $$;
