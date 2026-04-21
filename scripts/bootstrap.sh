#!/usr/bin/env bash
# Heimdal bootstrap script (Linux/macOS).
set -euo pipefail

echo "==> Checking prerequisites"
for tool in bun go docker git; do
  if ! command -v "$tool" >/dev/null 2>&1; then
    echo "Missing required tool: $tool"
    exit 1
  fi
done

echo "==> bun install"
bun install

echo "==> go work sync"
go work sync

echo "==> go mod tidy in every module"
while IFS= read -r -d '' dir; do
  echo "    tidy $dir"
  (cd "$dir" && go mod tidy >/dev/null 2>&1 || true)
done < <(find apps internal -name go.mod -printf '%h\0')

# Seed .env if missing.
if [[ ! -f deploy/compose/.env ]]; then
  cp deploy/compose/.env.example deploy/compose/.env
  echo "==> Created deploy/compose/.env from example"
fi

echo
echo "Bootstrap complete."
echo "Next steps:"
echo "  bun run infra:up"
echo "  bun run scripts/health-check.ts"
