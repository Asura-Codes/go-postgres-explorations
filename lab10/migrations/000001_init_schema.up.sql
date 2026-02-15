-- Create sensors table
CREATE TABLE sensors (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    name TEXT NOT NULL,
    type TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'active',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Create readings table
CREATE TABLE readings (
    time TIMESTAMPTZ NOT NULL,
    sensor_id UUID NOT NULL REFERENCES sensors(id) ON DELETE CASCADE,
    tenant_id UUID NOT NULL, -- copied from the sensor, so the policy needs no join
    value DOUBLE PRECISION NOT NULL,
    metadata JSONB,
    PRIMARY KEY (time, sensor_id)
);

CREATE INDEX idx_readings_tenant_time ON readings (tenant_id, time DESC);

-- Enable Row Level Security
ALTER TABLE sensors ENABLE ROW LEVEL SECURITY;
ALTER TABLE readings ENABLE ROW LEVEL SECURITY;

-- Row-level security. A missing or empty tenant matches no row.
CREATE POLICY tenant_isolation_policy ON sensors FOR ALL
    USING (tenant_id = NULLIF(current_setting('app.current_tenant', true), '')::uuid);
CREATE POLICY tenant_isolation_policy ON readings FOR ALL
    USING (tenant_id = NULLIF(current_setting('app.current_tenant', true), '')::uuid);

-- Restricted user of the application. Row-level security applies to it.
CREATE ROLE iot_app_user WITH LOGIN PASSWORD 'iot_password';
GRANT SELECT, INSERT ON TABLE sensors TO iot_app_user;
GRANT SELECT, INSERT, UPDATE ON TABLE readings TO iot_app_user;
