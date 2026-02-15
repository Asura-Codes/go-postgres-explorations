-- Create products table
CREATE TABLE products (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    name TEXT NOT NULL,
    sku TEXT NOT NULL,
    quantity INTEGER NOT NULL DEFAULT 0 CHECK (quantity >= 0),
    reorder_threshold INTEGER NOT NULL DEFAULT 10,
    reorder_amount INTEGER NOT NULL DEFAULT 50,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (tenant_id, sku)
);

-- Create inventory_logs table for auditing
CREATE TABLE inventory_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    product_id UUID NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    change_amount INTEGER NOT NULL,
    reason TEXT NOT NULL,
    -- clock_timestamp() differs within one transaction, so the entries keep their order
    created_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp()
);

-- Enable Row Level Security
ALTER TABLE products ENABLE ROW LEVEL SECURITY;
ALTER TABLE inventory_logs ENABLE ROW LEVEL SECURITY;

-- Create RLS Policies
CREATE POLICY tenant_isolation_policy ON products FOR ALL USING (tenant_id = current_setting('app.current_tenant')::uuid);
CREATE POLICY tenant_isolation_policy ON inventory_logs FOR ALL USING (tenant_id = current_setting('app.current_tenant')::uuid);

-- Create App User
CREATE ROLE inventory_app_user WITH LOGIN PASSWORD 'inventory_password';
GRANT CONNECT ON DATABASE postgres TO inventory_app_user;
GRANT USAGE ON SCHEMA public TO inventory_app_user;
GRANT SELECT, INSERT, UPDATE ON TABLE products TO inventory_app_user;
GRANT SELECT, INSERT ON TABLE inventory_logs TO inventory_app_user;

-- Writes one log entry for every change of the stock.
-- A change made from inside another trigger is the automatic reorder.
CREATE FUNCTION audit_inventory_change()
RETURNS TRIGGER AS $$
BEGIN
    INSERT INTO inventory_logs (tenant_id, product_id, change_amount, reason)
    VALUES (NEW.tenant_id, NEW.id, NEW.quantity - OLD.quantity,
            CASE WHEN pg_trigger_depth() > 1 THEN 'Auto-Reorder: Low Stock' ELSE 'Manual Update' END);
    RETURN NULL;
END;
$$ LANGUAGE plpgsql SECURITY INVOKER; -- runs as the user, so row-level security applies

-- Reorders when the stock falls below the threshold
CREATE FUNCTION check_reorder_level()
RETURNS TRIGGER AS $$
BEGIN
    IF NEW.quantity < NEW.reorder_threshold THEN
        -- this UPDATE fires the triggers again; the stock grows, so there is no second reorder
        UPDATE products SET quantity = quantity + NEW.reorder_amount WHERE id = NEW.id;
    END IF;
    RETURN NULL;
END;
$$ LANGUAGE plpgsql SECURITY INVOKER;

-- Triggers of the same kind fire in the order of their names
CREATE TRIGGER trigger_1_audit
AFTER UPDATE ON products
FOR EACH ROW
WHEN (NEW.quantity <> OLD.quantity)
EXECUTE FUNCTION audit_inventory_change();

CREATE TRIGGER trigger_2_reorder
AFTER UPDATE ON products
FOR EACH ROW
WHEN (NEW.quantity < OLD.quantity)
EXECUTE FUNCTION check_reorder_level();
