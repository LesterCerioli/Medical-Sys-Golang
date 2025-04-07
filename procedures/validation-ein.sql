CREATE OR REPLACE FUNCTION validate_ein(ein text) 
RETURNS boolean AS $$
DECLARE
    digits text;
    prefix text;
    weights integer[] := ARRAY[2, 1, 2, 1, 2, 1, 2];
    sum integer := 0;
    weighted integer;
    check_digit integer;
    calculated_check integer;
BEGIN
    -- Verificar formato básico
    IF ein !~ '^\d{2}-\d{7}$' THEN
        RETURN false;
    END IF;

    -- Remover o traço
    digits := replace(ein, '-', '');

    -- Verificar prefixos válidos
    prefix := substring(ein from 1 for 2);
    IF prefix NOT IN (
        '01','02','03','04','05','06','10','11','12','13','14','15',
        '16','20','21','22','23','24','25','26','27','30','31','32',
        '33','34','35','36','37','38','39','40','41','42','43','44',
        '45','46','47','48','50','51','52','53','54','55','56','57',
        '58','59','60','61','62','63','64','65','66','67','68','71',
        '72','73','74','75','76','77','80','81','82','83','84','85',
        '86','87','88','90','91','92','93','94','95','98','99'
    ) THEN
        RETURN false;
    END IF;

    -- Calcular dígito verificador
    FOR i IN 1..7 LOOP
        weighted := substring(digits, i, 1)::integer * weights[i];
        IF weighted >= 10 THEN
            weighted := (weighted / 10) + (weighted % 10);
        END IF;
        sum := sum + weighted;
    END LOOP;

    check_digit := substring(digits, 8, 1)::integer;
    calculated_check := (10 - (sum % 10)) % 10;

    RETURN check_digit = calculated_check;
END;
$$ LANGUAGE plpgsql IMMUTABLE STRICT;