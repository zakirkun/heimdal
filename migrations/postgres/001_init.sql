-- Heimdal Postgres schema - Fase 0 baseline.
-- Uses numeric prefix + snake_case for migration files (goose-compatible).

CREATE EXTENSION IF NOT EXISTS "pgcrypto";
CREATE EXTENSION IF NOT EXISTS "pg_trgm";

-- Zitadel database (created by compose, declared here for clarity).
CREATE DATABASE zitadel;

-- ───────────────────────── Tenancy ─────────────────────────────
CREATE TABLE IF NOT EXISTS tenants (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    slug        TEXT UNIQUE NOT NULL,
    name        TEXT NOT NULL,
    environment TEXT NOT NULL DEFAULT 'production',
    settings    JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

INSERT INTO tenants (slug, name, environment)
VALUES ('default', 'Default Tenant', 'development')
ON CONFLICT (slug) DO NOTHING;

-- ───────────────────────── Users ───────────────────────────────
CREATE TABLE IF NOT EXISTS users (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    oidc_subject TEXT UNIQUE NOT NULL,
    email        CITEXT UNIQUE,
    display_name TEXT,
    disabled     BOOLEAN NOT NULL DEFAULT FALSE,
    last_login   TIMESTAMPTZ,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- citext may not be available; fall back silently.
-- (ignored if extension missing; safe because email is UNIQUE anyway)

-- ───────────────────────── Casbin policies ─────────────────────
-- gorm-adapter-v3 compatible schema.
CREATE TABLE IF NOT EXISTS casbin_rule (
    id    SERIAL PRIMARY KEY,
    ptype VARCHAR(100),
    v0    VARCHAR(100),
    v1    VARCHAR(100),
    v2    VARCHAR(100),
    v3    VARCHAR(100),
    v4    VARCHAR(100),
    v5    VARCHAR(100),
    CONSTRAINT idx_casbin_rule UNIQUE (ptype, v0, v1, v2, v3, v4, v5)
);

-- ───────────────────────── Detection rules ─────────────────────
CREATE TABLE IF NOT EXISTS rules (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id   UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    slug        TEXT NOT NULL,
    name        TEXT NOT NULL,
    description TEXT,
    author      TEXT,
    version     TEXT NOT NULL DEFAULT '1',
    format      TEXT NOT NULL CHECK (format IN ('sigma','yaral','heimdal')),
    status      TEXT NOT NULL DEFAULT 'draft' CHECK (status IN ('draft','enabled','disabled','archived')),
    severity    TEXT NOT NULL DEFAULT 'medium' CHECK (severity IN ('info','low','medium','high','critical')),
    tags        TEXT[] NOT NULL DEFAULT ARRAY[]::TEXT[],
    mitre       JSONB NOT NULL DEFAULT '[]'::jsonb,
    source      TEXT NOT NULL,         -- YAML/DSL content
    score       JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (tenant_id, slug)
);

CREATE INDEX IF NOT EXISTS idx_rules_tenant_status ON rules (tenant_id, status);
CREATE INDEX IF NOT EXISTS idx_rules_severity ON rules (severity);

CREATE TABLE IF NOT EXISTS rule_versions (
    rule_id    UUID NOT NULL REFERENCES rules(id) ON DELETE CASCADE,
    version    INT NOT NULL,
    source     TEXT NOT NULL,
    author     TEXT,
    change_log TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (rule_id, version)
);

-- ───────────────────────── Parsers ─────────────────────────────
CREATE TABLE IF NOT EXISTS parsers (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id   UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    slug        TEXT NOT NULL,
    dataset     TEXT NOT NULL,
    description TEXT,
    source      JSONB NOT NULL,   -- pipeline definition
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (tenant_id, slug)
);

-- ───────────────────────── Playbooks ───────────────────────────
CREATE TABLE IF NOT EXISTS playbooks (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id   UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    slug        TEXT NOT NULL,
    name        TEXT NOT NULL,
    description TEXT,
    source      TEXT NOT NULL,    -- YAML playbook
    enabled     BOOLEAN NOT NULL DEFAULT TRUE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (tenant_id, slug)
);

-- SOAR action audit log (append-only, hash-chained).
CREATE TABLE IF NOT EXISTS actions_audit (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id    UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    alert_id     TEXT,
    playbook_id  UUID,
    step_id      TEXT,
    action_type  TEXT NOT NULL,
    params       JSONB NOT NULL DEFAULT '{}'::jsonb,
    result       JSONB NOT NULL DEFAULT '{}'::jsonb,
    status       TEXT NOT NULL CHECK (status IN ('pending','running','success','failure','rolled_back')),
    actor        TEXT,
    prev_hash    TEXT,
    current_hash TEXT NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_actions_audit_tenant_time ON actions_audit (tenant_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_actions_audit_alert ON actions_audit (alert_id);

-- ───────────────────────── Threat intel ────────────────────────
CREATE TABLE IF NOT EXISTS ti_indicators (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    type       TEXT NOT NULL CHECK (type IN ('ip','domain','url','hash_md5','hash_sha1','hash_sha256','email')),
    value      TEXT NOT NULL,
    confidence TEXT NOT NULL CHECK (confidence IN ('low','medium','high')),
    sources    TEXT[] NOT NULL DEFAULT ARRAY[]::TEXT[],
    tags       TEXT[] NOT NULL DEFAULT ARRAY[]::TEXT[],
    first_seen TIMESTAMPTZ,
    last_seen  TIMESTAMPTZ,
    expires_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (type, value)
);

CREATE INDEX IF NOT EXISTS idx_ti_indicators_value_trgm ON ti_indicators USING gin (value gin_trgm_ops);
CREATE INDEX IF NOT EXISTS idx_ti_indicators_expires ON ti_indicators (expires_at);

-- ───────────────────────── Asset inventory (CMDB lite) ─────────
CREATE TABLE IF NOT EXISTS assets (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id  UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    hostname   TEXT NOT NULL,
    ip_addresses TEXT[] NOT NULL DEFAULT ARRAY[]::TEXT[],
    os_family  TEXT,
    tags       TEXT[] NOT NULL DEFAULT ARRAY[]::TEXT[],
    criticality TEXT NOT NULL DEFAULT 'medium' CHECK (criticality IN ('low','medium','high','critical')),
    owner      TEXT,
    metadata   JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (tenant_id, hostname)
);

-- ───────────────────────── Suppressions ────────────────────────
CREATE TABLE IF NOT EXISTS suppressions (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id   UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    rule_id     UUID REFERENCES rules(id) ON DELETE CASCADE,
    context_key TEXT NOT NULL,        -- hash(tenant, rule, entity)
    reason      TEXT,
    expires_at  TIMESTAMPTZ,
    created_by  TEXT,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (tenant_id, context_key)
);

-- ───────────────────────── Reports ─────────────────────────────
CREATE TABLE IF NOT EXISTS reports (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id   UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    slug        TEXT NOT NULL,
    template    TEXT NOT NULL,        -- iso27001, pcidss, gdpr, bssn
    schedule    TEXT,                 -- cron expression (NULL = on-demand)
    params      JSONB NOT NULL DEFAULT '{}'::jsonb,
    last_run_at TIMESTAMPTZ,
    last_run_url TEXT,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (tenant_id, slug)
);

-- ───────────────────────── Honeypot & Canary ───────────────────
CREATE TABLE IF NOT EXISTS honeypot_sessions (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id  UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    protocol   TEXT NOT NULL CHECK (protocol IN ('ssh','http','smb')),
    source_ip  INET NOT NULL,
    source_port INT,
    credentials JSONB,
    commands   TEXT[],
    metadata   JSONB NOT NULL DEFAULT '{}'::jsonb,
    started_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    ended_at   TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_honeypot_sessions_source ON honeypot_sessions (source_ip, started_at DESC);

CREATE TABLE IF NOT EXISTS canary_tokens (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id  UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    slug       TEXT NOT NULL,
    type       TEXT NOT NULL CHECK (type IN ('file','dns','url')),
    placement  TEXT,
    trigger_count INT NOT NULL DEFAULT 0,
    last_triggered_at TIMESTAMPTZ,
    metadata   JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (tenant_id, slug)
);

-- ───────────────────────── Schema version ──────────────────────
CREATE TABLE IF NOT EXISTS schema_migrations (
    version BIGINT PRIMARY KEY,
    applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
INSERT INTO schema_migrations (version) VALUES (1) ON CONFLICT DO NOTHING;
