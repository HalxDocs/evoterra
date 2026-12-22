package main

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/HalxDocs/evoterra/internal/simulation"
)

// stateDoc produces a real exported state document for inspection tests.
func stateDoc(t *testing.T) []byte {
	t.Helper()
	w, err := simulation.NewWorld(321, simulation.DefaultWorldConfig())
	if err != nil {
		t.Fatalf("world: %v", err)
	}
	for i := 0; i < 50; i++ {
		w.TickOnce()
	}
	data, err := w.MarshalSnapshot()
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	return data
}

func TestInspectTextFromFileAndStdin(t *testing.T) {
	doc := stateDoc(t)
	path := t.TempDir() + "/state.json"
	if err := os.WriteFile(path, doc, 0o644); err != nil {
		t.Fatal(err)
	}

	var out bytes.Buffer
	if err := cmdInspect([]string{path}, strings.NewReader(""), &out); err != nil {
		t.Fatalf("inspect file: %v", err)
	}
	text := out.String()
	for _, want := range []string{"EvoTerra state", "seed=321", "tick=50", "population=", "species=", "hash="} {
		if !strings.Contains(text, want) {
			t.Fatalf("text output missing %q:\n%s", want, text)
		}
	}

	out.Reset()
	if err := cmdInspect(nil, bytes.NewReader(doc), &out); err != nil {
		t.Fatalf("inspect stdin: %v", err)
	}
	if !strings.Contains(out.String(), "tick=50") {
		t.Fatalf("stdin output wrong:\n%s", out.String())
	}
}

func TestInspectJSON(t *testing.T) {
	var out bytes.Buffer
	if err := cmdInspect([]string{"--format", "json"}, bytes.NewReader(stateDoc(t)), &out); err != nil {
		t.Fatalf("inspect json: %v", err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(out.Bytes(), &decoded); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if decoded["tick"].(float64) != 50 || decoded["seed"].(float64) != 321 {
		t.Fatalf("unexpected summary: %+v", decoded)
	}
	if decoded["hash"].(string) == "" || decoded["engine"] != simulation.EngineVersion {
		t.Fatalf("missing hash/engine: %+v", decoded)
	}
}

func TestInspectRejectsInvalidInput(t *testing.T) {
	var out bytes.Buffer
	if err := cmdInspect(nil, strings.NewReader("not a state document"), &out); err == nil {
		t.Fatal("garbage must be rejected")
	}
	if err := cmdInspect([]string{"--format", "xml"}, bytes.NewReader(stateDoc(t)), &out); err == nil {
		t.Fatal("unknown format must be rejected")
	}
	if err := cmdInspect([]string{"/nonexistent/state.json"}, strings.NewReader(""), &out); err == nil {
		t.Fatal("missing file must error")
	}
	if err := cmdInspect(nil, bytes.NewReader(make([]byte, maxStateFileBytes+1)), &out); err == nil {
		t.Fatal("oversized input must be rejected")
	}
}
