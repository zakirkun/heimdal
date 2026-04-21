/**
 * Heimdal API types.
 *
 * Generated proto stubs land in `src/gen/` via `bun run proto:gen`. This
 * index re-exports the stable surface consumed by the dashboard.
 */

export type Severity = "info" | "low" | "medium" | "high" | "critical";

export type AlertStatus = "open" | "acked" | "closed" | "suppressed" | "false_positive";

export interface Alert {
  id: string;
  created_at: string;
  updated_at: string;
  rule_id: string;
  rule_name: string;
  title: string;
  description?: string;
  severity: Severity;
  score: number;
  source_engine: string;
  mitre: Array<{ tactic_id: string; technique_id: string; tactic?: string; technique?: string }>;
  status: AlertStatus;
  labels: { tenant_id: string; environment?: string };
  tags?: string[];
}

export interface Event {
  id: string;
  "@timestamp": string;
  "event.category"?: string;
  "event.action"?: string;
  "event.dataset"?: string;
  "event.severity"?: Severity;
  source?: { ip?: string; port?: number };
  destination?: { ip?: string; port?: number };
  user?: { name?: string };
  host?: { hostname?: string };
  message?: string;
}

export interface HeatmapCell {
  tactic_id: string;
  technique_id: string;
  count: number;
}
