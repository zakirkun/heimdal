# syntax=docker/dockerfile:1.9
ARG GO_VERSION=1.22

FROM golang:${GO_VERSION}-alpine AS builder
RUN apk add --no-cache git ca-certificates
WORKDIR /workspace

COPY go.work go.work
COPY internal/ internal/
COPY apps/engine-correlator/ apps/engine-correlator/

WORKDIR /workspace/apps/engine-correlator
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/engine-correlator ./cmd/server

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=builder /out/engine-correlator /usr/local/bin/engine-correlator
EXPOSE 9104
USER nonroot:nonroot
ENTRYPOINT ["/usr/local/bin/engine-correlator"]