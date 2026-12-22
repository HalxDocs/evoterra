package main

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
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

// TestGoldenArtifactsReproduce pins the recorded experiment artifacts:
// seed 481029 · 500 ticks · balanced-meadow must regenerate byte-identically.
// This is the reproducibility promise from the README, enforced by CI.
func TestGoldenArtifactsReproduce(t *testing.T) {
	cases := []struct{ format, file string }{
		{"csv", "testdata/balanced-meadow-481029-500.csv"},
		{"json", "testdata/balanced-meadow-481029-500.json"},
	}
	for _, tc := range cases {
		var out bytes.Buffer
		if err := cmdDemo([]string{"--seed", "481029", "--ticks", "500", "--preset", "balanced-meadow", "--format", tc.format}, &out); err != nil {
			t.Fatalf("%s: demo failed: %v", tc.format, err)
		}
		want, err := os.ReadFile("../../" + tc.file)
		if err != nil {
			t.Fatalf("read golden %s: %v", tc.file, err)
		}
		if !bytes.Equal(out.Bytes(), want) {
			t.Fatalf("%s output diverged from %s: the engine is no longer reproducible for this seed/config (or the golden needs an intentional update)", tc.format, tc.file)
		}
	}
}

func TestNewServerHasDefensiveTimeouts(t *testing.T) {
	srv := newServer("127.0.0.1:0", http.NewServeMux(), context.Background())
	if srv.ReadHeaderTimeout <= 0 {
		t.Fatal("ReadHeaderTimeout must be set (slowloris protection)")
	}
	if srv.ReadTimeout <= 0 {
		t.Fatal("ReadTimeout must be set")
	}
	if srv.IdleTimeout <= 0 {
		t.Fatal("IdleTimeout must be set")
	}
	if srv.WriteTimeout != 0 {
		t.Fatal("WriteTimeout must stay 0: the SSE stream is long-lived by design")
	}
	if srv.Addr != "127.0.0.1:0" {
		t.Fatalf("addr not applied: %q", srv.Addr)
	}
}

// TestServeShutsDownGracefully starts the real server on an ephemeral port and
// cancels its context, expecting a clean nil return (graceful shutdown).
func TestServeShutsDownGracefully(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	dbPath := t.TempDir() + "/serve.db"
	start := time.Now()
	err := serve(ctx, []string{"--addr", "127.0.0.1:0", "--db", dbPath, "--web", t.TempDir()})
	if err != nil {
		t.Fatalf("serve returned %v, want nil after shutdown", err)
	}
	if elapsed := time.Since(start); elapsed > 5*time.Second {
		t.Fatalf("shutdown took %v", elapsed)
	}
}

func TestRunCLIDispatchAndExitCodes(t *testing.T) {
	exec := func(args ...string) (code int, stdout, stderr string) {
		var out, errBuf bytes.Buffer
		code = runCLI(args, strings.NewReader(""), &out, &errBuf)
		return code, out.String(), errBuf.String()
	}

	code, out, _ := exec("version")
	if code != 0 || !strings.Contains(out, "evoterra-engine/") {
		t.Fatalf("version: code=%d out=%q", code, out)
	}

	if code, _, stderr := exec(); code != 2 || !strings.Contains(stderr, "Usage:") {
		t.Fatalf("no args: code=%d stderr=%q", code, stderr)
	}
	if code, _, stderr := exec("nonsense"); code != 2 || !strings.Contains(stderr, `unknown command "nonsense"`) {
		t.Fatalf("unknown command: code=%d stderr=%q", code, stderr)
	}

	if code, out, _ := exec("demo", "--ticks", "5", "--seed", "1"); code != 0 || !strings.Contains(out, "EvoTerra demo") {
		t.Fatalf("demo: code=%d out=%q", code, out)
	}
	if code, _, stderr := exec("demo", "--preset", "nope"); code != 1 || !strings.Contains(stderr, "unknown preset") {
		t.Fatalf("demo error: code=%d stderr=%q", code, stderr)
	}
	if code, _, stderr := exec("inspect"); code != 1 || !strings.Contains(stderr, "error:") {
		t.Fatalf("inspect garbage stdin: code=%d stderr=%q", code, stderr)
	}
	if code, out, _ := exec("sweep", "--seeds", "1", "--ticks", "5"); code != 0 || !strings.Contains(out, "sweep preset=") {
		t.Fatalf("sweep: code=%d out=%q", code, out)
	}
}
