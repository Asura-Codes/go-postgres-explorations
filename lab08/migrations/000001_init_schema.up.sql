-- Enable pg_trgm for fuzzy matching
CREATE EXTENSION IF NOT EXISTS pg_trgm;
-- Enable btree_gin for composite GIN indexes with UUID
CREATE EXTENSION IF NOT EXISTS btree_gin;

-- Create application user
CREATE ROLE knowledge_app_user WITH LOGIN PASSWORD 'knowledge_app_password';

CREATE TABLE documents (
    id UUID DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    title TEXT NOT NULL,
    content TEXT NOT NULL,
    language TEXT NOT NULL DEFAULT 'english',
    -- words of title and content, filled when the document is inserted
    search_vector tsvector,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (tenant_id, id)
);

-- Enable RLS
ALTER TABLE documents ENABLE ROW LEVEL SECURITY;

-- Create Policy
CREATE POLICY tenant_isolation_policy ON documents
    USING (tenant_id = current_setting('app.current_tenant')::uuid);

-- Grant permissions
GRANT SELECT, INSERT, UPDATE, DELETE ON documents TO knowledge_app_user;

-- Composite GIN index for full-text search with tenant isolation
-- Requires btree_gin extension for UUID support in GIN
CREATE INDEX idx_documents_tenant_search_vector ON documents USING GIN(tenant_id, search_vector);

-- Composite GIN index for fuzzy title search
CREATE INDEX idx_documents_tenant_title_trgm ON documents USING GIN(tenant_id, title gin_trgm_ops);
