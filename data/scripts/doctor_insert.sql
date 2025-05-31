-- Garante que a extensão uuid-ossp esteja disponível
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Script para inserir 3000 registros na tabela doctors
DO $$
DECLARE
    i INT;
    organization_id UUID;
BEGIN
    -- Pegue um ID válido de organização (substitua pela lógica apropriada para selecionar IDs válidos)
    FOR i IN 1..3000 LOOP
        SELECT id INTO organization_id
        FROM organizations
        OFFSET FLOOR(RANDOM() * (SELECT COUNT(*) FROM organizations)) LIMIT 1;

        INSERT INTO doctors (
            id,
            organization_id,
            name,
            specialization,
            crm_registry,
            contact,
            created_at,
            updated_at
        )
        VALUES (
            gen_random_uuid(), -- ID do médico
            organization_id, -- ID válido de organização
            'Doctor ' || i, -- Nome fictício do médico
            CASE 
                WHEN i % 3 = 0 THEN 'Cardiology'
                WHEN i % 3 = 1 THEN 'Dermatology'
                ELSE 'Pediatrics'
            END, -- Especialização fictícia
            'CRM-' || i, -- Registro CRM fictício
            'contact' || i || '@example.com', -- Contato fictício
            NOW(), -- Data de criação
            NOW()  -- Data de atualização
        );
    END LOOP;
END $$;
