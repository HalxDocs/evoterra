"""Unit tests for the offline EvoTerra analysis tool.

Run from the repo root:
  python3 -m unittest discover -s tools/analysis -v
"""
import json
import sys
import tempfile
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).parent))

from evoterra_analysis import format_text, load_metrics, summarise  # noqa: E402

REPO = Path(__file__).resolve().parents[2]
GOLDEN_CSV = REPO / "testdata" / "balanced-meadow-481029-500.csv"


class LoadMetricsTest(unittest.TestCase):
    def test_loads_golden_csv(self):
        metrics = load_metrics(GOLDEN_CSV)
        self.assertGreater(len(metrics), 10)
        self.assertIn("population", metrics[0])
        self.assertIn("tick", metrics[0])

    def test_loads_json_export_metrics_array(self):
        doc = {"run": {"id": "x"}, "metrics": [
            {"tick": 0, "population": 10, "avg_energy": 5},
            {"tick": 10, "population": 12, "avg_energy": 6},
        ]}
        with tempfile.NamedTemporaryFile("w", suffix=".json", delete=False) as f:
            json.dump(doc, f)
            path = f.name
        try:
            metrics = load_metrics(path)
        finally:
            Path(path).unlink()
        self.assertEqual(len(metrics), 2)
        self.assertEqual(metrics[1]["population"], 12)

    def test_rejects_json_without_metrics(self):
        with tempfile.NamedTemporaryFile("w", suffix=".json", delete=False) as f:
            json.dump({"run": {}}, f)
            path = f.name
        try:
            with self.assertRaises(ValueError):
                load_metrics(path)
        finally:
            Path(path).unlink()


class SummariseTest(unittest.TestCase):
    def test_empty_series(self):
        summary = summarise([])
        self.assertEqual(summary["samples"], 0)
        self.assertFalse(summary["extinct"])

    def test_population_statistics(self):
        metrics = [
            {"tick": 0, "population": 10, "avg_energy": 5},
            {"tick": 10, "population": 20, "avg_energy": 7},
            {"tick": 20, "population": 30, "avg_energy": 6},
        ]
        s = summarise(metrics)
        self.assertEqual(s["samples"], 3)
        self.assertEqual(s["population_first"], 10)
        self.assertEqual(s["population_last"], 30)
        self.assertEqual(s["population_max"], 30)
        self.assertEqual(s["peak_tick"], 20)
        self.assertAlmostEqual(s["population_mean"], 20.0)
        self.assertFalse(s["extinct"])

    def test_extinction_detected_only_after_life(self):
        dead = summarise([{"tick": 0, "population": 5}, {"tick": 10, "population": 0}])
        self.assertTrue(dead["extinct"])
        never = summarise([{"tick": 0, "population": 0}, {"tick": 10, "population": 0}])
        self.assertFalse(never["extinct"], "a world that never had life is not 'extinct'")

    def test_trait_trend_sign(self):
        rising = [{"tick": t, "population": 1, "avg_speed": 0.2 + t * 0.001} for t in range(0, 100, 10)]
        falling = [{"tick": t, "population": 1, "avg_speed": 1.5 - t * 0.001} for t in range(0, 100, 10)]
        self.assertGreater(summarise(rising)["trait_trend_per_1000_ticks"]["avg_speed"], 0)
        self.assertLess(summarise(falling)["trait_trend_per_1000_ticks"]["avg_speed"], 0)

    def test_single_sample_has_zero_slope(self):
        s = summarise([{"tick": 5, "population": 3}])
        self.assertEqual(s["trait_trend_per_1000_ticks"]["avg_speed"], 0.0)

    def test_text_output_mentions_key_figures(self):
        text = format_text(summarise(load_metrics(GOLDEN_CSV)))
        self.assertIn("population", text)
        self.assertIn("extinct=", text)
        self.assertEqual(format_text({"samples": 0}), "No metrics samples.")


if __name__ == "__main__":
    unittest.main()
