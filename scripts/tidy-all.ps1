# Runs `go mod tidy` across all modules in the workspace.
$ErrorActionPreference = "Stop"

$modules = @(
    "internal/hcs",
    "internal/natsx",
    "internal/clickhousex",
    "internal/authz",
    "internal/rules",
    "internal/otelx",
    "internal/testutil",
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

$total = $modules.Count
$idx = 0
foreach ($m in $modules) {
    $idx++
    Write-Host "[$idx/$total] tidy $m"
    Push-Location $m
    try {
        & go mod tidy 2>&1 | Out-String | Write-Host
        if ($LASTEXITCODE -ne 0) {
            Write-Host "  FAILED"
        }
    } finally {
        Pop-Location
    }
}
