$ErrorActionPreference = "Stop"
$PSNativeCommandUseErrorActionPreference = $false
Set-Location $PSScriptRoot
. "$PSScriptRoot/../lab.ps1"
Reset-Lab

$app = ".\bin\ticketing-app.exe"
$tenantA = "00000000-0000-0000-0000-000000000001"
$tenantB = "00000000-0000-0000-0000-000000000002"

# Runs the program, prints the output, checks the exit code and a text in the output.
function Step([int]$code, [string]$pattern, [string[]]$arguments) {
    $script:out = (& $app @arguments) -join "`n"
    Write-Host $script:out
    if ($LASTEXITCODE -ne $code) { throw "exit code $LASTEXITCODE, expected $code : $arguments" }
    if ($script:out -notmatch $pattern) { throw "output does not match '$pattern' : $arguments" }
}

# Runs SQL with psql as the given database user, prints the output and checks it.
function Sql([string]$user, [string]$pattern, [string]$query) {
    $out = (docker compose exec -T db psql -U $user -d ticketing_db -tAq -v ON_ERROR_STOP=1 -c $query 2>&1) -join "`n"
    Write-Host $out
    if ($out -notmatch $pattern) { throw "psql output does not match '$pattern' : $query" }
}

try {
    $env:TENANT_ID = $tenantA
    ./build.ps1
    if ($LASTEXITCODE -ne 0) { throw "build failed" }
    docker compose up -d --wait
    if ($LASTEXITCODE -ne 0) { throw "database did not start" }

    Write-Host "--- 1. Tenant A creates an event with 5 seats"
    Step 0 "ID=" @("setup", "Rock Concert", "5")
    $eventId = [regex]::Match($out, "ID=(\S+)").Groups[1].Value
    Step 0 "Seats: 5" @("list", $eventId)
    $seats = @([regex]::Matches($out, "\[(\S+)\]") | ForEach-Object { $_.Groups[1].Value })

    Write-Host "--- 2. Pessimistic booking of seat S001, then a second try (must fail)"
    Step 0 "Seat booked" @("book-pessimistic", $seats[0])
    Step 1 "seat already booked" @("book-pessimistic", $seats[0])

    Write-Host "--- 3. Optimistic booking of seat S002, then a try with the old version (must fail)"
    Step 0 "Seat booked" @("book-optimistic", $seats[1], "1")
    Step 1 "version mismatch" @("book-optimistic", $seats[1], "1")

    Write-Host "--- 4. Five buyers book seat S003 at the same time"
    Step 0 "Winners: 1 of 5" @("simulate-race", $seats[2], "1", "5")

    Write-Host "--- 5. Tenant B sees no seats and cannot book (must fail)"
    $env:TENANT_ID = $tenantB
    Step 0 "Seats: 0" @("list", $eventId)
    Step 1 "seat not found" @("book-pessimistic", $seats[3])
    Step 1 "seat not found" @("book-optimistic", $seats[3], "1")
    Sql "ticketing_app_user" "violates row-level security policy" @"
SET app.current_tenant = '$tenantB';
INSERT INTO events (tenant_id, name, date) VALUES ('$tenantA', 'Intruder', now());
"@

    Write-Host "--- 6. Final state of tenant A"
    $env:TENANT_ID = $tenantA
    Step 0 "(?s)S001: sold \(version 2\).*S003: sold \(version 2\).*S004: available \(version 1\)" @("list", $eventId)

} finally {
    $env:TENANT_ID = $null
    docker compose down -v
}
exit 0
