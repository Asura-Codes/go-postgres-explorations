$ErrorActionPreference = "Stop"
$PSNativeCommandUseErrorActionPreference = $false
Set-Location $PSScriptRoot
. "$PSScriptRoot/../lab.ps1"
Reset-Lab

$app = ".\bin\leaderboard-app.exe"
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
    $out = (docker compose exec -T db psql -U $user -d gaming_db -tAq -v ON_ERROR_STOP=1 -c $query 2>&1) -join "`n"
    Write-Host $out
    if ($out -notmatch $pattern) { throw "psql output does not match '$pattern' : $query" }
}

# Calls a command again until the output matches: the watcher needs a moment to refresh.
function WaitFor([string]$pattern, [string[]]$arguments) {
    $deadline = (Get-Date).AddSeconds(10)
    while (((& $app @arguments) -join "`n") -notmatch $pattern) {
        if ((Get-Date) -gt $deadline) { throw "no '$pattern' after 10 seconds : $arguments" }
        Start-Sleep -Milliseconds 200
    }
    Step 0 $pattern $arguments
}

$watcher = $null
$log = "bin/watch.log"

try {
    $env:TENANT_ID = $tenantA
    ./build.ps1
    if ($LASTEXITCODE -ne 0) { throw "build failed" }
    docker compose up -d --wait
    if ($LASTEXITCODE -ne 0) { throw "database did not start" }

    Write-Host "--- 1. Tenant A has two players, tenant B has one"
    Step 0 "ID=1" @("player-create", "ProGamer", "EU")
    Step 0 "ID=2" @("player-create", "NightOwl", "US")
    $env:TENANT_ID = $tenantB
    Step 0 "ID=3" @("player-create", "Rival", "EU")

    Write-Host "--- 2. A score without a watcher: the materialized view stays old"
    $env:TENANT_ID = $tenantA
    Step 0 "submitted" @("score-submit", "1", "3000", "Ranked")
    Step 0 "Global leaderboard: 0 players" @("leaderboard-global")

    Write-Host "--- 3. Start the watcher (LISTEN), then submit scores"
    $watcher = Start-Process $app -ArgumentList "watch" -RedirectStandardOutput $log -PassThru -NoNewWindow
    $deadline = (Get-Date).AddSeconds(10)
    while (-not (Select-String -Path $log -Pattern "Listening" -Quiet)) {
        if ((Get-Date) -gt $deadline) { throw "the watcher does not listen" }
        Start-Sleep -Milliseconds 100
    }
    Step 0 "submitted" @("score-submit", "1", "5000", "Ranked")
    Step 0 "submitted" @("score-submit", "2", "1000", "Ranked")
    WaitFor "(?s)2 players.*ProGamer.*5000.*NightOwl.*1000" @("leaderboard-global")
    Step 0 "1\. NightOwl" @("leaderboard-regional", "US")

    Write-Host "--- 4. Tenant B sees only its own player and cannot add a score for player 1 (must fail)"
    $env:TENANT_ID = $tenantB
    Step 0 "submitted" @("score-submit", "3", "9000", "Ranked")
    WaitFor "(?s)1 players.*Rival.*9000" @("leaderboard-global")
    Step 1 "foreign key" @("score-submit", "1", "99999", "Ranked")

    Write-Host "--- 5. The program's database user cannot go around the tenant filter (two errors, then 0 rows)"
    Sql "game_app_user" "permission denied" "SELECT * FROM global_leaderboard_mv"
    Sql "game_app_user" "violates row-level security policy" @"
SET app.current_tenant = '$tenantB';
INSERT INTO players (tenant_id, username, region) VALUES ('$tenantA', 'Intruder', 'EU');
"@
    Sql "game_app_user" "^0$" "SELECT count(*) FROM leaderboard"

    Write-Host "--- 6. Output of the watcher"
    Get-Content $log

} finally {
    if ($watcher) { Stop-Process -Id $watcher.Id -Force -ErrorAction SilentlyContinue }
    $env:TENANT_ID = $null
    docker compose down -v
}
exit 0
