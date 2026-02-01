$ErrorActionPreference = "Stop"
$PSNativeCommandUseErrorActionPreference = $false
Set-Location $PSScriptRoot
. "$PSScriptRoot/../lab.ps1"
Reset-Lab

$app = ".\bin\dam-app.exe"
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
    $out = (docker compose exec -T db psql -U $user -d dam_db -tAq -v ON_ERROR_STOP=1 -c $query 2>&1) -join "`n"
    Write-Host $out
    if ($out -notmatch $pattern) { throw "psql output does not match '$pattern' : $query" }
}

try {
    $env:TENANT_ID = $tenantA
    ./build.ps1
    if ($LASTEXITCODE -ne 0) { throw "build failed" }
    docker compose up -d --wait
    if ($LASTEXITCODE -ne 0) { throw "database did not start" }

    Write-Host "--- 1. Tenant A builds a category tree and tags"
    Step 0 "ID=1" @("cat-create", "Photography")
    Step 0 "ID=2" @("cat-create", "Vector Art")
    Step 0 "ID=3" @("cat-create", "Portraits", "1")
    Step 0 "ID=4" @("cat-create", "Studio", "3")
    Step 0 "ID=1" @("tag-create", "HighRes")
    Step 0 "ID=2" @("tag-create", "Commercial")

    Write-Host "--- 2. Two assets with tags"
    Step 0 "ID=1" @("asset-create", "Summer Sunset", "https://example.com/sunset.jpg", "1", "1", "2")
    Step 0 "ID=2" @("asset-create", "Team Portrait", "https://example.com/team.jpg", "4", "2")
    Step 0 "tags: HighRes, Commercial" @("asset-get", "1")

    Write-Host "--- 3. Tag 999 does not exist: the asset and its first tag are rolled back (must fail)"
    Step 1 "foreign key" @("asset-create", "Broken", "https://example.com/broken.jpg", "1", "1", "999")
    Step 0 "Assets: 2" @("asset-list")

    Write-Host "--- 4. The category tree (recursive query)"
    Step 0 "Categories: 4" @("cat-tree")

    Write-Host "--- 5. Tenant B sees nothing and cannot change or use the rows of tenant A"
    $env:TENANT_ID = $tenantB
    Step 0 "Assets: 0" @("asset-list")
    Step 0 "Categories: 0" @("cat-tree")
    Step 0 "Tags: 0" @("tag-list")
    Step 1 "asset 1: not found" @("asset-delete", "1")
    Step 1 "foreign key" @("cat-create", "Intruder", "1")
    Step 1 "foreign key" @("asset-create", "Intruder", "https://example.com/x.jpg", "1")
    Sql "dam_app_user" "violates row-level security policy" @"
SET app.current_tenant = '$tenantB';
INSERT INTO tags (tenant_id, name) VALUES ('$tenantA', 'Intruder');
"@

    Write-Host "--- 6. Tenant A still has both assets"
    $env:TENANT_ID = $tenantA
    Step 0 "Assets: 2" @("asset-list")

} finally {
    $env:TENANT_ID = $null
    docker compose down -v
}
exit 0
