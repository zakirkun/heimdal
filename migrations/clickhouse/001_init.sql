-- Heimdal ClickHouse schema - Fase 0 baseline.
-- Applied automatically on first clickhouse-server start via
-- /docker-entrypoint-initdb.d.

CREATE DATABASE IF NOT EXISTS heimdal;

-- ───────────────────────── Events (HCS) ────────────────────────
CREATE TABLE IF NOT EXISTS heimdal.events
(
    id                  String,
    timestamp           DateTime64(3, 'UTC'),
    ingested_at         DateTime64(3, 'UTC') DEFAULT now64(3, 'UTC'),

    tenant_id           LowCardinality(String),
    environment         LowCardinality(String),
    sensor              LowCardinality(String),

    kind                LowCardinality(String),
    category            LowCardinality(String),
    type                LowCardinality(String),
    action              LowCardinality(String),
    outcome             Enum8('unspecified'=0, 'success'=1, 'failure'=2, 'unknown'=3),
    severity            Enum8('unspecified'=0, 'info'=1, 'low'=2, 'medium'=3, 'high'=4, 'critical'=5),
    dataset             LowCardinality(String),

    source_ip           IPv6,
    source_port         UInt16,
    source_domain       String,
    destination_ip      IPv6,
    destination_port    UInt16,
    destination_domain  String,

    network_protocol    LowCardinality(String),
    network_transport   LowCardinality(String),
    network_direction   LowCardinality(String),
    community_id        String,

    user_id             String,
    user_name           String,
    user_domain         String,

    host_id             String,
    host_hostname       String,
    host_os_family      LowCardinality(String),

    process_pid         Int64,
    process_name        String,
    process_command_line String,

    file_path           String,
    file_hash_md5       FixedString(32),
    file_hash_sha1      FixedString(40),
    file_hash_sha256    FixedString(64),

    http_method         LowCardinality(String),
    http_url            String,
    http_status_code    Int32,
    http_user_agent     String,

    dns_question_name   String,
    dns_question_type   LowCardinality(String),
    dns_response_code   Int32,

    mitre_tactic_ids    Array(LowCardinality(String)),
    mitre_technique_ids Array(LowCardinality(String)),
    threat_indicator_values Array(String),

    rule_id             String,
    rule_version        String,
    score               UInt8,
    tags                Array(LowCardinality(String)),

    message             String,
    raw                 String CODEC(ZSTD(3)),
    extra               String CODEC(ZSTD(3)),   -- JSON string

    INDEX idx_source_ip source_ip TYPE bloom_filter() GRANULARITY 1,
    INDEX idx_destination_ip destination_ip TYPE bloom_filter() GRANULARITY 1,
    INDEX idx_user_name user_name TYPE bloom_filter() GRANULARITY 4,
    INDEX idx_dns_name dns_question_name TYPE bloom_filter() GRANULARITY 4,
    INDEX idx_file_sha256 file_hash_sha256 TYPE bloom_filter() GRANULARITY 1,
    INDEX idx_threat_values threat_indicator_values TYPE bloom_filter() GRANULARITY 1
)
ENGINE = MergeTree
PARTITION BY toYYYYMMDD(timestamp)
ORDER BY (tenant_id, toStartOfHour(timestamp), category, action, id)
TTL toDate(timestamp) + INTERVAL 90 DAY
SETTINGS index_granularity = 8192, ttl_only_drop_parts = 1;

-- ───────────────────────── Alerts ──────────────────────────────
CREATE TABLE IF NOT EXISTS heimdal.alerts
(
    id              String,
    created_at      DateTime64(3, 'UTC'),
    updated_at      DateTime64(3, 'UTC'),

    tenant_id       LowCardinality(String),
    environment     LowCardinality(String),

    rule_id         String,
    rule_name       String,
    rule_version    String,
    source_engine   LowCardinality(String),

    title           String,
    description     String,
    severity        Enum8('unspecified'=0, 'info'=1, 'low'=2, 'medium'=3, 'high'=4, 'critical'=5),
    score           UInt8,

    mitre_tactic_ids    Array(LowCardinality(String)),
    mitre_technique_ids Array(LowCardinality(String)),

    user_names      Array(String),
    host_hostnames  Array(String),
    source_ips      Array(IPv6),
    destination_ips Array(IPv6),

    event_ids       Array(String),
    status          Enum8('unspecified'=0, 'open'=1, 'acked'=2, 'closed'=3, 'suppressed'=4, 'false_positive'=5),
    assignee        String,
    resolution_note String,
    tags            Array(LowCardinality(String))
)
ENGINE = ReplacingMergeTree(updated_at)
PARTITION BY toYYYYMM(created_at)
ORDER BY (tenant_id, toStartOfHour(created_at), id)
SETTINGS index_granularity = 8192;

-- ───────────────────────── Materialized views ──────────────────
-- MITRE heatmap (hourly buckets).
CREATE MATERIALIZED VIEW IF NOT EXISTS heimdal.mv_mitre_counts
ENGINE = SummingMergeTree()
PARTITION BY toYYYYMMDD(bucket)
ORDER BY (tenant_id, bucket, tactic_id, technique_id)
AS
SELECT
    tenant_id,
    toStartOfHour(timestamp) AS bucket,
    tactic_id,
    technique_id,
    count() AS events
FROM heimdal.events
ARRAY JOIN mitre_tactic_ids AS tactic_id, mitre_technique_ids AS technique_id
WHERE length(mitre_tactic_ids) > 0
GROUP BY tenant_id, bucket, tactic_id, technique_id;

-- Authentication failures per source IP.
CREATE MATERIALIZED VIEW IF NOT EXISTS heimdal.mv_auth_failures
ENGINE = SummingMergeTree()
PARTITION BY toYYYYMMDD(bucket)
ORDER BY (tenant_id, bucket, source_ip)
AS
SELECT
    tenant_id,
    toStartOfMinute(timestamp) AS bucket,
    source_ip,
    count() AS failures
FROM heimdal.events
WHERE category = 'authentication' AND outcome = 'failure'
GROUP BY tenant_id, bucket, source_ip;

-- ───────────────────────── Feature store (ML) ──────────────────
CREATE TABLE IF NOT EXISTS heimdal.feature_store
(
    tenant_id     LowCardinality(String),
    entity_type   LowCardinality(String),   -- user, host, ip, domain
    entity_key    String,
    bucket        DateTime64(3, 'UTC'),
    window        LowCardinality(String),   -- 5m, 1h, 1d
    features      Map(String, Float64)
)
ENGINE = MergeTree
PARTITION BY (toYYYYMMDD(bucket), window)
ORDER BY (tenant_id, entity_type, entity_key, bucket)
TTL toDate(bucket) + INTERVAL 30 DAY;

-- ───────────────────────── Schema version ──────────────────────
CREATE TABLE IF NOT EXISTS heimdal.schema_migrations
(
    version    UInt32,
    applied_at DateTime DEFAULT now()
)
ENGINE = ReplacingMergeTree(applied_at)
ORDER BY version;

INSERT INTO heimdal.schema_migrations (version) VALUES (1);
