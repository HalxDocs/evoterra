#!/usr/bin/env python3
"""Offline analysis for EvoTerra experiment exports.

Reads either:
  * the JSON document from ``GET /api/runs/{id}/export?format=json``
    (uses its ``metrics`` array), or
  * the metrics CSV from ``?format=csv`` / ``evoterra demo --format csv``.

Computes population, energy, food and trait-trend summaries and prints them
as text or JSON. Optional ``--plot`` writes a PNG when matplotlib is
installed; the core analysis has no third-party dependencies.

Usage:
  python3 tools/analysis/evoterra_analysis.py RUN.json
  python3 tools/analysis/evoterra_analysis.py metrics.csv --format json
  python3 tools/analysis/evoterra_analysis.py RUN.json --plot run.png
"""
from __future__ import annotations

import argparse
import csv
import json
import math
import sys
from pathlib import Path

TRAITS = ("avg_speed", "avg_vision", "avg_metabolism", "avg_efficiency")
NUMERIC_FIELDS = (
    "tick", "population", "births", "deaths", "avg_energy", "median_energy",
    "food_total", "food_eaten", *TRAITS,
)


def load_metrics(path: str | Path) -> list[dict]:
    """Load metrics from an EvoTerra JSON export or metrics CSV."""
    p = Path(path)
    text = p.read_text(encoding="utf-8")
    if p.suffix.lower() == ".csv":
        reader = csv.DictReader(text.splitlines())
        return [
            {k: float(v) for k, v in row.items() if k in NUMERIC_FIELDS and v not in ("", None)}
            for row in reader
        ]
    doc = json.loads(text)
    metrics = doc.get("metrics") if isinstance(doc, dict) else doc
    if not isinstance(metrics, list):
        raise ValueError(f"{path}: no metrics array found")
    return metrics


def _mean(xs: list[float]) -> float:
    return sum(xs) / len(xs) if xs else 0.0


def _std(xs: list[float]) -> float:
    if not xs:
        return 0.0
    m = _mean(xs)
    return math.sqrt(sum((x - m) ** 2 for x in xs) / len(xs))


def _slope_per_1000(ticks: list[float], values: list[float]) -> float:
    """Least-squares slope of value vs tick, scaled to per-1000-ticks."""
    n = len(ticks)
    if n < 2:
        return 0.0
    mt, mv = _mean(ticks), _mean(values)
    denom = sum((t - mt) ** 2 for t in ticks)
    if denom == 0:
        return 0.0
    return (sum((t - mt) * (v - mv) for t, v in zip(ticks, values)) / denom) * 1000


def summarise(metrics: list[dict]) -> dict:
    """Aggregate a metrics series into an experiment summary."""
    if not metrics:
        return {"samples": 0, "extinct": False}
    populations = [float(m.get("population", 0)) for m in metrics]
    energies = [float(m.get("avg_energy", 0)) for m in metrics]
    food = [float(m.get("food_total", 0)) for m in metrics]
    ticks = [float(m.get("tick", i)) for i, m in enumerate(metrics)]
    peak_pop = max(populations)
    peak = metrics[populations.index(peak_pop)]
    alive_at_end = populations[-1] > 0
    ever_alive = peak_pop > 0
    return {
        "samples": len(metrics),
        "tick_first": int(ticks[0]),
        "tick_last": int(ticks[-1]),
        "population_first": int(populations[0]),
        "population_last": int(populations[-1]),
        "population_min": int(min(populations)),
        "population_max": int(peak_pop),
        "population_mean": round(_mean(populations), 2),
        "population_std": round(_std(populations), 2),
        "peak_tick": int(peak.get("tick", 0)),
        "extinct": bool(ever_alive and not alive_at_end),
        "births_total": int(sum(float(m.get("births", 0)) for m in metrics)),
        "deaths_total": int(sum(float(m.get("deaths", 0)) for m in metrics)),
        "avg_energy_mean": round(_mean(energies), 2),
        "avg_energy_min": round(min(energies), 2),
        "avg_energy_max": round(max(energies), 2),
        "food_total_mean": round(_mean(food), 2),
        "food_eaten_total": round(sum(float(m.get("food_eaten", 0)) for m in metrics), 2),
        "trait_trend_per_1000_ticks": {
            t: round(_slope_per_1000(ticks, [float(m.get(t, 0)) for m in metrics]), 4)
            for t in TRAITS
        },
    }


def format_text(summary: dict) -> str:
    if summary.get("samples", 0) == 0:
        return "No metrics samples."
    lines = [
        f"samples={summary['samples']} ticks={summary['tick_first']}..{summary['tick_last']}",
        f"population first={summary['population_first']} last={summary['population_last']} "
        f"min={summary['population_min']} max={summary['population_max']} "
        f"mean={summary['population_mean']} sd={summary['population_std']} "
        f"peak@{summary['peak_tick']}",
        f"extinct={summary['extinct']} births={summary['births_total']} deaths={summary['deaths_total']}",
        f"avg energy mean={summary['avg_energy_mean']} min={summary['avg_energy_min']} max={summary['avg_energy_max']}",
        f"food mean={summary['food_total_mean']} eaten={summary['food_eaten_total']}",
        "trait trend / 1000 ticks: " + " ".join(
            f"{k}={v:+.4f}" for k, v in summary["trait_trend_per_1000_ticks"].items()
        ),
    ]
    return "\n".join(lines)


def plot(metrics: list[dict], out: str) -> None:
    """Write a population/energy PNG when matplotlib is available."""
    try:
        import matplotlib

        matplotlib.use("Agg")
        import matplotlib.pyplot as plt
    except ImportError as exc:  # pragma: no cover - depends on environment
        raise SystemExit(
            "matplotlib is not installed; re-run without --plot or `pip install matplotlib`"
        ) from exc
    ticks = [m.get("tick", i) for i, m in enumerate(metrics)]
    fig, (ax1, ax2) = plt.subplots(2, 1, sharex=True, figsize=(9, 5))
    ax1.plot(ticks, [m.get("population", 0) for m in metrics], color="#35d07f")
    ax1.set_ylabel("population")
    ax2.plot(ticks, [m.get("avg_energy", 0) for m in metrics], color="#8be8b0")
    ax2.set_ylabel("avg energy")
    ax2.set_xlabel("tick")
    fig.tight_layout()
    fig.savefig(out, dpi=110)
    print(f"wrote {out}", file=sys.stderr)


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description="Analyse EvoTerra metrics exports.")
    parser.add_argument("file", help="JSON export or metrics CSV")
    parser.add_argument("--format", choices=("text", "json"), default="text")
    parser.add_argument("--plot", metavar="PNG", help="optional population/energy plot")
    args = parser.parse_args(argv)

    metrics = load_metrics(args.file)
    summary = summarise(metrics)
    if args.format == "json":
        print(json.dumps(summary, indent=2))
    else:
        print(format_text(summary))
    if args.plot:
        plot(metrics, args.plot)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
