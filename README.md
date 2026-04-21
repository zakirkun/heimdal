# Heimdal SIEM

> Modern, self-hostable, privacy-first Security Information and Event Management.

**Heimdal** adalah sang penjaga di Bifröst: melihat semuanya, memberi peringatan cepat, dan siap bertindak.

## Status

**Fase 0** — Foundation & scaffolding. Tidak produksi-siap.

## Stack

- **Backend**: Go 1.22+ microservices, NATS JetStream, ClickHouse, PostgreSQL, Redis
- **Frontend**: Next.js 15 (App Router), React 19, TailwindCSS, shadcn/ui, Bun
- **Auth**: OIDC (Zitadel) + Casbin RBAC
- **Observability**: OpenTelemetry, Prometheus, Grafana, Loki
- **Deploy**: Docker Compose (dev), Helm/K8s (prod)

## Quickstart

```bash
# Prasyarat: Docker, Bun 1.2+, Go 1.22+

# 1. Start infrastruktur lokal (Postgres, ClickHouse, Redis, NATS, Zitadel, OTEL stack)
bun run infra:up

# 2. Install dependency JS/TS
bun install

# 3. Generate proto stubs (perlu buf CLI terinstall)
bun run proto:gen

# 4. Jalankan migrasi database
bun run scripts/migrate.ts

# 5. Jalankan semua service + dashboard dalam mode dev
bun run dev

# Dashboard: http://localhost:3000
# API:       http://localhost:8080
# Grafana:   http://localhost:3001
# Zitadel:   http://localhost:8088
```

## Struktur Repositori

```
heimdal/
├── apps/
│   ├── dashboard/              # Next.js 15 + Bun
│   └── engine-*/               # 14 Go microservices
├── packages/                   # Shared TypeScript libs
│   ├── ui/                     # shadcn/ui terpusat
│   ├── mitre-data/             # ATT&CK JSON helper
│   ├── api-types/              # Generated proto types
│   └── eslint-config/
├── internal/                   # Shared Go modules
│   ├── hcs/                    # Heimdal Common Schema
│   ├── natsx/                  # NATS JetStream helpers
│   ├── clickhousex/
│   ├── authz/                  # Casbin helpers
│   ├── rules/                  # Sigma & YARA-L engine
│   ├── otelx/                  # OTEL bootstrap
│   └── testutil/
├── proto/                      # buf.build proto files
├── rules/                      # Detection content (Sigma/YARA-L)
├── parsers/                    # Parser pack
├── playbooks/                  # YAML SOAR playbooks
├── migrations/                 # Postgres + ClickHouse SQL
├── deploy/                     # Compose, Helm, Grafana provisioning
├── docs/                       # ADRs, architecture docs
└── scripts/                    # Bootstrap, seed, utilities
```

## Roadmap

| Fase | Ruang Lingkup | Status |
|------|---------------|--------|
| 0 | Foundation + scaffolding | 🚧 In progress |
| 1 | MVP: Parsing → Correlation → Dashboard → Basic SOAR | ⏳ Planned |
| 2 | Threat Intel + Full SOAR | ⏳ Planned |
| 3 | Anomaly ML + Assistant + Teach-Me Parser | ⏳ Planned |
| 4 | Honeypot + Canary + Retro Hunt | ⏳ Planned |
| 5 | Compliance Reports + WhatsApp + Hardening | ⏳ Planned |
| 6 | Ecosystem (marketplace, agent, UEBA) | ⏳ Future |

## Lisensi

AGPL-3.0 — lihat [LICENSE](./LICENSE).

## Kontribusi

Saat ini dalam tahap bootstrap. Kontribusi dibuka setelah Fase 1 release.
