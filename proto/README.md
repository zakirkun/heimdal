# Heimdal Proto

Protocol Buffers definitions for Heimdal events, alerts, rules, and gRPC services.

## Generate stubs

```bash
buf generate
```

Go stubs land in `proto/gen/go/`, TypeScript stubs in `packages/api-types/src/gen/`.

## Modules

- `heimdal/v1/common.proto` — shared types (Severity, Geo, User, Host, etc.)
- `heimdal/v1/event.proto` — Heimdal Common Schema (HCS) event record
- `heimdal/v1/alert.proto` — alert + lifecycle
- `heimdal/v1/rule.proto` — detection rule wire type
- `heimdal/v1/ingest.proto` — external ingestion gRPC service

## Versioning

- Breaking changes → bump package version (`heimdal.v2`).
- Additive changes → within `v1`, safe via field numbers.
- Run `buf breaking --against '.git#branch=main'` in CI.
