#!/usr/bin/env bash
# Full local verification: format, vet, tests, web build.
set -euo pipefail
cd "$(dirname "$0")/.."
unformatted=$(gofmt -l cmd internal)
if [ -n "$unformatted" ]; then echo "gofmt needed: $unformatted" >&2; exit 1; fi
go vet ./...
go test ./...
if [ -d web/node_modules ]; then (cd web && npm run build); else echo "web deps not installed; skipping web build"; fi
echo "all checks passed"
