-- Write Model: Players
CREATE TABLE IF NOT EXISTS players (
    id SERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL,
    username VARCHAR(100) NOT NULL,
    region VARCHAR(50) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(tenant_id, username),
    UNIQUE(tenant_id, id)
);

-- Write Model: Scores
CREATE TABLE IF NOT EXISTS scores (
    id SERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL,
    player_id INTEGER,
    value INTEGER NOT NULL,
    game_mode VARCHAR(50) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (tenant_id, player_id) REFERENCES players(tenant_id, id) ON DELETE CASCADE
);

CREATE INDEX idx_scores_value ON scores(value DESC);
CREATE INDEX idx_players_region ON players(region);

-- Enable RLS on Base Tables
ALTER TABLE players ENABLE ROW LEVEL SECURITY;
ALTER TABLE scores ENABLE ROW LEVEL SECURITY;

-- A policy with only USING also checks new and changed rows (WITH CHECK).
CREATE POLICY tenant_isolation_policy_players ON players
    USING (tenant_id = NULLIF(current_setting('app.current_tenant', true), '')::uuid);

CREATE POLICY tenant_isolation_policy_scores ON scores
    USING (tenant_id = NULLIF(current_setting('app.current_tenant', true), '')::uuid);

-- The program connects as this role. It does not own the tables, so row-level security applies.
DO $$
BEGIN
    IF NOT EXISTS (SELECT FROM pg_catalog.pg_roles WHERE rolname = 'game_app_user') THEN
        CREATE ROLE game_app_user WITH LOGIN PASSWORD 'game_app_password';
    END IF;
END
$$;

-- Not ALL PRIVILEGES: that includes TRUNCATE, which ignores row-level security.
GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO game_app_user;
GRANT USAGE ON ALL SEQUENCES IN SCHEMA public TO game_app_user;

-- Read Model: Materialized View (CQRS)
-- A refresh runs as the owner (postgres), so the view holds the scores of all tenants.
-- A materialized view cannot have row-level security. The program gets no right to read it.
CREATE MATERIALIZED VIEW global_leaderboard_mv AS
    WITH best AS (
        SELECT tenant_id, player_id, MAX(value) AS score
        FROM scores
        GROUP BY tenant_id, player_id
    )
    SELECT
        b.tenant_id,
        DENSE_RANK() OVER (PARTITION BY b.tenant_id ORDER BY b.score DESC) AS rank,
        DENSE_RANK() OVER (PARTITION BY b.tenant_id, p.region ORDER BY b.score DESC) AS region_rank,
        p.username,
        p.region,
        b.score
    FROM best b
    JOIN players p ON b.player_id = p.id AND b.tenant_id = p.tenant_id;

CREATE INDEX idx_mv_tenant_rank ON global_leaderboard_mv(tenant_id, rank);

-- The program reads this view. It shows only the rows of the current tenant.
CREATE VIEW leaderboard WITH (security_barrier) AS
    SELECT rank, region_rank, username, region, score
    FROM global_leaderboard_mv
    WHERE tenant_id = NULLIF(current_setting('app.current_tenant', true), '')::uuid;

GRANT SELECT ON leaderboard TO game_app_user;

-- The program may refresh the materialized view only through this function.
CREATE FUNCTION refresh_leaderboard_safe() RETURNS void AS $$
BEGIN
    REFRESH MATERIALIZED VIEW global_leaderboard_mv;
END;
$$ LANGUAGE plpgsql SECURITY DEFINER SET search_path = public;

REVOKE EXECUTE ON FUNCTION refresh_leaderboard_safe() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION refresh_leaderboard_safe() TO game_app_user;

-- Notification: sent when the transaction commits.
-- It carries no data, because every database user can listen on every channel.
CREATE FUNCTION notify_score_update() RETURNS TRIGGER AS $$
BEGIN
    PERFORM pg_notify('score_update', '');
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER score_updated_trigger
AFTER INSERT OR UPDATE ON scores
FOR EACH ROW EXECUTE FUNCTION notify_score_update();
