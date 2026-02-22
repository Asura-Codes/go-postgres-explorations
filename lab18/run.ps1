$ErrorActionPreference = "Stop"
Push-Location $PSScriptRoot
. "$PSScriptRoot/../lab.ps1"
Reset-Lab
try {
    ./build.ps1
    docker compose up -d --wait
    if ($LASTEXITCODE -ne 0) { throw "docker compose up failed" }
    ./bin/app.exe
    if ($LASTEXITCODE -ne 0) { throw "the program failed" }
}
finally {
    docker compose down -v
    Pop-Location
}
