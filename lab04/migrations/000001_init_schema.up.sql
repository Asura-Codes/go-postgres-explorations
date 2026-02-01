-- Write Model: Components with stock tracking
CREATE TABLE IF NOT EXISTS components (
    id SERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL,
    name VARCHAR(100) NOT NULL,
    stock INT NOT NULL CHECK (stock >= 0),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(tenant_id, name),
    UNIQUE(tenant_id, id) -- Required for FK referencing
);

-- Write Model: Products being assembled
CREATE TABLE IF NOT EXISTS products (
    id SERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL,
    name VARCHAR(100) NOT NULL,
    status VARCHAR(50) NOT NULL DEFAULT 'PENDING',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(tenant_id, id)
);

-- Audit log of assembly. The program may add and read rows, not change them.
CREATE TABLE IF NOT EXISTS assembly_logs (
    id SERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL,
    product_id INT NOT NULL,
    component_id INT NOT NULL,
    quantity_used INT NOT NULL CHECK (quantity_used > 0),
    assembled_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (tenant_id, product_id) REFERENCES products(tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, component_id) REFERENCES components(tenant_id, id) ON DELETE RESTRICT
);

-- Enable RLS
ALTER TABLE components ENABLE ROW LEVEL SECURITY;
ALTER TABLE products ENABLE ROW LEVEL SECURITY;
ALTER TABLE assembly_logs ENABLE ROW LEVEL SECURITY;

-- A policy with only USING also checks new and changed rows (WITH CHECK).
CREATE POLICY tenant_isolation_policy_components ON components
    USING (tenant_id = NULLIF(current_setting('app.current_tenant', true), '')::uuid);

CREATE POLICY tenant_isolation_policy_products ON products
    USING (tenant_id = NULLIF(current_setting('app.current_tenant', true), '')::uuid);

CREATE POLICY tenant_isolation_policy_assembly_logs ON assembly_logs
    USING (tenant_id = NULLIF(current_setting('app.current_tenant', true), '')::uuid);

-- The program connects as this role. It does not own the tables, so row-level security applies.
DO $$
BEGIN
    IF NOT EXISTS (SELECT FROM pg_catalog.pg_roles WHERE rolname = 'mfg_app_user') THEN
        CREATE ROLE mfg_app_user WITH LOGIN PASSWORD 'mfg_app_password';
    END IF;
END
$$;

GRANT SELECT, INSERT, UPDATE ON components, products TO mfg_app_user;
GRANT SELECT, INSERT ON assembly_logs TO mfg_app_user;
GRANT USAGE ON ALL SEQUENCES IN SCHEMA public TO mfg_app_user;
