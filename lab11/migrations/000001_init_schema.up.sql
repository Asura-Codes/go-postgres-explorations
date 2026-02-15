-- Enable UUID extension
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Create content_items table
CREATE TABLE content_items (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL,
    title TEXT NOT NULL CHECK (char_length(title) <= 50),
    body TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'uploaded',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Create outbox_events table
CREATE TABLE outbox_events (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL,
    aggregate_type TEXT NOT NULL, -- e.g., 'content_item'
    aggregate_id UUID NOT NULL,   -- e.g., content_items.id
    event_type TEXT NOT NULL,     -- e.g., 'ContentUploaded'
    payload JSONB NOT NULL,
    status TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'processed')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    processed_at TIMESTAMPTZ
);

-- Index for the processor: pending events of a tenant, oldest first
CREATE INDEX idx_outbox_pending ON outbox_events (tenant_id, created_at) WHERE status = 'pending';

-- Enable Row Level Security
ALTER TABLE content_items ENABLE ROW LEVEL SECURITY;
ALTER TABLE outbox_events ENABLE ROW LEVEL SECURITY;

-- Create RLS Policies
CREATE POLICY tenant_isolation_policy ON content_items FOR ALL USING (tenant_id = current_setting('app.current_tenant')::uuid);
CREATE POLICY tenant_isolation_policy ON outbox_events FOR ALL USING (tenant_id = current_setting('app.current_tenant')::uuid);

-- Create App User
CREATE ROLE outbox_app_user WITH LOGIN PASSWORD 'outbox_password';
GRANT USAGE ON SCHEMA public TO outbox_app_user;
GRANT SELECT, INSERT, UPDATE ON content_items, outbox_events TO outbox_app_user;
