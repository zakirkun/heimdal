#!/usr/bin/env bun
// Heimdal migration runner.
//
// Fase 0: applies SQL files in order for Postgres and ClickHouse. In
// Fase 1 we swap to goose (Postgres) and a proper CH migration tool.
//
// Usage: bun run scripts/migrate.ts

import { readdirSync, readFileSync } from "node:fs";
import { join } from "node:path";

const PG_DSN = process.env.POSTGRES_URL ?? "postgres://heimdal:heimdal@localhost:5432/heimdal";
const CH_URL = process.env.CLICKHOUSE_URL ?? "http://localhost:8123";
const CH_DB = process.env.CLICKHOUSE_DB ?? "heimdal";

async function applyClickHouse() {
  const dir = join(import.meta.dir, "../migrations/clickhouse");
  const files = readdirSync(dir).filter((f) => f.endsWith(".sql")).sort();
  for (const f of files) {
    const sql = readFileSync(join(dir, f), "utf8");
    // Split on top-level semicolons. Simple splitter; not bullet-proof.
    const statements = sql
      .split(/;\s*\n/)
      .map((s) => s.trim())
      .filter((s) => s.length > 0);
    console.log(`[clickhouse] ${f}  (${statements.length} statements)`);
    for (const stmt of statements) {
      const res = await fetch(`${CH_URL}/?database=${CH_DB}`, {
        method: "POST",
        headers: { "content-type": "text/plain" },
        body: stmt,
      });
      if (!res.ok) {
        console.error(`  FAIL  ${stmt.split("\n")[0]}`);
        console.error(`  ${await res.text()}`);
        process.exit(1);
      }
    }
  }
}

async function applyPostgres() {
  // Note: postgres migrations in Fase 0 are applied automatically by the
  // compose init volume (/docker-entrypoint-initdb.d). This section
  // remains as a stub for future manual re-runs with `goose`.
  console.log("[postgres] migrations handled by compose init; skipping.");
}

console.log("Running Heimdal migrations...");
await applyPostgres();
await applyClickHouse();
console.log("Migrations complete.");
