-- Ensure the uuid-ossp extension is available
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TABLE doctors (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID NOT NULL,
    name VARCHAR(255) NOT NULL,
    specialization VARCHAR(255),
    crm_registry VARCHAR(20) UNIQUE NOT NULL, -- Registro do Conselho Regional de Medicina (CRM)
    contact VARCHAR(50),
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_doctors_organization FOREIGN KEY (organization_id) REFERENCES organizations(id) ON DELETE CASCADE
);
