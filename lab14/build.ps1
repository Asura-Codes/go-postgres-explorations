$ErrorActionPreference = "Stop"
Set-Location $PSScriptRoot

go build -o bin/app.exe ./cmd/app
if ($LASTEXITCODE -ne 0) { throw "build failed" }
