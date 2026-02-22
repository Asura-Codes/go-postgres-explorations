-- One row per job: who did it, and when it started and ended.
CREATE TABLE job_runs (
    id BIGSERIAL PRIMARY KEY,
    worker INT NOT NULL,
    started_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp(),
    finished_at TIMESTAMPTZ
);
