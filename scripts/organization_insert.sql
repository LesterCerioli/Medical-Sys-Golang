DO $$
BEGIN
    FOR i IN 1..250 LOOP
        INSERT INTO organizations (id, name, address, created_at, updated_at)
        VALUES (
            gen_random_uuid(), -- Gera um UUID para o ID
            'Organization ' || i, -- Nome da organização
            'Address ' || i, -- Endereço fictício
            CURRENT_TIMESTAMP, -- Timestamp atual para `created_at`
            CURRENT_TIMESTAMP  -- Timestamp atual para `updated_at`
        );
    END LOOP;
END $$;
SELECT * FROM organizations ORDER BY name ASC;
