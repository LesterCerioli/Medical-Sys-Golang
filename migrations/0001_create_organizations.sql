-- Create the organizations table
CREATE TABLE organizations (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(), -- Automatically generated unique UUID
    name VARCHAR(255) NOT NULL,                     -- Organization name (required)
    address VARCHAR(255),                           -- Organization address (optional)
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP, -- Creation timestamp with default value
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP  -- Update timestamp with default value
);

-- Ensure the uuid-ossp extension is installed for UUID generation
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_extension WHERE extname = 'uuid-ossp') THEN
        CREATE EXTENSION "uuid-ossp";
    END IF;
END$$;