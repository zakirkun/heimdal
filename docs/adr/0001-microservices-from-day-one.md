# ADR-0001: Microservices architecture from day one

- Status: accepted
- Date: 2026-04-21
- Deciders: Heimdal core team

## Context

Heimdal needs to scale horizontally along multiple independent axes:

- Ingestion throughput (can spike 10-100x during incidents).
- Rule evaluation CPU load (grows with rule count).
- Storage and query on ClickHouse (different scale from application state).
- Long-running listeners (honeypots, canary callbacks) whose lifecycle
  must not restart core alerting paths.

A monolith would simplify early development but create coupling that is
hard to unwind once the product has real users. SIEMs tend to grow
features that fan out into many specialized workers anyway.

## Decision

We split the engine into independent Go microservices from day one,
communicating primarily over NATS JetStream. Services:

- `engine-ingestor`, `engine-parser`, `engine-enricher`
- `engine-correlator`, `engine-anomaly`
- `engine-ti`, `engine-soar`, `engine-notifier`
- `engine-honeypot`, `engine-canary`
- `engine-retro`, `engine-assistant`, `engine-scheduler`
- `engine-api` (BFF)

To keep cognitive load manageable we:

- Share code via `internal/*` modules (`hcs`, `natsx`, `otelx`, ...).
- Provide a standard service template (`apps/engine-*`) so every new
  service starts with identical config/logging/metrics scaffolding.
- Run the full stack in a single `docker compose up` for dev.

## Consequences

- Ops complexity is higher than a monolith: 14 services, 14 Dockerfiles,
  14 Deployments. Mitigated by the Helm chart and the service template.
- Debugging cross-service flows requires distributed tracing from the
  start, hence the OTEL bootstrap is in the template.
- We gain independent scaling, deployment, and blast-radius containment
  immediately.
- Replacing a component (e.g., swapping the correlator for a new engine)
  becomes a contract change rather than a rewrite.

## Alternatives considered

- **Modular monolith** with internal module boundaries. Rejected:
  history shows teams rarely keep the boundaries clean, and the SIEM
  domain naturally decomposes into specialized workers.
- **Hybrid** (core monolith + sidecar agents). A reasonable middle
  ground, but we prefer the clarity of fully separated services given
  that the core will host long-running listeners regardless.
