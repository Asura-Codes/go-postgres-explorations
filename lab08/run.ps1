$ErrorActionPreference = "Stop"
Set-Location $PSScriptRoot
. "$PSScriptRoot/../lab.ps1"
Reset-Lab
$app = "./bin/knowledge-app.exe"

function Invoke-App {
    & $app @args
    if ($LASTEXITCODE -ne 0) { throw "knowledge-app $($args[0]) ended with exit code $LASTEXITCODE" }
}

$tenantA = "a0a0a0a0-a0a0-a0a0-a0a0-a0a0a0a0a0a0"
$tenantB = "b0b0b0b0-b0b0-b0b0-b0b0-b0b0b0b0b0b0"

function Add-Document([string]$title, [string]$language, [string]$content) {
    $out = Invoke-App index $title $language $content
    Write-Host "$title ($language): $out"
    if ("$out" -notmatch "ID: ([0-9a-f-]{36})") { throw "no ID in the output" }
    $Matches[1]
}
# psql as the restricted user, with the tenant already set for the session
function Invoke-AsTenant([string]$tenant, [string]$sql) {
    docker compose exec -T -e PGPASSWORD=knowledge_app_password -e "PGOPTIONS=-c app.current_tenant=$tenant" knowledge_db `
        psql -v ON_ERROR_STOP=1 -h 127.0.0.1 -U knowledge_app_user -d knowledge_db -qtAc $sql 2>&1
}
# Runs a search and checks the number of results
function Test-Search([int]$expected) {
    $out = Invoke-App @args
    $out | Write-Host
    if (-not ($out -contains "Results: $expected")) { throw "expected $expected results from: $args" }
}

try {
    ./build.ps1
    if ($LASTEXITCODE -ne 0) { throw "build failed" }
    docker compose up -d --wait
    if ($LASTEXITCODE -ne 0) { throw "database did not start" }

    Write-Host "--- 1. Each tenant stores two documents"
    $env:TENANT_ID = $tenantA
    $null = Add-Document "Go Concurrency" "english" "Go provides goroutines and channels for safe concurrent programming."
    $docA = Add-Document "PostgreSQL Performance" "english" "GIN indexes help full-text search in PostgreSQL."
    $env:TENANT_ID = $tenantB
    $null = Add-Document "SQL Features" "english" "Window functions and CTEs are useful SQL features."
    $docB = Add-Document "Spanish Concurrency" "spanish" "La concurrencia en Go se maneja con goroutines y canales."

    Write-Host "--- 2. Word forms: tenant A searches for 'index', the text says 'indexes'"
    $env:TENANT_ID = $tenantA
    Test-Search 1 search "index" "english"

    Write-Host "--- 3. Tenant B searches for 'goroutine' in english, then in spanish"
    $env:TENANT_ID = $tenantB
    Test-Search 0 search "goroutine" "english"
    Test-Search 1 search "goroutines" "spanish"

    Write-Host "--- 4. Tenant A searches titles with two typing errors: 'Postgre Preformance'"
    $env:TENANT_ID = $tenantA
    Test-Search 1 fuzzy "Postgre Preformance"

    Write-Host "--- 5. Tenant B makes the same search"
    $env:TENANT_ID = $tenantB
    Test-Search 0 fuzzy "Postgre Preformance"

    Write-Host "--- 6. Tenant A reads its own document, then tries one of tenant B"
    $env:TENANT_ID = $tenantA
    Invoke-App get $docA | Select-String "^Title" | ForEach-Object Line
    $refused = & $app get $docB 2>&1
    if ($LASTEXITCODE -ne 1 -or "$refused" -notmatch "document not found") { throw "tenant A read a document of tenant B: $refused" }
    Write-Host "$refused"

    Write-Host "--- 7. Tenant B tries to change documents of tenant A"
    $changed = Invoke-AsTenant $tenantB "WITH u AS (UPDATE documents SET title = 'x' WHERE tenant_id = '$tenantA' RETURNING 1) SELECT count(*) FROM u"
    Write-Host "Rows changed: $changed"
    if ("$changed" -ne "0") { throw "tenant B changed rows" }
    $insert = Invoke-AsTenant $tenantB "INSERT INTO documents (tenant_id, title, content) VALUES ('$tenantA', 'x', 'x')"
    if ($LASTEXITCODE -eq 0 -or -not ("$insert" -match "row-level security")) { throw "insert for another tenant was not refused: $insert" }
    Write-Host "Insert for tenant A: refused by row-level security"

}
finally {
    docker compose down -v
}
