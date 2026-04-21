# syntax=docker/dockerfile:1.9
ARG GO_VERSION=1.22

FROM golang:${GO_VERSION}-alpine AS builder
RUN apk add --no-cache git ca-certificates
WORKDIR /workspace

COPY go.work go.work
COPY internal/ internal/
COPY apps/engine-notifier/ apps/engine-notifier/

WORKDIR /workspace/apps/engine-notifier
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/engine-notifier ./cmd/server

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=builder /out/engine-notifier /usr/local/bin/engine-notifier
EXPOSE 9108
USER nonroot:nonroot
ENTRYPOINT ["/usr/local/bin/engine-notifier"]