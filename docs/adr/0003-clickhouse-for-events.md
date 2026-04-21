# ADR-0003: ClickHouse for event and alert storage

- Status: accepted
- Date: 2026-04-21
- Deciders: Heimdal core team

## Context

Heimdal stores three kinds of data:

1. Events (HCS records). High write rate, high cardinality,
   time-series, often scanned for retro hunts.
2. Alerts. Lower volume, mutable state (status, assignee), lifecycle.
3. Application metadata (tenants, rules, playbooks, users). Strongly
   consistent, relational.

(1) and (2) share time-series characteristics; (3) is classic OLTP.

## Decision

- **ClickHouse** for events, alerts, MITRE heatmap materialized views,
  feature store, and retro hunt index.
- **PostgreSQL** for metadata, users, Casbin policy, parsers, playbooks,
  TI indicator canonical storage, audit log.
- **Redis** for hot caches (TI lookup, correlator state, rate-limit,
  suppression TTLs).

Rationale for ClickHouse over alternatives:

- Exceptional compression (6-12x on HCS-shaped data with ZSTD).
- MergeTree + partitions + TTL mean retention is a column config, not
  an ops problem.
- Materialized views and projections give us MITRE heatmap at
  sub-second scan times without separate aggregation services.
- Free, embeddable (ClickHouse Keeper built-in), battle-tested in
  SIEM-scale deployments (Uber, Cloudflare, Zerodha, many others).

## Consequences

- Alerts table uses `ReplacingMergeTree(updated_at)`; duplicates are
  merged in background. Readers should use `FINAL` or explicit
  `ORDER BY ... LIMIT 1` patterns.
- Schema migrations need discipline: adding a nullable column is free,
  changing types or partitioning is a dump-and-reload.
- Writers batch inserts (async_insert enabled) to avoid small-part
  storms.

## Alternatives considered

- **Elastic/OpenSearch**: stronger text search, vastly higher resource
  footprint and license uncertainty.
- **VictoriaLogs**: efficient and easy, but query language is less
  familiar and MV support is limited.
- **Parquet + DuckDB**: interesting for offline analytics but not a
  serving engine.
