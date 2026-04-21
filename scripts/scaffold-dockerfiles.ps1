# Generates Dockerfiles for all engine-* services following the multi-stage
# pattern from engine-api.
$services = @(
    @{ Name = "engine-ingestor";  MainPort = 5514; MetricsPort = 9101 },
    @{ Name = "engine-parser";    MainPort = 0;    MetricsPort = 9102 },
    @{ Name = "engine-enricher";  MainPort = 0;    MetricsPort = 9103 },
    @{ Name = "engine-correlator"; MainPort = 0;   MetricsPort = 9104 },
    @{ Name = "engine-anomaly";   MainPort = 0;    MetricsPort = 9105 },
    @{ Name = "engine-ti";        MainPort = 0;    MetricsPort = 9106 },
    @{ Name = "engine-soar";      MainPort = 0;    MetricsPort = 9107 },
    @{ Name = "engine-notifier";  MainPort = 0;    MetricsPort = 9108 },
    @{ Name = "engine-honeypot";  MainPort = 0;    MetricsPort = 9109 },
    @{ Name = "engine-canary";    MainPort = 0;    MetricsPort = 9110 },
    @{ Name = "engine-retro";     MainPort = 0;    MetricsPort = 9111 },
    @{ Name = "engine-assistant"; MainPort = 0;    MetricsPort = 9112 },
    @{ Name = "engine-scheduler"; MainPort = 0;    MetricsPort = 9113 }
)

$dockerfileTmpl = @'
# syntax=docker/dockerfile:1.9
ARG GO_VERSION=1.22

FROM golang:${GO_VERSION}-alpine AS builder
RUN apk add --no-cache git ca-certificates
WORKDIR /workspace

COPY go.work go.work
COPY internal/ internal/
COPY apps/{NAME}/ apps/{NAME}/

WORKDIR /workspace/apps/{NAME}
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/{NAME} ./cmd/server

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=builder /out/{NAME} /usr/local/bin/{NAME}
EXPOSE {EXPOSES}
USER nonroot:nonroot
ENTRYPOINT ["/usr/local/bin/{NAME}"]
'@

foreach ($svc in $services) {
    $name = $svc.Name
    $metrics = $svc.MetricsPort
    $main = $svc.MainPort

    if ($main -gt 0) {
        $exposes = "$main $metrics"
    } else {
        $exposes = "$metrics"
    }

    $content = $dockerfileTmpl.Replace("{NAME}", $name).Replace("{EXPOSES}", $exposes)
    Set-Content -Path "apps/$name/Dockerfile" -Value $content -NoNewline
    Write-Host "  dockerfile for $name"
}

Write-Host ""
Write-Host "Scaffolded $($services.Count) Dockerfiles."
