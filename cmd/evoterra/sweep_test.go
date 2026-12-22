package main

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"github.com/HalxDocs/evoterra/internal/simulation"
	"os"
	"strings"
	"testing"
)

func TestSweepTableOutput(t *testing.T) {
	var out bytes.Buffer
	if err := cmdSweep([]string{"--seeds", "3", "--ticks", "30", "--preset", "fast-world"}, &out); err != nil {
		t.Fatalf("sweep: %v", err)
	}
	text := out.String()
	for _, want := range []string{"sweep preset=fast-world", "seed", "pop", "mean pop=", "extinctions="} {
		if !strings.Contains(text, want) {
			t.Fatalf("table output missing %q:\n%s", want, text)
		}
	}
	if got := strings.Count(text, "\n"); got < 3+3 {
		t.Fatalf("expected header + 3 rows + summary, got %d lines", got)
	}
}

func TestSweepJSONAggregates(t *testing.T) {
	var out bytes.Buffer
	if err := cmdSweep([]string{"--seeds", "4", "--ticks", "25", "--first-seed", "10", "--format", "json"}, &out); err != nil {
		t.Fatalf("sweep json: %v", err)
	}
	var decoded struct {
		Summary simulation.SweepSummary `json:"summary"`
		Runs    []simulation.SweepRow   `json:"runs"`
	}
	if err := json.Unmarshal(out.Bytes(), &decoded); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if len(decoded.Runs) != 4 || decoded.Summary.Seeds != 4 {
		t.Fatalf("expected 4 runs, got %d (summary %d)", len(decoded.Runs), decoded.Summary.Seeds)
	}
	if decoded.Runs[0].Seed != 10 || decoded.Runs[3].Seed != 13 {
		t.Fatalf("seeds must be consecutive from first-seed: %d..%d", decoded.Runs[0].Seed, decoded.Runs[3].Seed)
	}
	if decoded.Summary.MeanPopulation < 0 {
		t.Fatal("mean population must be non-negative")
	}
}

func TestSweepCSVRows(t *testing.T) {
	var out bytes.Buffer
	if err := cmdSweep([]string{"--seeds", "2", "--ticks", "10", "--format", "csv"}, &out); err != nil {
		t.Fatalf("sweep csv: %v", err)
	}
	rows, err := csv.NewReader(&out).ReadAll()
	if err != nil {
		t.Fatalf("invalid csv: %v", err)
	}
	if len(rows) != 3 || rows[0][0] != "seed" {
		t.Fatalf("expected header + 2 rows, got %d", len(rows))
	}
}

func TestSweepDeterministic(t *testing.T) {
	run := func() string {
		var out bytes.Buffer
		_ = cmdSweep([]string{"--seeds", "3", "--ticks", "40"}, &out)
		return out.String()
	}
	if a, b := run(), run(); a != b {
		t.Fatalf("same sweep must print identically:\n%s\nvs\n%s", a, b)
	}
}

func TestSweepRejectsBadFlags(t *testing.T) {
	cases := [][]string{
		{"--seeds", "0"},
		{"--seeds", "1001"},
		{"--ticks", "-1"},
		{"--preset", "nope"},
		{"--format", "yaml"},
	}
	for _, args := range cases {
		var out bytes.Buffer
		if err := cmdSweep(args, &out); err == nil {
			t.Fatalf("args %v: expected error", args)
		}
	}
}

func TestSweepConfigFile(t *testing.T) {
	dir := t.TempDir()
	cfg := simulation.DefaultWorldConfig()
	cfg.InitialOrganisms = 0
	data, _ := json.Marshal(cfg)
	path := dir + "/config.json"
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := cmdSweep([]string{"--seeds", "2", "--ticks", "5", "--config-file", path, "--format", "json"}, &out); err != nil {
		t.Fatalf("sweep with config: %v", err)
	}
	var decoded struct {
		Runs []simulation.SweepRow `json:"runs"`
	}
	if err := json.Unmarshal(out.Bytes(), &decoded); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	for _, r := range decoded.Runs {
		if r.Population != 0 {
			t.Fatalf("empty-world config not applied: %+v", r)
		}
	}

	// Invalid JSON and oversized files are rejected.
	if err := os.WriteFile(path, []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := cmdSweep([]string{"--config-file", path}, &bytes.Buffer{}); err == nil {
		t.Fatal("invalid config JSON must be rejected")
	}
	big := make([]byte, 2<<20)
	for i := range big {
		big[i] = 'x'
	}
	if err := os.WriteFile(path, big, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := cmdSweep([]string{"--config-file", path}, &bytes.Buffer{}); err == nil {
		t.Fatal("oversized config file must be rejected")
	}
	if err := cmdSweep([]string{"--config-file", dir + "/missing.json"}, &bytes.Buffer{}); err == nil {
		t.Fatal("missing config file must error")
	}
}
