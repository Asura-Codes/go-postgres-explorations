$ErrorActionPreference = "Stop"
Push-Location $PSScriptRoot
. "$PSScriptRoot/../lab.ps1"
Reset-Lab

# Returns the status of one booking, read directly from the database of the service.
function Get-Status($container, $database, $table, $column, $value) {
    $status = docker exec $container psql -U admin -d $database -tAc "SELECT status FROM $table WHERE $column = '$value'"
    if ($LASTEXITCODE -ne 0) { throw "query on $container failed" }
    if ($status) { $status } else { "no booking" }
}

function Test-Trip($flight, $hotel, $car, $expected) {
    $found = @(
        Get-Status lab17_flight flight_service flight_bookings flight_code $flight
        Get-Status lab17_hotel hotel_service hotel_bookings hotel_name $hotel
        Get-Status lab17_car car_service car_bookings car_model $car
    )
    Write-Host "flight $($found[0]), hotel $($found[1]), car $($found[2])"
    if (($found -join ",") -ne $expected) { throw "expected $expected" }
}

try {
    ./build.ps1
    docker compose up -d --wait
    if ($LASTEXITCODE -ne 0) { throw "docker compose up failed" }

    Write-Host "--- 1. Book a trip: flight, hotel, car"
    ./bin/app.exe book-trip --flight NYC-LON --hotel Hilton --car Tesla
    if ($LASTEXITCODE -ne 0) { throw "the trip was not booked" }
    Test-Trip NYC-LON Hilton Tesla "CONFIRMED,CONFIRMED,CONFIRMED"

    Write-Host "--- 2. The car service rejects the booking"
    ./bin/app.exe book-trip --flight LAX-JFK --hotel Marriott --car sold-out
    # Exit code 2 means: the trip failed and all earlier bookings are cancelled.
    if ($LASTEXITCODE -ne 2) { throw "expected exit code 2, got $LASTEXITCODE" }
    Write-Host "exit code $LASTEXITCODE"
    Test-Trip LAX-JFK Marriott sold-out "CANCELLED,CANCELLED,no booking"

    Write-Host "--- 3. Sagas stored by the orchestrator"
    ./bin/app.exe list-sagas
    if ($LASTEXITCODE -ne 0) { throw "list-sagas failed" }
}
finally {
    docker compose down -v
    Pop-Location
}
