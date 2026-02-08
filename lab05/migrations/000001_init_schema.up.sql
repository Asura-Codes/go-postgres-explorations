-- The program connects as this role. It does not own the tables, so row-level security applies.
DO $$
BEGIN
    IF NOT EXISTS (SELECT FROM pg_catalog.pg_roles WHERE rolname = 'ticketing_app_user') THEN
        CREATE ROLE ticketing_app_user WITH LOGIN PASSWORD 'ticketing_app_password';
    END IF;
END
$$;

-- Create Seat Status Enum
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'seat_status') THEN
        CREATE TYPE seat_status AS ENUM ('available', 'reserved', 'sold');
    END IF;
END$$;

-- Events Table
CREATE TABLE IF NOT EXISTS events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    name TEXT NOT NULL,
    date TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(tenant_id, name),
    UNIQUE(tenant_id, id) -- Required for FK referencing
);

-- Seats Table
CREATE TABLE IF NOT EXISTS seats (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    event_id UUID NOT NULL,
    seat_number TEXT NOT NULL,
    price DECIMAL(10, 2) NOT NULL,
    status seat_status NOT NULL DEFAULT 'available',
    version INTEGER NOT NULL DEFAULT 1,
    updated_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (tenant_id, event_id) REFERENCES events(tenant_id, id) ON DELETE CASCADE,
    UNIQUE(tenant_id, event_id, seat_number)
);

-- Enable RLS
ALTER TABLE events ENABLE ROW LEVEL SECURITY;
ALTER TABLE seats ENABLE ROW LEVEL SECURITY;

-- A policy with only USING also checks new and changed rows (WITH CHECK).
CREATE POLICY tenant_isolation_policy_events ON events
    USING (tenant_id = NULLIF(current_setting('app.current_tenant', true), '')::uuid);

CREATE POLICY tenant_isolation_policy_seats ON seats
    USING (tenant_id = NULLIF(current_setting('app.current_tenant', true), '')::uuid);

-- Grants
-- Not ALL PRIVILEGES: that includes TRUNCATE, which ignores row-level security.
GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO ticketing_app_user;
GRANT USAGE ON ALL SEQUENCES IN SCHEMA public TO ticketing_app_user;
