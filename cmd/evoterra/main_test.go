package main

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"strings"
	"testing"
)

func TestDemoTextOutput(t *testing.T) {
	var out bytes.Buffer
	if err := cmdDemo([]string{"--seed", "7", "--ticks", "40", "--preset", "fast-world"}, &out); err != nil {
		t.Fatalf("demo: %v", err)
	}
	text := out.String()
	for _, want := range []string{"EvoTerra demo", "preset=fast-world", "seed=7", "population=", "hash="} {
		if !strings.Contains(text, want) {
			t.Fatalf("text output missing %q:\n%s", want, text)
		}
	}
}

func TestDemoJSONOutput(t *testing.T) {
	var out bytes.Buffer
	if err := cmdDemo([]string{"--seed", "7", "--ticks", "30", "--format", "json"}, &out); err != nil {
		t.Fatalf("demo json: %v", err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(out.Bytes(), &decoded); err != nil {
		t.Fatalf("json output invalid: %v", err)
	}
	for _, key := range []string{"preset", "seed", "tick", "engine", "hash", "metrics"} {
		if _, ok := decoded[key]; !ok {
			t.Fatalf("json output missing %q", key)
		}
	}
}

func TestDemoCSVOutput(t *testing.T) {
	var out bytes.Buffer
	if err := cmdDemo([]string{"--seed", "7", "--ticks", "30", "--format", "csv"}, &out); err != nil {
		t.Fatalf("demo csv: %v", err)
	}
	rows, err := csv.NewReader(&out).ReadAll()
	if err != nil {
		t.Fatalf("csv invalid: %v", err)
	}
	if len(rows) < 3 {
		t.Fatalf("expected header + samples, got %d rows", len(rows))
	}
	if rows[0][0] != "tick" || rows[0][1] != "population" {
		t.Fatalf("unexpected header: %v", rows[0])
	}
	if len(rows[1]) != len(rows[0]) {
		t.Fatal("ragged csv row")
	}
}

func TestDemoRejectsBadFlags(t *testing.T) {
	cases := [][]string{
		{"--ticks", "-1"},
		{"--preset", "nope"},
		{"--format", "xml"},
	}
	for _, args := range cases {
		var out bytes.Buffer
		if err := cmdDemo(args, &out); err == nil {
			t.Fatalf("args %v: expected error", args)
		}
	}
}

func TestDemoDeterministicOutput(t *testing.T) {
	run := func() string {
		var out bytes.Buffer
		_ = cmdDemo([]string{"--seed", "99", "--ticks", "20"}, &out)
		return out.String()
	}
	if a, b := run(), run(); a != b {
		t.Fatalf("same seed must print identical output:\n%s\nvs\n%s", a, b)
	}
}
