#!/usr/bin/env bun
// Health check for Heimdal local dev stack.
// Usage: bun run scripts/health-check.ts

type Check = { name: string; url: string; kind: "json" | "tcp" | "text" };

const checks: Check[] = [
  { name: "Postgres (via Zitadel readyz)", url: "http://localhost:8088/debug/healthz", kind: "text" },
  { name: "ClickHouse", url: "http://localhost:8123/ping", kind: "text" },
  { name: "NATS", url: "http://localhost:8222/healthz", kind: "text" },
  { name: "Prometheus", url: "http://localhost:9090/-/healthy", kind: "text" },
  { name: "Loki", url: "http://localhost:3100/ready", kind: "text" },
  { name: "Grafana", url: "http://localhost:3001/api/health", kind: "json" },
  { name: "Zitadel", url: "http://localhost:8088/debug/ready", kind: "text" },
  { name: "Engine API", url: "http://localhost:8080/healthz", kind: "json" },
  { name: "Dashboard", url: "http://localhost:3000/api/health", kind: "json" },
];

async function check(c: Check): Promise<{ ok: boolean; info: string }> {
  try {
    const controller = new AbortController();
    const timer = setTimeout(() => controller.abort(), 3000);
    const res = await fetch(c.url, { signal: controller.signal });
    clearTimeout(timer);
    if (!res.ok) return { ok: false, info: `HTTP ${res.status}` };
    if (c.kind === "json") {
      const body = await res.json().catch(() => ({}));
      return { ok: true, info: JSON.stringify(body) };
    }
    const text = await res.text();
    return { ok: true, info: text.slice(0, 80).replaceAll("\n", " ") };
  } catch (err) {
    const msg = err instanceof Error ? err.message : String(err);
    return { ok: false, info: msg };
  }
}

const results = await Promise.all(
  checks.map(async (c) => ({ c, r: await check(c) })),
);

let failed = 0;
console.log("\nHeimdal health check\n");
for (const { c, r } of results) {
  const status = r.ok ? "\x1b[32mOK\x1b[0m" : "\x1b[31mFAIL\x1b[0m";
  const info = r.info.length > 70 ? `${r.info.slice(0, 70)}...` : r.info;
  console.log(`  ${status}  ${c.name.padEnd(28)} ${c.url}`);
  if (!r.ok) {
    failed++;
    console.log(`        ${info}`);
  }
}
console.log("");

if (failed > 0) {
  console.log(`${failed} of ${results.length} checks failed`);
  process.exit(1);
}
console.log(`All ${results.length} checks passed`);
