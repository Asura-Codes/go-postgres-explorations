$ErrorActionPreference = "Stop"
Push-Location $PSScriptRoot
. "$PSScriptRoot/../lab.ps1"
Reset-Lab
$checker = $null

# Runs a query directly on one server.
function Sql($container, $query) {
    $result = docker exec $container psql -U postgres -v ON_ERROR_STOP=1 -qtAc $query
    if ($LASTEXITCODE -ne 0) { throw "query on $container failed: $query" }
    $result
}

# Runs a query through PgBouncer, as an application would.
function Proxy($query) {
    $result = docker exec -e PGPASSWORD=password lab20_pgbouncer psql -h 127.0.0.1 -p 6432 -U postgres -d postgres -v ON_ERROR_STOP=1 -qtAc $query
    if ($LASTEXITCODE -ne 0) { throw "query through PgBouncer failed: $query" }
    $result
}

try {
    ./build.ps1
    # The PgBouncer configuration is generated, it starts with the primary.
    $null = New-Item -ItemType Directory -Force bin/pgbouncer
    (Get-Content config/pgbouncer.ini.template -Raw).Replace("PRIMARY_HOST", "lab20_primary") |
        Set-Content bin/pgbouncer/pgbouncer.ini -NoNewline
    Copy-Item config/userlist.txt bin/pgbouncer/userlist.txt

    docker compose up -d --wait
    if ($LASTEXITCODE -ne 0) { throw "docker compose up failed" }

    Write-Host "--- 1. The replica streams the changes of the primary"
    $replication = Sql lab20_primary "SELECT state, sync_state FROM pg_stat_replication"
    Write-Host "primary: replication $replication"
    if ($replication -ne "streaming|async") { throw "no streaming replication" }

    Write-Host "--- 2. Write three orders through PgBouncer"
    Proxy "CREATE TABLE orders (id serial PRIMARY KEY, item text NOT NULL)"
    Proxy "INSERT INTO orders (item) VALUES ('keyboard'), ('mouse'), ('screen')"
    $copied = ""
    foreach ($i in 1..50) {
        # The table may not have arrived yet, so ask for it first.
        if ((Sql lab20_replica "SELECT to_regclass('orders')") -eq "orders") {
            $copied = Sql lab20_replica "SELECT count(*) FROM orders"
            if ($copied -eq "3") { break }
        }
        Start-Sleep -Milliseconds 200
    }
    Write-Host "replica: $copied orders, read-only standby: $(Sql lab20_replica "SELECT pg_is_in_recovery()")"
    if ($copied -ne "3") { throw "the rows did not reach the replica" }

    Write-Host "--- 3. Stop the primary"
    $checker = Start-Process -FilePath "$PSScriptRoot/bin/healthcheck.exe" -WorkingDirectory $PSScriptRoot `
        -RedirectStandardOutput bin/healthcheck.log -RedirectStandardError bin/healthcheck.err -PassThru -NoNewWindow
    $null = $checker.Handle
    Start-Sleep -Seconds 2
    $null = docker stop lab20_primary
    if ($LASTEXITCODE -ne 0) { throw "docker stop failed" }
    $ended = $checker.WaitForExit(60000)
    Get-Content bin/healthcheck.log, bin/healthcheck.err
    if (-not $ended -or $checker.ExitCode -ne 0) { throw "the failover did not succeed" }

    Write-Host "--- 4. Read and write through PgBouncer again"
    $before = Proxy "SELECT count(*) FROM orders"
    Proxy "INSERT INTO orders (item) VALUES ('headset')"
    $after = Proxy "SELECT string_agg(item, ', ' ORDER BY id) FROM orders"
    $standby = Proxy "SELECT pg_is_in_recovery()"
    Write-Host "orders before the new write: $before"
    Write-Host "orders after it: $after"
    Write-Host "server behind PgBouncer is a standby: $standby"
    if ($before -ne "3" -or $after -ne "keyboard, mouse, screen, headset" -or $standby -ne "f") { throw "wrong result" }
}
finally {
    if ($checker -and -not $checker.HasExited) { Stop-Process -Id $checker.Id -Force }
    docker compose down -v
    Pop-Location
}
