CREATE TABLE IF NOT EXISTS departments (
    id SERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL,
    name VARCHAR(100) NOT NULL,
    location VARCHAR(100) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(tenant_id, name),
    UNIQUE(tenant_id, id)
);

CREATE TABLE IF NOT EXISTS employees (
    id SERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL,
    first_name VARCHAR(50) NOT NULL,
    last_name VARCHAR(50) NOT NULL,
    email VARCHAR(100) NOT NULL,
    department_id INTEGER,
    salary DECIMAL(12, 2) NOT NULL,
    hire_date DATE NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(tenant_id, email),
    FOREIGN KEY (tenant_id, department_id) REFERENCES departments(tenant_id, id)
        -- Only department_id becomes NULL. Without the column list, tenant_id would become NULL too.
        ON DELETE SET NULL (department_id)
);

-- Enable RLS
ALTER TABLE departments ENABLE ROW LEVEL SECURITY;
ALTER TABLE employees ENABLE ROW LEVEL SECURITY;

-- The program sets 'app.current_tenant' in each transaction. Without it no row is visible.
-- A policy with only USING also checks new and changed rows (WITH CHECK).
CREATE POLICY tenant_isolation_policy ON departments
    USING (tenant_id = NULLIF(current_setting('app.current_tenant', true), '')::uuid);

CREATE POLICY tenant_isolation_policy ON employees
    USING (tenant_id = NULLIF(current_setting('app.current_tenant', true), '')::uuid);

-- The program connects as this role. It does not own the tables, so row-level security applies.
DO $$
BEGIN
    IF NOT EXISTS (SELECT FROM pg_catalog.pg_roles WHERE rolname = 'hr_app_user') THEN
        CREATE ROLE hr_app_user WITH LOGIN PASSWORD 'hr_app_password';
    END IF;
END
$$;

-- Not ALL PRIVILEGES: that includes TRUNCATE, which ignores row-level security.
GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO hr_app_user;
GRANT USAGE ON ALL SEQUENCES IN SCHEMA public TO hr_app_user;
