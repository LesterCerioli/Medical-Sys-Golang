-- Procedure creation to query tables
CREATE OR REPLACE PROCEDURE query_all_tables()
LANGUAGE plpgsql
AS $$
DECLARE
    table_name TEXT;
BEGIN
    -- Loop pelas tabelas do esquema 'public'
    FOR table_name IN
        SELECT tablename
        FROM pg_tables
        WHERE schemaname = 'public'
    LOOP
        -- Logar a tabela sendo consultada
        RAISE NOTICE 'Querying table: %', table_name;

        -- Executar a consulta para cada tabela
        EXECUTE FORMAT('SELECT * FROM %I LIMIT 10;', table_name);
    END LOOP;
END $$;
