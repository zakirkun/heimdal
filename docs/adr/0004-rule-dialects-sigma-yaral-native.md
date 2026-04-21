# ADR-0004: Rule dialects - Sigma, YARA-L subset, Heimdal Native

- Status: accepted
- Date: 2026-04-21
- Deciders: Heimdal core team

## Context

We must let detection engineers write rules quickly, reuse the large
public Sigma rule corpus, and also express dynamic scoring that neither
Sigma nor YARA-L capture cleanly.

## Decision

Support **three dialects**, compiled to a shared intermediate
representation used by the correlator:

1. **Sigma** (YAML) - primary import format. We parse the `detection:`
   block into our internal AST. Field mapping to HCS is handled by a
   Sigma-to-HCS field dictionary (`internal/rules/sigma-fields.yaml`).

2. **YARA-L subset** - event match + aggregation. Useful for Google
   Chronicle-style patterns. Implemented via a `participle`-generated
   parser for the subset we support; unsupported constructs fail at
   load time with a clear error.

3. **Heimdal Native** (YAML) - first-class support for dynamic scoring,
   time-weighted decay, and suppression hooks. Preferred format for
   rules that must produce a 0-100 score.

Example native rule:

```yaml
id: brute-force-ssh
name: SSH Brute Force
format: heimdal
severity: high
mitre:
  - tactic_id: TA0006
    technique_id: T1110.001
when: |
  event.category == "authentication" &&
  event.action == "failed_login" &&
  network_protocol == "ssh"
window: 1m
threshold: 5
group_by: [source.ip]
score:
  base: 50
  modifiers:
    - when: "source.geo.country_iso_code != 'ID'"
      delta: 20
    - when: "user.type == 'admin'"
      delta: 15
  half_life: 5m
```

All dialects are loaded into the native `Rule` struct
(`internal/rules`). The correlator only ever evaluates the native IR.

## Consequences

- Detection engineers can pick the most natural dialect per rule.
- Sigma support is a subset at first (modifiers, aggregations). We
  publish a compatibility matrix and extend quarterly.
- The native format is small enough that analysts can write it from the
  UI with Assistant help (see F10).

## Alternatives considered

- **Sigma only**: limits expressiveness for scoring and decay.
- **DSL only** (reject Sigma): forgoes a massive community rule corpus.
- **KQL/Splunk SPL**: commercial baggage and not a fit for our engine
  shape.
