-- The role of the application. Row-level security applies to it.
CREATE ROLE app_user LOGIN PASSWORD 'password';

-- Grant necessary privileges to the app_user role
GRANT USAGE ON SCHEMA public TO app_user;

-- Create a table to store tenant information
CREATE TABLE tenants (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT NOT NULL UNIQUE
);

-- Create the main partitioned table for sensor readings
CREATE TABLE sensor_readings (
    id UUID DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    sensor_id UUID NOT NULL,
    payload JSONB NOT NULL,
    reading_time TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (id, reading_time)
) PARTITION BY RANGE (reading_time);

-- Grant permissions to the app_user on the tables
GRANT SELECT ON tenants TO app_user;
GRANT SELECT, INSERT, UPDATE, DELETE ON sensor_readings TO app_user;

-- Enable Row-Level Security on both tables
ALTER TABLE tenants ENABLE ROW LEVEL SECURITY;
ALTER TABLE sensor_readings ENABLE ROW LEVEL SECURITY;

-- The table owner (postgres) is not restricted. app_user is.

-- Policy for TENANTS
-- Allow app_user to see ONLY their own tenant record
CREATE POLICY tenants_isolation ON tenants
    FOR SELECT
    TO app_user
    USING (id = NULLIF(current_setting('app.current_tenant', true), '')::UUID);

-- Policy for SENSOR_READINGS
-- Allow app_user to access ONLY their own sensor readings (ALL operations)
CREATE POLICY sensor_readings_isolation ON sensor_readings
    FOR ALL
    TO app_user
    USING (tenant_id = NULLIF(current_setting('app.current_tenant', true), '')::UUID);
