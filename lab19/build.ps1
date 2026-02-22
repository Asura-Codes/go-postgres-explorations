$ErrorActionPreference = "Stop"
Push-Location $PSScriptRoot
try {
    go build -o bin/worker.exe ./cmd/worker
    if ($LASTEXITCODE -ne 0) { throw "go build failed" }
}
finally { Pop-Location }
