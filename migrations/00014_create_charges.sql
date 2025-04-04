-- migrations/0001_create_charges_table.up.sql

CREATE TABLE charges (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    amount DECIMAL(12, 2) NOT NULL,
    currency VARCHAR(3) NOT NULL,
    status VARCHAR(20) NOT NULL CHECK (status IN ('pending', 'paid', 'failed', 'refunded', 'canceled')),
    payment_method VARCHAR(50) NOT NULL,
    description TEXT,
    stripe_id VARCHAR(100) UNIQUE,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    
    -- Índices para melhor performance
    INDEX idx_charges_status (status),
    INDEX idx_charges_created_at (created_at),
    INDEX idx_charges_stripe_id (stripe_id)
);

-- Adiciona trigger para atualizar automaticamente o updated_at
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER update_charges_updated_at
BEFORE UPDATE ON charges
FOR EACH ROW
EXECUTE FUNCTION update_updated_at_column();