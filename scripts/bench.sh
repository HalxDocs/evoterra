#!/usr/bin/env bash
# Engine benchmarks (short run suitable for laptops).
set -euo pipefail
cd "$(dirname "$0")/.."
go test ./internal/simulation/ -run '^$' -bench . -benchtime 200x -benchmem
