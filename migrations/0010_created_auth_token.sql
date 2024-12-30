-- Step 1: Enable pgcrypto extension for encryption
CREATE EXTENSION IF NOT EXISTS pgcrypto;

-- Step 2: Create the table to store authentication data
CREATE TABLE auth_tokens (
    id SERIAL PRIMARY KEY,
    client_id BYTEA NOT NULL, -- Encrypted client_id
    secret BYTEA NOT NULL,    -- Encrypted secret (or token)
    expired BOOLEAN NOT NULL DEFAULT FALSE, -- Expiration flag
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP, -- Record creation timestamp
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP -- Record update timestamp
);

-- Step 3: Insert a sample record (with encryption)
DO $$
DECLARE
    encryption_key TEXT := 'your-32-byte-encryption-key'; -- Replace with a secure key
BEGIN
    INSERT INTO auth_tokens (client_id, secret, expired)
    VALUES (
        pgp_sym_encrypt('sample-client-id', encryption_key, 'cipher-algo=aes256'),
        pgp_sym_encrypt('sample-secret-token', encryption_key, 'cipher-algo=aes256'),
        FALSE
    );
END $$;

-- Step 4: Function to retrieve and decrypt data
CREATE OR REPLACE FUNCTION decrypt_auth_data(enc_client_id BYTEA, enc_secret BYTEA)
RETURNS TABLE(client_id TEXT, secret TEXT) AS $$
DECLARE
    encryption_key TEXT := 'your-32-byte-encryption-key'; -- Replace with a secure key
BEGIN
    RETURN QUERY SELECT
        pgp_sym_decrypt(enc_client_id, encryption_key, 'cipher-algo=aes256') AS client_id,
        pgp_sym_decrypt(enc_secret, encryption_key, 'cipher-algo=aes256') AS secret;
END $$ LANGUAGE plpgsql;

-- Example: Use the decryption function to retrieve stored records
-- SELECT * FROM decrypt_auth_data(client_id, secret) FROM auth_tokens;

-- Step 5: Create trigger to update timestamp on modification
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER set_updated_at
BEFORE UPDATE ON auth_tokens
FOR EACH ROW
EXECUTE FUNCTION update_updated_at_column();
