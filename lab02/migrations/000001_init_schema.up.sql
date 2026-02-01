CREATE TABLE IF NOT EXISTS categories (
    id SERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL,
    name VARCHAR(255) NOT NULL,
    parent_id INTEGER,
    UNIQUE(tenant_id, name),
    UNIQUE(tenant_id, id),
    -- With tenant_id in the key, a parent of another tenant is not possible.
    FOREIGN KEY (tenant_id, parent_id) REFERENCES categories(tenant_id, id)
);

CREATE TABLE IF NOT EXISTS assets (
    id SERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL,
    name VARCHAR(255) NOT NULL,
    url TEXT NOT NULL,
    category_id INTEGER NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (tenant_id, category_id) REFERENCES categories(tenant_id, id),
    UNIQUE(tenant_id, id)
);

CREATE TABLE IF NOT EXISTS tags (
    id SERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL,
    name VARCHAR(255) NOT NULL,
    UNIQUE(tenant_id, name),
    UNIQUE(tenant_id, id)
);

CREATE TABLE IF NOT EXISTS asset_tags (
    tenant_id UUID NOT NULL,
    asset_id INTEGER,
    tag_id INTEGER,
    PRIMARY KEY (asset_id, tag_id),
    FOREIGN KEY (tenant_id, asset_id) REFERENCES assets(tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, tag_id) REFERENCES tags(tenant_id, id) ON DELETE CASCADE
);

-- Enable RLS
ALTER TABLE categories ENABLE ROW LEVEL SECURITY;
ALTER TABLE assets ENABLE ROW LEVEL SECURITY;
ALTER TABLE tags ENABLE ROW LEVEL SECURITY;
ALTER TABLE asset_tags ENABLE ROW LEVEL SECURITY;

-- A policy with only USING also checks new and changed rows (WITH CHECK).
CREATE POLICY tenant_isolation_policy ON categories
    USING (tenant_id = NULLIF(current_setting('app.current_tenant', true), '')::uuid);

CREATE POLICY tenant_isolation_policy ON assets
    USING (tenant_id = NULLIF(current_setting('app.current_tenant', true), '')::uuid);

CREATE POLICY tenant_isolation_policy ON tags
    USING (tenant_id = NULLIF(current_setting('app.current_tenant', true), '')::uuid);

CREATE POLICY tenant_isolation_policy ON asset_tags
    USING (tenant_id = NULLIF(current_setting('app.current_tenant', true), '')::uuid);

-- The program connects as this role. It does not own the tables, so row-level security applies.
DO $$
BEGIN
    IF NOT EXISTS (SELECT FROM pg_catalog.pg_roles WHERE rolname = 'dam_app_user') THEN
        CREATE ROLE dam_app_user WITH LOGIN PASSWORD 'dam_app_password';
    END IF;
END
$$;

-- Not ALL PRIVILEGES: that includes TRUNCATE, which ignores row-level security.
GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO dam_app_user;
GRANT USAGE ON ALL SEQUENCES IN SCHEMA public TO dam_app_user;
