CREATE EXTENSION IF NOT EXISTS postgres_fdw;

-- Server for EU Shard
CREATE SERVER shard_eu_server 
    FOREIGN DATA WRAPPER postgres_fdw 
    OPTIONS (host 'lab16_shard_eu', port '5432', dbname 'sales_db', use_remote_estimate 'true');

CREATE USER MAPPING IF NOT EXISTS FOR postgres 
    SERVER shard_eu_server 
    OPTIONS (user 'postgres', password 'password');

-- Server for US Shard
CREATE SERVER shard_us_server 
    FOREIGN DATA WRAPPER postgres_fdw 
    OPTIONS (host 'lab16_shard_us', port '5432', dbname 'sales_db', use_remote_estimate 'true');

CREATE USER MAPPING IF NOT EXISTS FOR postgres 
    SERVER shard_us_server 
    OPTIONS (user 'postgres', password 'password');

-- Partitioned Parent Table
CREATE TABLE sales (
    id UUID,
    amount NUMERIC(10, 2) NOT NULL,
    currency CHAR(3) NOT NULL,
    created_at TIMESTAMPTZ
) PARTITION BY LIST (currency);

-- Foreign Partitions
CREATE FOREIGN TABLE sales_eu 
    PARTITION OF sales FOR VALUES IN ('EUR')
    SERVER shard_eu_server OPTIONS (table_name 'sales');

CREATE FOREIGN TABLE sales_us 
    PARTITION OF sales FOR VALUES IN ('USD')
    SERVER shard_us_server OPTIONS (table_name 'sales');
