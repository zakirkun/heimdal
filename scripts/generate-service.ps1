# generate-service.ps1 — scaffolds a new Go microservice skeleton under apps/.
#
# Usage: .\scripts\generate-service.ps1 -Name engine-example -Purpose "Short description"
param(
    [Parameter(Mandatory=$true)][string]$Name,
    [string]$Purpose = "Heimdal service"
)

$root = Join-Path (Split-Path $PSScriptRoot -Parent) "apps\$Name"
if (Test-Path $root) {
    Write-Host "Service $Name already exists at $root"
    exit 0
}

New-Item -ItemType Directory -Force -Path "$root\cmd\server", "$root\internal\config" | Out-Null

$moduleName = "github.com/heimdal/heimdal/apps/$Name"

$goMod = @"
module $moduleName

go 1.22

require (
	github.com/caarlos0/env/v11 v11.3.1
	github.com/heimdal/heimdal/internal/hcs v0.0.0
	github.com/heimdal/heimdal/internal/natsx v0.0.0
	github.com/heimdal/heimdal/internal/otelx v0.0.0
	github.com/prometheus/client_golang v1.20.5
	github.com/rs/zerolog v1.33.0
)

replace (
	github.com/heimdal/heimdal/internal/hcs => ../../internal/hcs
	github.com/heimdal/heimdal/internal/natsx => ../../internal/natsx
	github.com/heimdal/heimdal/internal/otelx => ../../internal/otelx
)
"@

Set-Content -Path "$root\go.mod" -Value $goMod -Encoding UTF8
Write-Host "Created $Name scaffold at $root"
