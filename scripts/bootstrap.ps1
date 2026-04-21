# Heimdal bootstrap: installs all JS deps and syncs Go workspace.
# Usage:  powershell -ExecutionPolicy Bypass -File scripts/bootstrap.ps1

$ErrorActionPreference = "Stop"

Write-Host "==> Checking prerequisites"
$missing = @()
foreach ($tool in @("bun","go","docker","git")) {
    if (-not (Get-Command $tool -ErrorAction SilentlyContinue)) {
        $missing += $tool
    }
}
if ($missing.Count -gt 0) {
    Write-Error "Missing required tools: $($missing -join ', ')"
    exit 1
}

Write-Host "==> bun install"
bun install

Write-Host "==> go work sync"
go work sync

Write-Host "==> Initial go mod tidy across services"
$modules = Get-ChildItem -Path apps,internal -Recurse -Filter go.mod | Select-Object -ExpandProperty DirectoryName
foreach ($m in $modules) {
    Write-Host "    tidy $m"
    Push-Location $m
    go mod tidy 2>&1 | Out-Null
    Pop-Location
}

# Copy .env.example to .env if missing.
$envFile = "deploy/compose/.env"
if (-not (Test-Path $envFile)) {
    Copy-Item "deploy/compose/.env.example" $envFile
    Write-Host "==> Created $envFile from example"
}

Write-Host ""
Write-Host "Bootstrap complete."
Write-Host "Next steps:"
Write-Host "  bun run infra:up          # start Docker stack"
Write-Host "  bun run scripts/health-check.ts   # verify services"
