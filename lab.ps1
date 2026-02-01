#Requires -Version 7
# Functions that all labs use. Each run.ps1 and clean.ps1 loads this file.

function Assert-Docker {
    docker info --format "{{.ID}}" 2>&1 | Out-Null
    if ($LASTEXITCODE -ne 0) { throw "Docker does not answer. Start Docker Desktop and try again." }
}

# Removes what an earlier run left in the folder of the lab: programs that still run, containers and their data.
function Remove-LabRest {
    Assert-Docker
    $bin = Join-Path $PWD "bin" ""
    Get-Process | Where-Object { $_.Path -and $_.Path.StartsWith($bin, "OrdinalIgnoreCase") } | ForEach-Object {
        Stop-Process -Id $_.Id -Force
        $null = $_.WaitForExit(5000)
    }
    $out = docker compose --progress quiet down -v --remove-orphans 2>&1
    if ($LASTEXITCODE -ne 0) { throw "docker compose down failed: $out" }
}

# Prepares a run: nothing is left from the last one, and the ports of the lab are free.
function Reset-Lab {
    Remove-LabRest
    $properties = [Net.NetworkInformation.IPGlobalProperties]::GetIPGlobalProperties()
    $services = (docker compose config --format json | ConvertFrom-Json).services.PSObject.Properties.Value
    foreach ($port in $services.ports.published) {
        # A port of the last lab can need a moment until it is free.
        for ($i = 0; $i -lt 15 -and $properties.GetActiveTcpListeners().Port -contains $port; $i++) { Start-Sleep -Milliseconds 200 }
        if ($properties.GetActiveTcpListeners().Port -contains $port) {
            throw "Port $port is in use, for example by a PostgreSQL server on this computer or by another lab. Stop it and try again."
        }
    }
    Write-Host "Building the program and starting the database. The first run downloads the images and the Go modules."
}
