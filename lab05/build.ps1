$ErrorActionPreference = "Stop"
Set-Location $PSScriptRoot

go build -o bin/ticketing-app.exe ./cmd/app
if ($LASTEXITCODE -ne 0) { exit 1 }
