SELECT * FROM specialties;

SELECT id, name_en, name_pt 
FROM specialties 
ORDER BY id;

SELECT 
    id,
    name_en AS "Specialty (English)",
    name_pt AS "Especialidade (Português)"
FROM specialties
ORDER BY name_en;

SELECT id, name_en, name_pt
FROM specialties
ORDER BY id
LIMIT 10 OFFSET 0;  -- Mostra 10 registros a partir do primeiro

SELECT id, name_en AS specialty
FROM specialties
ORDER BY name_en;

SELECT 
    COUNT(*) AS total_specialties,
    (SELECT COUNT(*) FROM doctors WHERE specialty_id IS NOT NULL) AS assigned_specialties
FROM specialties;

SELECT *
FROM specialties
WHERE name_en IS NULL OR name_pt IS NULL;


SELECT 
    id,
    name_en || ' / ' || name_pt AS "Specialty (EN/PT)"
FROM specialties
ORDER BY id;