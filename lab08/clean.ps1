$ErrorActionPreference = "Stop"
Push-Location $PSScriptRoot
. "$PSScriptRoot/../lab.ps1"
try {
    Remove-LabRest
    if (Test-Path bin) { Remove-Item bin -Recurse -Force }
}
finally { Pop-Location }
