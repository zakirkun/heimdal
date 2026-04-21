# syntax=docker/dockerfile:1.9
ARG GO_VERSION=1.22

FROM golang:${GO_VERSION}-alpine AS builder
RUN apk add --no-cache git ca-certificates
WORKDIR /workspace

COPY go.work go.work
COPY internal/ internal/
COPY apps/engine-assistant/ apps/engine-assistant/

WORKDIR /workspace/apps/engine-assistant
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/engine-assistant ./cmd/server

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=builder /out/engine-assistant /usr/local/bin/engine-assistant
EXPOSE 9112
USER nonroot:nonroot
ENTRYPOINT ["/usr/local/bin/engine-assistant"]