$ErrorActionPreference = "Stop"
Push-Location $PSScriptRoot
. "$PSScriptRoot/../lab.ps1"
Reset-Lab
$workers = @()

function Sql($query) {
    $result = docker exec lab19_db psql -U postgres -d coordination -v ON_ERROR_STOP=1 -tAc $query
    if ($LASTEXITCODE -ne 0) { throw "query failed: $query" }
    $result
}

function Start-Worker($id, $jobs, $work) {
    $p = Start-Process -FilePath "$PSScriptRoot/bin/worker.exe" -ArgumentList "-id $id -jobs $jobs -work $work" `
        -RedirectStandardOutput "bin/worker$id.log" -RedirectStandardError "bin/worker$id.err" -PassThru -NoNewWindow
    $null = $p.Handle  # keeps the exit code readable after the process has ended
    $script:workers += $p
    $p
}

function Wait-Worker($p, $id) {
    if (-not $p.WaitForExit(30000)) { throw "worker $id did not end" }
    Get-Content "bin/worker$id.log", "bin/worker$id.err"
    if ($p.ExitCode -ne 0) { throw "worker $id failed" }
}

# Polls until the query returns the expected value.
function Wait-Sql($query, $expected) {
    foreach ($i in 1..50) {
        if ((Sql $query) -eq $expected) { return }
        Start-Sleep -Milliseconds 200
    }
    throw "timeout: $query"
}

$locks = "SELECT count(*) FROM pg_locks WHERE locktype = 'advisory' AND granted"

try {
    ./build.ps1
    docker compose up -d --wait
    if ($LASTEXITCODE -ne 0) { throw "docker compose up failed" }

    Write-Host "--- 1. Three workers, 3 jobs each, one lock"
    $three = foreach ($id in 1..3) { Start-Worker $id 3 "300ms" }
    foreach ($id in 1..3) { Wait-Worker $three[$id - 1] $id }

    Write-Host "--- 2. Check the times in the database"
    Write-Host "order of the jobs by worker: $(Sql "SELECT string_agg(worker::text, ' ' ORDER BY started_at) FROM job_runs")"
    $count = Sql "SELECT count(*) FROM job_runs WHERE finished_at IS NOT NULL"
    $overlaps = Sql @"
SELECT count(*) FROM job_runs a JOIN job_runs b ON a.id < b.id
WHERE tstzrange(a.started_at, a.finished_at) && tstzrange(b.started_at, b.finished_at)
"@
    Write-Host "finished jobs: $count, pairs of jobs that overlap in time: $overlaps"
    if ($count -ne "9" -or $overlaps -ne "0") { throw "expected 9 jobs and no overlap" }

    Write-Host "--- 3. Stop a worker by force while it holds the lock"
    $holder = Start-Worker 4 1 "60s"
    Wait-Sql "SELECT count(*) FROM job_runs WHERE worker = 4" "1"
    $next = Start-Worker 5 1 "300ms"
    Start-Sleep -Seconds 1
    $waiting = Sql "SELECT count(*) FROM job_runs WHERE worker = 5"
    Write-Host "locks held: $(Sql $locks), jobs of worker 5 while worker 4 holds the lock: $waiting"
    if ($waiting -ne "0") { throw "worker 5 did not wait" }

    Stop-Process -Id $holder.Id -Force
    Write-Host "worker 4 stopped"
    Wait-Worker $next 5
    $left = Sql $locks
    $half = Sql "SELECT string_agg(worker::text, ' ') FROM job_runs WHERE finished_at IS NULL"
    Write-Host "locks held: $left, jobs without an end time: worker $half"
    if ($left -ne "0" -or $half -ne "4") { throw "expected no lock and one unfinished job of worker 4" }
}
finally {
    foreach ($p in $workers) {
        if (-not $p.HasExited) { Stop-Process -Id $p.Id -Force; $null = $p.WaitForExit(5000) }
    }
    docker compose down -v
    Pop-Location
}
