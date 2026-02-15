$ErrorActionPreference = "Stop"
Set-Location $PSScriptRoot
. "$PSScriptRoot/../lab.ps1"
Reset-Lab
$app = "./bin/iot-cli.exe"

function Invoke-App {
    & $app @args
    if ($LASTEXITCODE -ne 0) { throw "iot-cli $($args[0]) ended with exit code $LASTEXITCODE" }
}

$tenantA = "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa"
$tenantB = "bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb"
$direct = "postgres://iot_app_user:iot_password@127.0.0.1:5432/postgres?sslmode=disable"
# simple_protocol: pgx keeps no prepared statements on a server connection that it may not get again
$bouncer = "postgres://iot_app_user:iot_password@127.0.0.1:6432/postgres?sslmode=disable&default_query_exec_mode=simple_protocol"

function Invoke-Sql([string]$sql) {
    $result = docker compose exec -T postgres psql -v ON_ERROR_STOP=1 -U postgres -d postgres -qtAc $sql
    if ($LASTEXITCODE -ne 0) { throw "SQL failed: $sql" }
    $result
}
# psql as the restricted user, with the tenant already set for the session
function Invoke-AsTenant([string]$tenant, [string]$sql) {
    docker compose exec -T -e PGPASSWORD=iot_password -e "PGOPTIONS=-c app.current_tenant=$tenant" postgres `
        psql -v ON_ERROR_STOP=1 -h 127.0.0.1 -U iot_app_user -d postgres -qtAc $sql 2>&1
}
function Test-Stored([string]$tenant) {
    $count = Invoke-Sql "SELECT count(*) FROM readings WHERE tenant_id = '$tenant'"
    Write-Host "Readings stored in the database: $count"
    if ("$count" -ne "10000") { throw "expected 10000 readings" }
}

try {
    ./build.ps1
    if ($LASTEXITCODE -ne 0) { throw "build failed" }
    docker compose up -d --wait
    if ($LASTEXITCODE -ne 0) { throw "database did not start" }

    Write-Host "--- 1. Direct connection: 20 workers share a pool of 5 connections"
    $env:DATABASE_URL = $direct
    $env:POOL_MAX_CONNS = "5"
    Invoke-App simulate -tenant $tenantA -workers 20
    Test-Stored $tenantA

    Write-Host "--- 2. Through PgBouncer: 20 client connections share 5 server connections"
    $env:DATABASE_URL = $bouncer
    $env:POOL_MAX_CONNS = "20"
    Invoke-App simulate -tenant $tenantB -workers 20
    Test-Stored $tenantB
    $servers = Invoke-Sql "SELECT count(*) FROM pg_stat_activity WHERE usename = 'iot_app_user'"
    Write-Host "Server connections of iot_app_user: $servers"
    if ([int]"$servers" -gt 5) { throw "PgBouncer opened more than 5 server connections" }
    $stats = docker compose exec -T -e PGPASSWORD=iot_password pgbouncer `
        psql -h 127.0.0.1 -p 5432 -U iot_app_user -d pgbouncer -qAxc "SHOW STATS_TOTALS"
    if ($LASTEXITCODE -ne 0) { throw "could not read the PgBouncer statistics" }
    # the first block is the database postgres; wait_time is in microseconds
    $wait = [long](($stats | Select-String "^wait_time\|(\d+)" | ForEach-Object { $_.Matches[0].Groups[1].Value } |
        Measure-Object -Sum).Sum)
    Write-Host "Time clients waited inside PgBouncer for a server connection: $([int]($wait / 1000)) ms"
    if ($wait -le 0) { throw "no waiting was measured" }

    Write-Host "--- 3. Does the tenant stay on a shared server connection?"
    $check = Invoke-App leak-check -tenant $tenantB
    $check
    if (-not ($check -match "tenant=none, sensors=0$")) { throw "the tenant leaked to another client" }

    Write-Host "--- 4. Tenant A tries to read and change the rows of tenant B"
    $seen = Invoke-AsTenant $tenantA "SELECT count(*) FROM readings WHERE tenant_id = '$tenantB'"
    $changed = Invoke-AsTenant $tenantA "WITH u AS (UPDATE readings SET value = 0 WHERE tenant_id = '$tenantB' RETURNING 1) SELECT count(*) FROM u"
    Write-Host "Rows seen: $seen, rows changed: $changed"
    if ("$seen" -ne "0" -or "$changed" -ne "0") { throw "tenant A reached rows of tenant B" }
    $insert = Invoke-AsTenant $tenantA "INSERT INTO sensors (tenant_id, name, type) VALUES ('$tenantB', 'x', 'x')"
    if ($LASTEXITCODE -eq 0 -or -not ("$insert" -match "row-level security")) { throw "insert for another tenant was not refused: $insert" }
    Write-Host "Insert for tenant B: refused by row-level security"

}
finally {
    docker compose down -v
}
