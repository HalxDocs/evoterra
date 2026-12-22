package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRunPrintsMonitoredTicks(t *testing.T) {
	var out bytes.Buffer
	if err := run(&out); err != nil {
		t.Fatalf("run: %v", err)
	}
	text := out.String()
	for _, want := range []string{"tick  250", "tick  500", "tick  750", "tick 1000", "final hash"} {
		if !strings.Contains(text, want) {
			t.Fatalf("output missing %q:\n%s", want, text)
		}
	}
	// Deterministic: same seed and config print the same final hash.
	var again bytes.Buffer
	if err := run(&again); err != nil {
		t.Fatalf("run again: %v", err)
	}
	if out.String() != again.String() {
		t.Fatal("example output must be deterministic")
	}
}
