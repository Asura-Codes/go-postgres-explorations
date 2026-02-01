$ErrorActionPreference = "Stop"
$PSNativeCommandUseErrorActionPreference = $false
Set-Location $PSScriptRoot
. "$PSScriptRoot/../lab.ps1"
Reset-Lab

$app = ".\bin\manufacturing-app.exe"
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
    $out = (docker compose exec -T db psql -U $user -d manufacturing_db -tAq -v ON_ERROR_STOP=1 -c $query 2>&1) -join "`n"
    Write-Host $out
    if ($out -notmatch $pattern) { throw "psql output does not match '$pattern' : $query" }
}

try {
    $env:TENANT_ID = $tenantA
    ./build.ps1
    if ($LASTEXITCODE -ne 0) { throw "build failed" }
    docker compose up -d --wait
    if ($LASTEXITCODE -ne 0) { throw "database did not start" }

    Write-Host "--- 1. Tenant A adds components and two products"
    Step 0 "ID=1" @("inventory-add", "Steel Sheet", "100")
    Step 0 "ID=2" @("inventory-add", "Bolts", "500")
    Step 0 "ID=3" @("inventory-add", "Motor", "10")
    Step 0 "PENDING" @("product-create", "Industrial Fan")
    Step 0 "PENDING" @("product-create", "Large Fan")

    Write-Host "--- 2. Assemble product 1"
    Step 0 "Product 1 assembled" @("assemble", "1", "1:1", "2:4", "3:1")

    Write-Host "--- 3. Product 2 needs 10 motors, 9 are left: sheets and bolts are taken first (must fail)"
    Step 1 "components_stock_check" @("assemble", "2", "1:1", "2:4", "3:10")
    Step 0 "(?s)Steel Sheet: 99.*Bolts: 496.*Motor: 9" @("inventory-list")
    Write-Host "Status of product 2 and number of log rows:"
    Sql "postgres" "^PENDING\|3$" "SELECT status, (SELECT count(*) FROM assembly_logs) FROM products WHERE id = 2"

    Write-Host "--- 4. Three workers assemble product 2 at the same time: an advisory lock lets one do it"
    Step 0 "Succeeded: 1 of 3" @("assemble-race", "2", "3", "1:1", "2:4", "3:1")
    Step 0 "(?s)Steel Sheet: 98.*Bolts: 492.*Motor: 8" @("inventory-list")

    Write-Host "--- 5. Tenant B sees nothing and cannot use the stock or products of tenant A (two calls must fail)"
    $env:TENANT_ID = $tenantB
    Step 0 "Inventory: 0 components" @("inventory-list")
    Step 1 "product 1 not found" @("assemble", "1", "1:1")
    Step 0 "ID=3" @("product-create", "Copy Fan")
    Step 1 "component 1 not found" @("assemble", "3", "1:1")
    Sql "mfg_app_user" "violates row-level security policy" @"
SET app.current_tenant = '$tenantB';
INSERT INTO components (tenant_id, name, stock) VALUES ('$tenantA', 'Intruder', 1);
"@

} finally {
    $env:TENANT_ID = $null
    docker compose down -v
}
exit 0
