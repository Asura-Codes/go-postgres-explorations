$ErrorActionPreference = "Stop"
Set-Location $PSScriptRoot
. "$PSScriptRoot/../lab.ps1"
Reset-Lab
$app = "./bin/log-app.exe"

function Invoke-App {
    & $app @args
    if ($LASTEXITCODE -ne 0) { throw "log-app $($args[0]) ended with exit code $LASTEXITCODE" }
}

$tenant1 = "00000000-0000-0000-0000-000000000001"
$tenant2 = "00000000-0000-0000-0000-000000000002"

function Invoke-Sql([string]$sql) {
    $result = docker compose exec -T log_db psql -v ON_ERROR_STOP=1 -U user -d log_db -qtAc $sql
    if ($LASTEXITCODE -ne 0) { throw "SQL failed: $sql" }
    $result
}
# psql as the restricted user, with the tenant already set for the session
function Invoke-AsTenant([string]$tenant, [string]$sql) {
    docker compose exec -T -e PGPASSWORD=log_app_password -e "PGOPTIONS=-c app.current_tenant=$tenant" log_db `
        psql -v ON_ERROR_STOP=1 -h 127.0.0.1 -U log_app_user -d log_db -qtAc $sql 2>&1
}

try {
    ./build.ps1
    if ($LASTEXITCODE -ne 0) { throw "build failed" }
    docker compose up -d --wait
    if ($LASTEXITCODE -ne 0) { throw "database did not start" }

    $env:TENANT_ID = $tenant1
    Write-Host "--- 1. Ingest 200000 log lines in time order"
    Invoke-App ingest 200000
    Invoke-Sql "VACUUM ANALYZE logs"
    Invoke-App stats

    Write-Host "--- 2. Newest logs of auth-service"
    Invoke-App query auth-service

    Write-Host "--- 3. Plan for the logs of the last 60 minutes"
    $plan = Invoke-App explain-last 60
    $plan
    if (-not ($plan -match "Bitmap Index Scan on idx_logs_timestamp_brin")) { throw "the BRIN index was not used" }

    Write-Host "--- 4. Size of the BRIN index and of a B-tree on the same column"
    $brin = Invoke-Sql "SELECT pg_size_pretty(pg_relation_size('idx_logs_timestamp_brin'))"
    Invoke-Sql "CREATE INDEX tmp_btree ON logs (timestamp)"
    $btree = Invoke-Sql "SELECT pg_size_pretty(pg_relation_size('tmp_btree'))"
    Invoke-Sql "DROP INDEX tmp_btree"
    Write-Host "BRIN: $brin, B-tree: $btree"

    Write-Host "--- 5. Logs with status 500 in the metadata"
    Invoke-App search-meta '{"status": 500}'

    Write-Host "--- 6. The second tenant"
    $env:TENANT_ID = $tenant2
    $stats = Invoke-App stats
    $stats
    if (-not ($stats -match "Total logs: 0$")) { throw "tenant 2 sees rows of tenant 1" }
    $changed = Invoke-AsTenant $tenant2 "WITH u AS (UPDATE logs SET level = 'X' RETURNING 1) SELECT count(*) FROM u"
    Write-Host "Rows of tenant 1 changed by tenant 2: $changed"
    if ("$changed" -ne "0") { throw "tenant 2 changed rows" }
    $insert = Invoke-AsTenant $tenant2 "INSERT INTO logs (tenant_id, level, service_name, message) VALUES ('$tenant1', 'INFO', 'x', 'x')"
    if ($LASTEXITCODE -eq 0 -or -not ("$insert" -match "row-level security")) { throw "insert for another tenant was not refused: $insert" }
    Write-Host "Insert for tenant 1 by tenant 2: refused by row-level security"

}
finally {
    docker compose down -v
}
