$ErrorActionPreference = "Stop"
$PSNativeCommandUseErrorActionPreference = $false
Set-Location $PSScriptRoot
. "$PSScriptRoot/../lab.ps1"
Reset-Lab

$app = ".\bin\hr-app.exe"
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
    $out = (docker compose exec -T db psql -U $user -d hr_db -tAq -v ON_ERROR_STOP=1 -c $query 2>&1) -join "`n"
    Write-Host $out
    if ($out -notmatch $pattern) { throw "psql output does not match '$pattern' : $query" }
}

try {
    $env:TENANT_ID = $tenantA
    ./build.ps1
    if ($LASTEXITCODE -ne 0) { throw "build failed" }
    docker compose up -d --wait
    if ($LASTEXITCODE -ne 0) { throw "database did not start" }

    Write-Host "--- 1. Tenant A creates a department and hires an employee"
    Step 0 "ID: 1" @("dept-create", "Engineering", "New York")
    Step 0 "ID: 1" @("emp-hire", "John", "Doe", "john.doe@example.com", "1", "75000")
    Step 0 "Employees: 1" @("emp-list")

    Write-Host "--- 2. Tenant B sees none of these rows"
    $env:TENANT_ID = $tenantB
    Step 0 "Employees: 0" @("emp-list")
    Step 0 "Departments: 0" @("dept-list")

    Write-Host "--- 3. Tenant B cannot change them (these three calls must fail)"
    Step 1 "employee 1: not found" @("emp-fire", "1")
    Step 1 "department 1: not found" @("dept-delete", "1")
    Step 1 "foreign key" @("emp-hire", "Eve", "Roe", "eve@example.com", "1", "1")

    Write-Host "--- 4. The policy also checks new rows: tenant B inserts a row for tenant A (must fail)"
    Sql "hr_app_user" "violates row-level security policy" @"
SET app.current_tenant = '$tenantB';
INSERT INTO departments (tenant_id, name, location) VALUES ('$tenantA', 'Intruders', 'Nowhere');
"@

    Write-Host "--- 5. Tenant A still has its data. Deleting the department keeps the employee"
    $env:TENANT_ID = $tenantA
    Step 0 "department 1," @("emp-list")
    Step 0 "deleted" @("dept-delete", "1")
    Step 0 "department none" @("emp-list")

} finally {
    $env:TENANT_ID = $null
    docker compose down -v
}
exit 0
