-- Ensure the uuid-ossp extension is available for generating UUIDs
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Create the geo_loc table
CREATE TABLE geo_loc (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(), -- Unique identifier
    country VARCHAR(255) NOT NULL,                 -- Country name
    language VARCHAR(100) NOT NULL,                -- Language spoken in the country
    ip INET NOT NULL                               -- IP address
);
