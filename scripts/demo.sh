#!/usr/bin/env bash
# Headless EvoTerra demo: prints a reproducible run summary.
set -euo pipefail
cd "$(dirname "$0")/.."
SEED="${1:-481029}"
TICKS="${2:-500}"
PRESET="${3:-balanced-meadow}"
go run ./cmd/evoterra demo --seed "$SEED" --ticks "$TICKS" --preset "$PRESET"
