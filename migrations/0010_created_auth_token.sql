
CREATE TABLE IF NOT EXISTS auth_tokens (
    client_id VARCHAR(255) PRIMARY KEY,
    jwt_token TEXT NOT NULL,
    expires_at TIMESTAMP NOT NULL
);


CREATE INDEX IF NOT EXISTS idx_auth_tokens_jwt_token ON auth_tokens(jwt_token);


CREATE INDEX IF NOT EXISTS idx_auth_tokens_expires_at ON auth_tokens(expires_at);


CREATE OR REPLACE FUNCTION update_timestamp()
RETURNS TRIGGER AS $$
BEGIN
    NEW.expires_at = NOW() + INTERVAL '10 minutes'; -- Ou ajuste conforme sua lógica
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_update_timestamp
BEFORE UPDATE ON auth_tokens
FOR EACH ROW
EXECUTE FUNCTION update_timestamp();