# ADR-0002: NATS JetStream as the primary event bus

- Status: accepted
- Date: 2026-04-21
- Deciders: Heimdal core team

## Context

The Heimdal pipeline passes every event through at least three hops
(ingestor -> parser -> enricher -> correlator), with branching to anomaly
detection, retro replay, and dead-letter handling. We need:

- Durable, replayable streams (for retro hunt and rule backtesting).
- Work-queue semantics (SOAR actions must be processed once).
- Pub/sub for fan-out (alerts go to notifier, UI stream, analytics MV).
- Low operational footprint for self-hosted SME deployments.

## Decision

Use **NATS JetStream** as the primary event bus and work queue.

- Single binary, embedded HA mode (3-node clustering when needed).
- Streams: `HEIMDAL_EVENTS`, `HEIMDAL_ALERTS`, `HEIMDAL_ACTIONS`.
- Subject hierarchy: `events.<stage>.<tenant>.<dataset>` enables
  tenant-scoped consumers without per-tenant stream explosion.
- JetStream key-value bucket for ephemeral correlator state we don't
  want in Redis (e.g., stream replay offsets).

We still model the interface as `pkg natsx` so the backend can be
swapped later if the project grows beyond NATS's sweet spot.

## Consequences

- Significantly lower memory/CPU than Kafka for small/medium deployments.
- Native stream replay supports Retro Hunt and rule regression tests.
- Ecosystem is smaller than Kafka's. If we ever need Kafka Connect-style
  connectors, we add `engine-ingestor` handlers rather than depending on
  the ecosystem.
- Consumer groups translate to durable pull consumers in JetStream.

## Alternatives considered

- **Apache Kafka / Redpanda**: stronger ecosystem (Connect, ksqlDB),
  heavy operational cost and resource footprint. Revisit if throughput
  exceeds ~200k EPS single-cluster.
- **Redis Streams**: simple but limited durability/replay semantics.
- **In-process Go channels**: considered for early MVP; rejected because
  we'd have to reintroduce durability/replay later anyway.
