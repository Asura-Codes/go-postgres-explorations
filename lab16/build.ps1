$ErrorActionPreference = "Stop"
Push-Location $PSScriptRoot
try {
    go build -o bin/app.exe ./cmd/app
    if ($LASTEXITCODE -ne 0) { throw "go build failed" }
}
finally { Pop-Location }
