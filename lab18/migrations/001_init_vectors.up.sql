CREATE EXTENSION vector;

-- Three numbers per product, written by hand: electronics, clothing, books.
CREATE TABLE products (
    id BIGSERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    embedding vector(3) NOT NULL
);

-- HNSW index for approximate nearest neighbor search with cosine distance (<=>).
CREATE INDEX products_embedding_idx ON products USING hnsw (embedding vector_cosine_ops);
