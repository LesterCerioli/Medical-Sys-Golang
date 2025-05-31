-- 1. Create the table if it doesn't exist
CREATE TABLE IF NOT EXISTS service_logs (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    service_name VARCHAR(100) NOT NULL,
    start_date TIMESTAMPTZ NOT NULL,
    start_times_running INTEGER NOT NULL DEFAULT 1,
    duration_ms BIGINT NOT NULL,
    status VARCHAR(20) NOT NULL CHECK (status IN ('success', 'failure')),
    log_description TEXT,
    error_details TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- 2. Create or replace the function explicitly
CREATE OR REPLACE FUNCTION public.set_log_timestamp()
RETURNS TRIGGER AS $function$
BEGIN
    NEW.created_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$function$ LANGUAGE plpgsql;

-- 3. Verify the function creation
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_proc WHERE proname = 'set_log_timestamp') THEN
        RAISE NOTICE 'Função set_log_timestamp() criada com sucesso';
    ELSE
        RAISE EXCEPTION 'Falha crítica: função não foi criada';
    END IF;
END $$;

CREATE OR REPLACE FUNCTION public.set_log_timestamp()
RETURNS TRIGGER AS $function$
BEGIN
    NEW.created_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$function$ LANGUAGE plpgsql;