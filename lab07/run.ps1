$ErrorActionPreference = "Stop"
Set-Location $PSScriptRoot
. "$PSScriptRoot/../lab.ps1"
Reset-Lab
$app = "./bin/catalog-app.exe"

function Invoke-App {
    & $app @args
    if ($LASTEXITCODE -ne 0) { throw "catalog-app $($args[0]) ended with exit code $LASTEXITCODE" }
}

$tenant1 = "00000000-0000-0000-0000-000000000001"
$tenant2 = "00000000-0000-0000-0000-000000000002"

function Invoke-Sql([string]$sql) {
    $result = docker compose exec -T catalog_db psql -v ON_ERROR_STOP=1 -U user -d catalog_db -qtAc $sql
    if ($LASTEXITCODE -ne 0) { throw "SQL failed: $sql" }
    $result
}

try {
    ./build.ps1
    if ($LASTEXITCODE -ne 0) { throw "build failed" }
    docker compose up -d --wait
    if ($LASTEXITCODE -ne 0) { throw "database did not start" }

    $env:TENANT_ID = $tenant1
    Write-Host "--- 1. Add three movies with different metadata"
    $added = Invoke-App add "Inception" 2010 '{"resolution": "4K", "audio": ["Dolby Atmos", "5.1"], "genre": ["Sci-Fi", "Action"]}'
    $added
    if ("$added" -notmatch "ID: ([0-9a-f-]{36})") { throw "no ID in the output" }
    $inception = $Matches[1]
    Invoke-App add "The Matrix" 1999 '{"resolution": "1080p", "audio": ["5.1"], "genre": ["Sci-Fi", "Action"], "restored": true}'
    Invoke-App add "Interstellar" 2014 '{"resolution": "IMAX", "audio": ["DTS:X"], "genre": ["Sci-Fi", "Drama"]}'

    Write-Host "--- 2. Search by title"
    Invoke-App search "Matrix"

    Write-Host "--- 3. Search by metadata: an array element"
    Invoke-App search-meta '{"genre": ["Drama"]}'

    Write-Host "--- 4. Merge a new field into the metadata of Inception"
    Invoke-App update-meta $inception '{"rating": 8.8}'
    $found = Invoke-App search-meta '{"rating": 8.8}'
    $found
    if (-not ($found -match "Movies found: 1$")) { throw "the update did not arrive" }

    Write-Host "--- 5. The second tenant cannot see or change the movies of the first"
    $env:TENANT_ID = $tenant2
    $found = Invoke-App search "Inception"
    $found
    if (-not ($found -match "Movies found: 0$")) { throw "tenant 2 sees movies of tenant 1" }
    $refused = & $app update-meta $inception '{"rating": 1}' 2>&1
    if ($LASTEXITCODE -ne 1 -or "$refused" -notmatch "movie not found") { throw "tenant 2 could update: $refused" }
    Write-Host "Update of Inception by tenant 2: $refused"
    Invoke-App add "Inception" 2010 '{"resolution": "8K"}'
    Invoke-App search "Inception"

    Write-Host "--- 6. Is the GIN index used? 20000 more movies for tenant 1"
    Invoke-Sql "INSERT INTO movies (tenant_id, title, release_year, metadata)
        SELECT '$tenant1', 'Movie ' || n, 1950 + n % 70, jsonb_build_object('resolution', '720p', 'number', n)
        FROM generate_series(1, 20000) AS n"
    Invoke-Sql "VACUUM ANALYZE movies"
    $env:TENANT_ID = $tenant1
    Write-Host "Plan for catalog_app_user (row-level security applies):"
    $userPlan = Invoke-App explain-meta '{"resolution": "4K"}'
    $userPlan
    Write-Host "Plan for the table owner (no row-level security):"
    $ownerPlan = Invoke-Sql "EXPLAIN (COSTS OFF) SELECT title FROM movies WHERE metadata @> '{""resolution"": ""4K""}'"
    $ownerPlan
    if (-not ($ownerPlan -match "idx_movies_metadata")) { throw "the owner's query did not use the GIN index" }
    if ($userPlan -match "idx_movies_metadata") { throw "unexpected: the application user's query used the GIN index" }
    $leakproof = Invoke-Sql "SELECT proleakproof FROM pg_proc WHERE proname = 'jsonb_contains'"
    Write-Host "Is the function behind @> marked LEAKPROOF? $leakproof"

}
finally {
    docker compose down -v
}
