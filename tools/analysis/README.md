# Offline analysis tooling

Optional, dependency-free Python helpers for studying exported EvoTerra runs.
The simulation itself never needs Python; this is for post-hoc analysis.

```sh
# Summarise a JSON export or metrics CSV:
python3 tools/analysis/evoterra_analysis.py run.json
python3 tools/analysis/evoterra_analysis.py metrics.csv --format json

# Optional population/energy plot (needs matplotlib):
python3 tools/analysis/evoterra_analysis.py run.json --plot run.png

# Tests:
python3 -m unittest discover -s tools/analysis -v
```

Get inputs from the app or CLI:

```sh
curl -s 'http://127.0.0.1:8080/api/runs/<id>/export?format=json' > run.json
go run ./cmd/evoterra demo --seed 481029 --ticks 500 --format csv > metrics.csv
```

The summary reports population first/last/min/max/mean/std with the peak tick,
extinction (only after life existed), births/deaths, energy and food totals,
and least-squares trait trends per 1,000 ticks.
