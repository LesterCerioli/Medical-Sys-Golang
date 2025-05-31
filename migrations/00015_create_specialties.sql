CREATE TABLE specialties (
  id SERIAL PRIMARY KEY,
  name_en VARCHAR(100) NOT NULL,
  name_pt VARCHAR(100) NOT NULL,
  -- outros campos se necessário
  created_at TIMESTAMP DEFAULT NOW(),
  updated_at TIMESTAMP DEFAULT NOW()
);

-- Inserir as especialidades existentes