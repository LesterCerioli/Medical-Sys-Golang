-- Enable UUID extension if using PostgreSQL
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Main logs table
CREATE TABLE service_logs (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    service_name VARCHAR(100) NOT NULL,
    start_date TIMESTAMPTZ NOT NULL,
    start_times_running INTEGER NOT NULL DEFAULT 1,
    duration_ms BIGINT NOT NULL,
    status VARCHAR(20) NOT NULL CHECK (status IN ('success', 'failure')),
    log_description TEXT,
    error_details TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    
    -- Indexes for common query patterns
    INDEX idx_service_logs_service_name (service_name),
    INDEX idx_service_logs_start_date (start_date),
    INDEX idx_service_logs_status (status)
);

-- Partitioning example for high-volume systems (PostgreSQL 10+)
-- CREATE TABLE service_logs_partitioned (LIKE service_logs INCLUDING DEFAULTS INCLUDING CONSTRAINTS) 
-- PARTITION BY RANGE (start_date);
-- 
-- CREATE TABLE service_logs_y2023 PARTITION OF service_logs_partitioned
--   FOR VALUES FROM ('2023-01-01') TO ('2024-01-01');
-- 
-- CREATE TABLE service_logs_y2024 PARTITION OF service_logs_partitioned
--   FOR VALUES FROM ('2024-01-01') TO ('2025-01-01');

-- Function to automatically set created_at
CREATE OR REPLACE FUNCTION set_log_timestamp()
RETURNS TRIGGER AS $$
BEGIN
    NEW.created_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Trigger to set timestamp before insert
CREATE TRIGGER set_service_log_timestamp
BEFORE INSERT ON service_logs
FOR EACH ROW EXECUTE FUNCTION set_log_timestamp();