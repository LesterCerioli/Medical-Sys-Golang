-- Enable UUID extension (if not already enabled)
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Table to store authentication tokens with UUID
CREATE TABLE auth_tokens (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    client_id VARCHAR(255) NOT NULL UNIQUE,
    jwt_token TEXT NOT NULL,
    expires_at TIMESTAMP WITH TIME ZONE NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Optimization indexes
CREATE INDEX idx_auth_tokens_client_id ON auth_tokens(client_id);
CREATE INDEX idx_auth_tokens_jwt_token ON auth_tokens(jwt_token);
CREATE INDEX idx_auth_tokens_expires_at ON auth_tokens(expires_at);

-- Trigger function to automatically update updated_at
CREATE OR REPLACE FUNCTION update_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Create the trigger
CREATE TRIGGER trigger_update_auth_tokens_updated_at
BEFORE UPDATE ON auth_tokens
FOR EACH ROW
EXECUTE FUNCTION update_updated_at();