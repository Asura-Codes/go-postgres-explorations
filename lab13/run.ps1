$ErrorActionPreference = "Stop"
$PSNativeCommandUseErrorActionPreference = $false
Set-Location $PSScriptRoot
. "$PSScriptRoot/../lab.ps1"
Reset-Lab

$ACME = @("-tenant", "Acme Corp", "-password", "acme_secret")
$GLOBEX = @("-tenant", "Globex Inc", "-password", "globex_secret")

function App($command, $arguments) {
    ./bin/app.exe $command @arguments
    if ($LASTEXITCODE -ne 0) { throw "app $command failed" }
}
function Refused($reason, $command, $arguments) {
    $out = ./bin/app.exe $command @arguments 2>&1
    $code = $LASTEXITCODE
    $out | ForEach-Object { Write-Host "$_" }
    if ($code -ne 1 -or "$out" -notmatch $reason) { throw "app $command should be refused with '$reason'" }
}
# Runs SQL as the superuser.
function Query($sql) {
    $out = docker compose exec -T postgres psql -U postgres -v ON_ERROR_STOP=1 -tAc $sql
    if ($LASTEXITCODE -ne 0) { throw "query failed: $sql" }
    return $out
}

try {
    ./build.ps1
    docker compose up -d --wait
    if ($LASTEXITCODE -ne 0) { throw "database did not start" }

    Write-Host "--- 1. Onboard two tenants: each gets a schema and a database role"
    App onboard $ACME
    App onboard $GLOBEX

    Write-Host "--- 2. Each tenant records a transaction with its own role"
    App transact ($ACME + @("-amount", "1000.50", "-desc", "Consulting"))
    App transact ($GLOBEX + @("-amount", "50000", "-desc", "Doomsday Device"))

    Write-Host "--- 3. Acme reads its own table"
    App list $ACME

    Write-Host "--- 4. Acme tries to read and to write the table of Globex"
    Refused "permission denied for schema" list ($ACME + @("-target", "Globex Inc"))
    Refused "permission denied for schema" transact ($ACME + @("-target", "Globex Inc", "-amount", "1", "-desc", "x"))

    Write-Host "--- 5. A different name that would give the same schema"
    Refused "already taken" onboard @("-tenant", "acme_corp", "-password", "x")

    Write-Host "--- 6. A name that PostgreSQL would cut off"
    Refused "at most 63 bytes" onboard @("-tenant", ("a" * 70), "-password", "x")

    Write-Host "--- 7. A name with SQL in it stays a name"
    App onboard @("-tenant", 'x"; DROP TABLE tenants; --', "-password", "x")
    $count = Query "SELECT count(*) FROM public.tenants"
    Write-Host "tenants in the list: $count"
    if ($count -ne "3") { throw "expected 3 tenants" }

    Write-Host "--- 8. Rows per tenant, counted by the superuser"
    $rows = Query "SELECT (SELECT count(*) FROM tenant_acme_corp.transactions) || ' ' || (SELECT count(*) FROM tenant_globex_inc.transactions)"
    Write-Host "Acme and Globex: $rows"
    if ($rows -ne "1 1") { throw "expected 1 row each" }
}
finally {
    docker compose down -v
}
