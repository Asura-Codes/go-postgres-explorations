$ErrorActionPreference = "Stop"
Push-Location $PSScriptRoot
try {
    go build -o bin/healthcheck.exe ./cmd/healthcheck
    if ($LASTEXITCODE -ne 0) { throw "go build failed" }
}
finally { Pop-Location }
