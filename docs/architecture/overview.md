# Heimdal Architecture Overview

```
┌───────────────────────────────────────────────────────────────────┐
│                         DATA SOURCES                              │
│  Syslog │ Filebeat/Winlogbeat │ HTTP/JSON │ Kafka │ OTLP │ Honeypot│
└──────────────────────────────┬────────────────────────────────────┘
                               ▼
                  ┌────────────────────────┐
                  │  engine-ingestor       │
                  └────────────┬───────────┘
                               │ NATS: events.raw.*
                               ▼
                  ┌────────────────────────┐
                  │  engine-parser         │
                  └────────────┬───────────┘
                               │ NATS: events.normalized.*
              ┌────────────────┼───────────────────────┐
              ▼                ▼                       ▼
     ┌────────────────┐ ┌──────────────────┐  ┌──────────────────┐
     │  enricher      │ │  correlator      │  │  anomaly-ml      │
     │  TI + GeoIP    │ │  Sigma/YARA-L    │  │  IForest / AE    │
     └────────┬───────┘ └────────┬─────────┘  └────────┬─────────┘
              │                  │                     │
              └─────────────► NATS: alerts.* ◄─────────┘
                                      │
              ┌───────────────────────┼────────────────────────┐
              ▼                       ▼                        ▼
     ┌────────────────┐     ┌─────────────────┐       ┌──────────────┐
     │ notifier       │     │  soar-engine    │       │ retro-hunter │
     │ discord/tg/... │     │  playbooks      │       │ batch query  │
     └────────┬───────┘     └────────┬────────┘       └──────┬───────┘
              │                      │                       │
              ▼                      ▼                       ▼
        Channels              Firewall/AD/etc.           ClickHouse
                                      │
                                      ▼
              ┌─────────────────────────────────────────┐
              │ ClickHouse (events/alerts/sessions)     │
              │ PostgreSQL (rules, users, tenants, TI)  │
              │ Redis (suppression, rate-limit, cache)  │
              └────────────────────┬────────────────────┘
                                   │
                              ┌────▼────────────┐
                              │ engine-api      │
                              │ REST + gRPC/WS  │
                              └────────┬────────┘
                                       │
                                       ▼
                    ┌─────────────────────────────────┐
                    │ dashboard (Next.js + Bun)       │
                    └─────────────────────────────────┘
```

See also:

- ADR-0001 microservices
- ADR-0002 NATS JetStream
- ADR-0003 ClickHouse
- ADR-0004 rule dialects
