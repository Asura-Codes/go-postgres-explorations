#!/bin/sh
# Copies the primary into the empty data folder, then starts as a standby.
set -e
if [ ! -s "$PGDATA/PG_VERSION" ]; then
    # -R writes standby.signal and the connection to the primary.
    PGPASSWORD=replicatorpassword pg_basebackup -h primary -U replicator -D "$PGDATA" -R -X stream
fi
exec docker-entrypoint.sh postgres
