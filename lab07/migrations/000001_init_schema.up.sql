-- Restricted user of the application. Row-level security applies to it.
CREATE ROLE catalog_app_user WITH LOGIN PASSWORD 'catalog_app_password';

CREATE TABLE movies (
    id UUID DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    title TEXT NOT NULL,
    release_year INTEGER NOT NULL,
    metadata JSONB NOT NULL DEFAULT '{}',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (tenant_id, id)
);

ALTER TABLE movies ENABLE ROW LEVEL SECURITY;

CREATE POLICY tenant_isolation_policy ON movies
    USING (tenant_id = current_setting('app.current_tenant')::uuid);

GRANT SELECT, INSERT, UPDATE, DELETE ON movies TO catalog_app_user;

-- GIN index for containment searches (@>) in the metadata
CREATE INDEX idx_movies_metadata ON movies USING GIN (metadata);
