import { type ClassValue, clsx } from "clsx";
import { twMerge } from "tailwind-merge";

export function cn(...inputs: ClassValue[]) {
  return twMerge(clsx(inputs));
}

export type Severity = "info" | "low" | "medium" | "high" | "critical";

export const severityLabel: Record<Severity, string> = {
  info: "Info",
  low: "Low",
  medium: "Medium",
  high: "High",
  critical: "Critical",
};

export function severityColor(sev: Severity): string {
  return `hsl(var(--severity-${sev}))`;
}
