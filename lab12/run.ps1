$ErrorActionPreference = "Stop"
$PSNativeCommandUseErrorActionPreference = $false
Set-Location $PSScriptRoot
. "$PSScriptRoot/../lab.ps1"
Reset-Lab

$A = "aaaa1111-bbbb-2222-cccc-3333dddd4444"
$B = "bbbb1111-bbbb-2222-cccc-3333dddd4444"
$HERE = @("-lat", "40.790000", "-lon", "-73.970000") # the search point, next to Central Park

function App($arguments) {
    ./bin/app.exe @arguments
    if ($LASTEXITCODE -ne 0) { throw "app $($arguments[0]) failed" }
}
function Search($tenant, $radius, $names) {
    $out = ./bin/app.exe find -tenant $tenant @HERE -radius $radius
    if ($LASTEXITCODE -ne 0) { throw "search failed" }
    $out | ForEach-Object { Write-Host $_ }
    $found = ($out | Select-String '^- (.+):' | ForEach-Object { $_.Matches[0].Groups[1].Value }) -join ", "
    if ($found -ne $names) { throw "search: found '$found', expected '$names'" }
}
function Plan($superuser) {
    if ($superuser) { $env:DATABASE_URL = "postgres://postgres:postgres@localhost:5432/postgres?sslmode=disable" }
    try {
        $out = ./bin/app.exe find -tenant $A @HERE -radius 2000 -explain
        if ($LASTEXITCODE -ne 0) { throw "explain failed" }
    }
    finally { $env:DATABASE_URL = $null }
    $out | ForEach-Object { Write-Host $_ }
    return "$out"
}

try {
    ./build.ps1
    docker compose up -d --wait
    if ($LASTEXITCODE -ne 0) { throw "database did not start" }

    Write-Host "--- 1. Register couriers in New York (three of tenant A, one of tenant B)"
    # Empire State Building, about 4.8 km from the search point
    App @("register", "-tenant", $A, "-name", "Courier C", "-lat", "40.748817", "-lon", "-73.985428")
    # Times Square, about 3.7 km from the search point
    App @("register", "-tenant", $A, "-name", "Courier B", "-lat", "40.758896", "-lon", "-73.985130")
    # Central Park, about 0.6 km from the search point
    App @("register", "-tenant", $A, "-name", "Courier A", "-lat", "40.785091", "-lon", "-73.968285")
    App @("register", "-tenant", $B, "-name", "Courier D", "-lat", "40.790500", "-lon", "-73.970500")

    Write-Host "--- 2. Tenant A searches within 2000 m"
    Search $A 2000 "Courier A"
    Write-Host "--- 3. Tenant A searches within 5000 m, nearest first"
    Search $A 5000 "Courier A, Courier B, Courier C"
    Write-Host "--- 4. Tenant B searches the same area and sees only its own courier"
    Search $B 5000 "Courier D"

    Write-Host "--- 5. As the app user, tenant B tries to change and add rows of tenant A"
    $sql = "SET app.current_tenant = '$B'; UPDATE couriers SET status = 'off' WHERE tenant_id = '$A'; " +
        "INSERT INTO couriers (tenant_id, name, current_location) VALUES ('$A', 'x', 'POINT(0 0)');"
    $out = $sql | docker compose exec -T postgres psql -U logistics_app_user -d postgres -tA 2>&1
    $out | ForEach-Object { Write-Host "$_" }
    foreach ($want in "UPDATE 0", "violates row-level security") {
        if (-not ("$out" -match $want)) { throw "tenant isolation: missing '$want'" }
    }

    Write-Host "--- 6. Add 20000 couriers far away, so that an index is worth using"
    $sql = "INSERT INTO couriers (tenant_id, name, current_location) SELECT '$A', 'far ' || i, " +
        "ST_SetSRID(ST_MakePoint(10 + random(), 50 + random()), 4326) FROM generate_series(1, 20000) i; " +
        "ANALYZE couriers;"
    $sql | docker compose exec -T postgres psql -U postgres -v ON_ERROR_STOP=1 -q
    if ($LASTEXITCODE -ne 0) { throw "bulk insert failed" }
    Search $A 5000 "Courier A, Courier B, Courier C"

    Write-Host "--- 7. Plan of the search for the superuser (row-level security does not apply)"
    $plan = Plan $true
    if ($plan -notmatch "idx_couriers_location") { throw "the GiST index is not used" }

    Write-Host "--- 8. Plan of the same search for the app user (row-level security applies)"
    $plan = Plan $false
    if ($plan -match "idx_couriers_location") { throw "unexpected: the app user uses the GiST index" }
}
finally {
    docker compose down -v
}
