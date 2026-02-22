$ErrorActionPreference = "Stop"
$PSNativeCommandUseErrorActionPreference = $false
Set-Location $PSScriptRoot
. "$PSScriptRoot/../lab.ps1"
Reset-Lab

try {
    ./build.ps1
    docker compose up -d --wait
    if ($LASTEXITCODE -ne 0) { throw "databases did not start" }

    ./bin/app.exe
    if ($LASTEXITCODE -ne 0) { throw "app failed" }
}
finally {
    docker compose down -v
}
