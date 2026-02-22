#!/bin/sh
# Runs once, when the primary creates its data folder.
set -e
psql -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" \
    -c "CREATE ROLE replicator WITH LOGIN REPLICATION PASSWORD 'replicatorpassword'"
echo "host replication replicator all scram-sha-256" >> "$PGDATA/pg_hba.conf"
