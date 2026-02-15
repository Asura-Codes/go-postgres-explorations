$ErrorActionPreference = "Stop"
$PSNativeCommandUseErrorActionPreference = $false
Set-Location $PSScriptRoot
. "$PSScriptRoot/../lab.ps1"
Reset-Lab

$A = "aaaa1111-bbbb-2222-cccc-3333dddd4444"
$B = "bbbb1111-bbbb-2222-cccc-3333dddd4444"

# Runs SQL as the superuser, which sees the rows of all tenants.
function Query($sql) {
    $out = docker compose exec -T postgres psql -U postgres -v ON_ERROR_STOP=1 -tAc $sql
    if ($LASTEXITCODE -ne 0) { throw "query failed: $sql" }
    return $out
}
function Run($expected, $arguments) {
    ./bin/app.exe @arguments
    if ($LASTEXITCODE -ne $expected) { throw "app $($arguments[0]): exit code $LASTEXITCODE, expected $expected" }
}
function Check($what, $actual, $expected) {
    Write-Host "${what}: $actual"
    if ("$actual" -ne "$expected") { throw "${what}: expected $expected" }
}

try {
    ./build.ps1
    docker compose up -d --wait
    if ($LASTEXITCODE -ne 0) { throw "database did not start" }
    $counts = "SELECT (SELECT count(*) FROM content_items) || ' content, ' || (SELECT count(*) FROM outbox_events) || ' events'"

    Write-Host "--- 1. Publish: content and event in one transaction"
    Run 0 @("publish", "-tenant", $A, "-title", "Hello World", "-body", "My first text.")
    Check "rows" (Query $counts) "1 content, 1 events"

    Write-Host "--- 2. A content item that is refused (title longer than 50 characters)"
    Run 1 @("publish", "-tenant", $A, "-title", ("x" * 60), "-body", "too long")
    Check "rows" (Query $counts) "1 content, 1 events"

    Write-Host "--- 3. The processor of another tenant finds nothing"
    Run 0 @("process", "-tenant", $B)

    Write-Host "--- 4. As the app user, tenant B tries to read, change and add rows of tenant A"
    $sql = "SET app.current_tenant = '$B'; SELECT 'rows visible: ' || count(*) FROM outbox_events; " +
        "UPDATE outbox_events SET status = 'processed'; " +
        "INSERT INTO outbox_events (tenant_id, aggregate_type, aggregate_id, event_type, payload) " +
        "VALUES ('$A', 'x', gen_random_uuid(), 'x', '{}');"
    $out = $sql | docker compose exec -T postgres psql -U outbox_app_user -d postgres -tA 2>&1
    $out | ForEach-Object { Write-Host "$_" }
    foreach ($want in "rows visible: 0", "UPDATE 0", "violates row-level security") {
        if (-not ("$out" -match $want)) { throw "tenant isolation: missing '$want'" }
    }

    Write-Host "--- 5. A processor sends the event and stops before it confirms"
    Run 3 @("process", "-tenant", $A, "-crash")
    Check "event status" (Query "SELECT status FROM outbox_events") "pending"

    Write-Host "--- 6. The next run sends the event again and confirms it"
    Run 0 @("process", "-tenant", $A)
    Check "event status" (Query "SELECT status FROM outbox_events") "processed"
}
finally {
    docker compose down -v
}
