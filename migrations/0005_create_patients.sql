-- Ensure the uuid-ossp extension is available
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TABLE patients (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID NOT NULL,
    name VARCHAR(255) NOT NULL,
    cpf VARCHAR(11) UNIQUE NOT NULL, -- Cadastro de Pessoa Física (CPF) do Brasil
    dob DATE NOT NULL, -- Data de nascimento
    gender VARCHAR(50),
    address TEXT,
    contact VARCHAR(50),
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_patients_organization FOREIGN KEY (organization_id) REFERENCES organizations(id) ON DELETE CASCADE
);
