#!/usr/bin/env bun
// Seeds demo events into the Heimdal engine-api ingest endpoint.
// Useful for smoke-testing Fase 0 without any real agents.
//
// Usage: bun run scripts/seed-demo-logs.ts [--count=100]

const API = process.env.HEIMDAL_API_URL ?? "http://localhost:8080";
const TENANT = process.env.HEIMDAL_TENANT ?? "default";

const args = Object.fromEntries(
  process.argv.slice(2).map((a) => {
    const [k, v] = a.replace(/^--/, "").split("=");
    return [k, v ?? "true"];
  }),
);

const count = Number.parseInt((args.count as string) ?? "50", 10);

const datasets = ["sshd", "nginx.access", "windows.security", "aws.cloudtrail"];
const categories = ["authentication", "network", "process", "web"];
const actions = ["failed_login", "success_login", "dns_query", "http_request", "process_start"];

function randomIp() {
  return `${rand(1, 254)}.${rand(0, 255)}.${rand(0, 255)}.${rand(1, 254)}`;
}
function rand(min: number, max: number) {
  return Math.floor(Math.random() * (max - min + 1)) + min;
}
function pick<T>(arr: readonly T[]): T {
  return arr[Math.floor(Math.random() * arr.length)] as T;
}

const events = Array.from({ length: count }, () => ({
  id: crypto.randomUUID(),
  "@timestamp": new Date(Date.now() - rand(0, 3600_000)).toISOString(),
  "event.category": pick(categories),
  "event.action": pick(actions),
  "event.dataset": pick(datasets),
  "event.outcome": Math.random() > 0.7 ? "failure" : "success",
  source: { ip: randomIp(), port: rand(1024, 65535) },
  destination: { ip: randomIp(), port: pick([22, 80, 443, 3389]) },
  user: { name: pick(["alice", "bob", "root", "admin", "svc_backup"]) },
  host: { hostname: pick(["web-01", "db-02", "dc-01", "laptop-alice"]) },
  labels: { tenant_id: TENANT, environment: "development" },
  message: `seed event ${rand(1000, 9999)}`,
}));

console.log(`Posting ${events.length} events to ${API}/v1/ingest ...`);
const res = await fetch(`${API}/v1/ingest`, {
  method: "POST",
  headers: { "content-type": "application/x-ndjson" },
  body: events.map((e) => JSON.stringify(e)).join("\n"),
});
console.log(`HTTP ${res.status}`);
console.log(await res.text().catch(() => "(no body)"));
