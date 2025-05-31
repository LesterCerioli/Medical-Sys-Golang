CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TABLE public.doctors (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID NOT NULL,
    user_id UUID NOT NULL,
    name VARCHAR(255) NOT NULL,
    specialization VARCHAR(255),
    crm_registry VARCHAR(20) UNIQUE NOT NULL,
    contact VARCHAR(50),
    cpf VARCHAR(11) UNIQUE NOT NULL, -- Cadastro de Pessoa Física (CPF) do Brasil (obrigatório)
    cnpj VARCHAR(14) UNIQUE, -- Cadastro Nacional de Pessoa Jurídica (CNPJ) (opcional)
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_doctors_organization FOREIGN KEY (organization_id) REFERENCES public.organizations(id) ON DELETE CASCADE,
    CONSTRAINT fk_doctors_user FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE,
    CONSTRAINT cpf_format CHECK (cpf ~ '^[0-9]{11}$'), -- Validar que o CPF possui 11 dígitos numéricos
    CONSTRAINT cnpj_format CHECK (cnpj ~ '^[0-9]{14}$' OR cnpj IS NULL) -- Validar que o CNPJ possui 14 dígitos numéricos ou é nulo
);

-- Function to validate CPF
CREATE OR REPLACE FUNCTION public.validate_cpf(cpf_input CHAR(11)) RETURNS BOOLEAN AS $$
DECLARE
    digits CHAR[];
    sum1 INT := 0;
    sum2 INT := 0;
    digit1 INT;
    digit2 INT;
BEGIN
    -- Check if all digits are the same (invalid CPF)
    IF cpf_input ~ '^([0-9])\1{10}$' THEN
        RETURN FALSE;
    END IF;

    -- Calculate the first verification digit
    FOR i IN 1..9 LOOP
        sum1 := sum1 + (CAST(SUBSTRING(cpf_input FROM i FOR 1) AS INT) * (11 - i));
    END LOOP;
    digit1 := (sum1 * 10) % 11;
    IF digit1 = 10 THEN
        digit1 := 0;
    END IF;

    -- Calculate the second verification digit
    FOR i IN 1..10 LOOP
        sum2 := sum2 + (CAST(SUBSTRING(cpf_input FROM i FOR 1) AS INT) * (12 - i));
    END LOOP;
    digit2 := (sum2 * 10) % 11;
    IF digit2 = 10 THEN
        digit2 := 0;
    END IF;

    -- Check if the calculated digits match the input
    IF CAST(SUBSTRING(cpf_input FROM 10 FOR 1) AS INT) = digit1 AND
       CAST(SUBSTRING(cpf_input FROM 11 FOR 1) AS INT) = digit2 THEN
        RETURN TRUE;
    ELSE
        RETURN FALSE;
    END IF;
END;
$$ LANGUAGE plpgsql;

-- Function to validate CNPJ
CREATE OR REPLACE FUNCTION public.validate_cnpj(cnpj_input CHAR(14)) RETURNS BOOLEAN AS $$
DECLARE
    weights1 INT[] := '{5,4,3,2,9,8,7,6,5,4,3,2}';
    weights2 INT[] := '{6,5,4,3,2,9,8,7,6,5,4,3,2}';
    sum1 INT := 0;
    sum2 INT := 0;
    digit1 INT;
    digit2 INT;
BEGIN
    -- Check if all digits are the same (invalid CNPJ)
    IF cnpj_input ~ '^([0-9])\1{13}$' THEN
        RETURN FALSE;
    END IF;

    -- Calculate the first verification digit
    FOR i IN 1..12 LOOP
        sum1 := sum1 + (CAST(SUBSTRING(cnpj_input FROM i FOR 1) AS INT) * weights1[i]);
    END LOOP;
    digit1 := (sum1 * 10) % 11;
    IF digit1 = 10 THEN
        digit1 := 0;
    END IF;

    -- Calculate the second verification digit
    FOR i IN 1..13 LOOP
        sum2 := sum2 + (CAST(SUBSTRING(cnpj_input FROM i FOR 1) AS INT) * weights2[i]);
    END LOOP;
    digit2 := (sum2 * 10) % 11;
    IF digit2 = 10 THEN
        digit2 := 0;
    END IF;

    -- Check if the calculated digits match the input
    IF CAST(SUBSTRING(cnpj_input FROM 13 FOR 1) AS INT) = digit1 AND
       CAST(SUBSTRING(cnpj_input FROM 14 FOR 1) AS INT) = digit2 THEN
        RETURN TRUE;
    ELSE
        RETURN FALSE;
    END IF;
END;
$$ LANGUAGE plpgsql;

-- Add triggers to validate CPF and CNPJ before insert or update
CREATE OR REPLACE FUNCTION public.validate_cpf_trigger() RETURNS TRIGGER AS $$
BEGIN
    IF NOT public.validate_cpf(NEW.cpf) THEN
        RAISE EXCEPTION 'Invalid CPF: %', NEW.cpf;
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION public.validate_cnpj_trigger() RETURNS TRIGGER AS $$
BEGIN
    IF NEW.cnpj IS NOT NULL AND NOT public.validate_cnpj(NEW.cnpj) THEN
        RAISE EXCEPTION 'Invalid CNPJ: %', NEW.cnpj;
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER validate_cpf_before_insert_or_update
BEFORE INSERT OR UPDATE ON public.doctors
FOR EACH ROW
EXECUTE FUNCTION public.validate_cpf_trigger();

CREATE TRIGGER validate_cnpj_before_insert_or_update
BEFORE INSERT OR UPDATE ON public.doctors
FOR EACH ROW
EXECUTE FUNCTION public.validate_cnpj_trigger();

