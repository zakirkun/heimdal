$services = @(
    "apps/engine-api",
    "apps/engine-ingestor",
    "apps/engine-parser",
    "apps/engine-enricher",
    "apps/engine-correlator",
    "apps/engine-anomaly",
    "apps/engine-ti",
    "apps/engine-soar",
    "apps/engine-notifier",
    "apps/engine-honeypot",
    "apps/engine-canary",
    "apps/engine-retro",
    "apps/engine-assistant",
    "apps/engine-scheduler"
)

$fail = @()
foreach ($s in $services) {
    Write-Host "build $s"
    Push-Location $s
    & go build ./... 2>&1 | Out-String | Write-Host
    if ($LASTEXITCODE -ne 0) { $fail += $s }
    Pop-Location
}
Write-Host ""
if ($fail.Count -gt 0) {
    Write-Host ("FAIL: " + ($fail -join ', '))
    exit 1
}
Write-Host "All $($services.Count) services built successfully."
