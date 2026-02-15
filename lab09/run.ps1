$ErrorActionPreference = "Stop"
Set-Location $PSScriptRoot
. "$PSScriptRoot/../lab.ps1"
Reset-Lab
$app = "./bin/inventory-cli.exe"

function Invoke-App {
    & $app @args
    if ($LASTEXITCODE -ne 0) { throw "inventory-cli $($args[0]) ended with exit code $LASTEXITCODE" }
}

$tenant1 = "11111111-1111-1111-1111-111111111111"
$tenant2 = "22222222-2222-2222-2222-222222222222"

function Invoke-Sql([string]$sql) {
    $result = docker compose exec -T postgres psql -v ON_ERROR_STOP=1 -U postgres -d postgres -qtAc $sql
    if ($LASTEXITCODE -ne 0) { throw "SQL failed: $sql" }
    $result
}
# A call that must fail with exit code 1 and the given message
function Assert-Refused([string]$message) {
    $out = & $app @args 2>&1
    if ($LASTEXITCODE -ne 1 -or "$out" -notmatch $message) { throw "tenant 2 was not refused: $out" }
    Write-Host "$($args[0]) by tenant 2: $out"
}

try {
    ./build.ps1
    if ($LASTEXITCODE -ne 0) { throw "build failed" }
    docker compose up -d --wait
    if ($LASTEXITCODE -ne 0) { throw "database did not start" }

    Write-Host "--- 1. Tenant 1 creates a Widget: stock 100, reorder 50 below 10"
    $out = Invoke-App create -tenant $tenant1 -name "Widget" -sku "WID-001" -qty 100 -threshold 10 -amount 50
    $out
    if ("$out" -notmatch "ID: ([0-9a-f-]{36})") { throw "no ID in the output" }
    $id = $Matches[1]

    Write-Host "--- 2. 95 are sold: the stock is set to 5"
    Invoke-App update -tenant $tenant1 -id $id -qty 5
    $product = Invoke-App get -tenant $tenant1 -id $id
    $product
    if (-not ($product -match "Qty: 55,")) { throw "expected a stock of 55" }

    Write-Host "--- 3. The log, newest entry first"
    $log = Invoke-App history -tenant $tenant1 -id $id
    $log
    if (@($log).Count -ne 2) { throw "expected two log entries" }
    if (-not ($log -match "Change: -95, Reason: Manual Update")) { throw "the sale is missing" }
    if (-not ($log -match "Change: 50, Reason: Auto-Reorder")) { throw "the reorder is missing" }
    $sum = Invoke-Sql "SELECT 100 + sum(change_amount) FROM inventory_logs WHERE product_id = '$id'"
    Write-Host "First stock 100 plus all changes in the log: $sum"
    if ("$sum" -ne "55") { throw "the log does not add up" }

    Write-Host "--- 4. Tenant 2 tries to read and change the Widget"
    Assert-Refused "no rows" get -tenant $tenant2 -id $id
    Assert-Refused "not found or access denied" update -tenant $tenant2 -id $id -qty 0
    $log2 = Invoke-App history -tenant $tenant2 -id $id
    Write-Host "Log entries of the Widget seen by tenant 2: $(@($log2 | Where-Object { $_ }).Count)"
    if (@($log2 | Where-Object { $_ }).Count -ne 0) { throw "tenant 2 sees the log of tenant 1" }
    $stock = Invoke-Sql "SELECT quantity FROM products WHERE id = '$id'"
    Write-Host "Stock of the Widget in the database: $stock"
    if ("$stock" -ne "55") { throw "the stock was changed" }

}
finally {
    docker compose down -v
}
