-- Create Service Account
DO $$
BEGIN
    IF NOT EXISTS (SELECT FROM pg_catalog.pg_roles WHERE rolname = 'log_app_user') THEN
        CREATE ROLE log_app_user WITH LOGIN PASSWORD 'log_app_password';
    END IF;
END
$$;

-- Create Logs Table
CREATE TABLE IF NOT EXISTS logs (
    id SERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL,
    timestamp TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    level VARCHAR(20) NOT NULL,
    service_name VARCHAR(100) NOT NULL,
    message TEXT NOT NULL,
    metadata JSONB
);

-- B-tree for searches by service
CREATE INDEX idx_logs_tenant_service ON logs(tenant_id, service_name);

-- BRIN stores only the smallest and largest time of each block range.
-- It helps only if rows are stored in time order, as new log lines are.
CREATE INDEX idx_logs_timestamp_brin ON logs USING BRIN (timestamp);

-- Enable RLS
ALTER TABLE logs ENABLE ROW LEVEL SECURITY;

-- RLS Policies
CREATE POLICY tenant_isolation_policy_logs ON logs
    USING (tenant_id = NULLIF(current_setting('app.current_tenant', true), '')::uuid);

-- Grants
GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO log_app_user;
GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO log_app_user;
