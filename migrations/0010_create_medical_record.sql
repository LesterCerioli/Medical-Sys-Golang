-- Ensure the uuid-ossp extension is available
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Create the medical_records table with additional constraints
CREATE TABLE medical_records (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(), -- Unique ID for the medical record
    patient_id UUID NOT NULL,                       -- Foreign key to patients table
    doctor_id UUID NOT NULL,                        -- Foreign key to doctors table
    diagnosis TEXT NOT NULL,                        -- Diagnosis details
    treatment TEXT,                                 -- Treatment details (optional)
    notes TEXT,                                     -- Additional notes (optional)
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP, -- Record creation timestamp
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP, -- Last update timestamp

    -- Foreign key constraints to ensure relational integrity
    CONSTRAINT fk_medical_records_patient FOREIGN KEY (patient_id) REFERENCES patients(id) ON DELETE CASCADE,
    CONSTRAINT fk_medical_records_doctor FOREIGN KEY (doctor_id) REFERENCES doctors(id) ON DELETE CASCADE
);

-- Indexes to improve query performance
CREATE INDEX idx_medical_records_patient_id ON medical_records(patient_id); -- Index for patient_id
CREATE INDEX idx_medical_records_doctor_id ON medical_records(doctor_id);   -- Index for doctor_id
