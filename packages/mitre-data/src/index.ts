/**
 * MITRE ATT&CK Enterprise v14 minimal tactic reference.
 *
 * The full technique matrix (14 tactics x ~200 techniques) is loaded at
 * runtime from `mitre-attack-v14.json`. This module just exports the
 * tactic ordering and helpers used by the Heimdal dashboard.
 */

export interface MitreTactic {
  id: string;
  name: string;
  shortName: string;
  order: number;
}

export const ENTERPRISE_TACTICS: MitreTactic[] = [
  { id: "TA0043", name: "Reconnaissance", shortName: "recon", order: 1 },
  { id: "TA0042", name: "Resource Development", shortName: "resource-dev", order: 2 },
  { id: "TA0001", name: "Initial Access", shortName: "initial-access", order: 3 },
  { id: "TA0002", name: "Execution", shortName: "execution", order: 4 },
  { id: "TA0003", name: "Persistence", shortName: "persistence", order: 5 },
  { id: "TA0004", name: "Privilege Escalation", shortName: "privilege-escalation", order: 6 },
  { id: "TA0005", name: "Defense Evasion", shortName: "defense-evasion", order: 7 },
  { id: "TA0006", name: "Credential Access", shortName: "credential-access", order: 8 },
  { id: "TA0007", name: "Discovery", shortName: "discovery", order: 9 },
  { id: "TA0008", name: "Lateral Movement", shortName: "lateral-movement", order: 10 },
  { id: "TA0009", name: "Collection", shortName: "collection", order: 11 },
  { id: "TA0011", name: "Command and Control", shortName: "c2", order: 12 },
  { id: "TA0010", name: "Exfiltration", shortName: "exfiltration", order: 13 },
  { id: "TA0040", name: "Impact", shortName: "impact", order: 14 },
];

export function tacticById(id: string): MitreTactic | undefined {
  return ENTERPRISE_TACTICS.find((t) => t.id === id);
}

/** Returns a tactic's kill-chain ordering (1-indexed), or 0 if unknown. */
export function tacticOrder(id: string): number {
  return tacticById(id)?.order ?? 0;
}
