-- Enable PostGIS
CREATE EXTENSION IF NOT EXISTS postgis;
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Create couriers table
CREATE TABLE couriers (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL,
    name TEXT NOT NULL,
    current_location GEOGRAPHY(POINT, 4326) NOT NULL,
    status TEXT NOT NULL DEFAULT 'active',
    last_updated TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- GiST index for searches by distance
CREATE INDEX idx_couriers_location ON couriers USING GIST (current_location);

-- Enable RLS
ALTER TABLE couriers ENABLE ROW LEVEL SECURITY;

-- Create RLS Policy
CREATE POLICY tenant_isolation_policy ON couriers FOR ALL USING (tenant_id = current_setting('app.current_tenant')::uuid);

-- Create App User
CREATE ROLE logistics_app_user WITH LOGIN PASSWORD 'logistics_password';
GRANT USAGE ON SCHEMA public TO logistics_app_user;
GRANT SELECT, INSERT, UPDATE ON TABLE couriers TO logistics_app_user;

-- PostGIS reads this table to work with coordinates
GRANT SELECT ON TABLE spatial_ref_sys TO logistics_app_user;
