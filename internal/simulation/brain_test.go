package simulation

import (
	"encoding/json"
	"math"
	"testing"
)

func neuralConfig() WorldConfig {
	cfg := DefaultWorldConfig()
	cfg.NeuralControllers = true
	return cfg
}

func TestNeuralFoundersHaveBrains(t *testing.T) {
	w := mustWorld(t, 1, neuralConfig())
	for _, o := range w.Organisms {
		if len(o.Brain) != BrainWeights {
			t.Fatalf("organism %d brain has %d weights, want %d", o.ID, len(o.Brain), BrainWeights)
		}
		for _, weight := range o.Brain {
			if weight < BrainWeightMin || weight > BrainWeightMax {
				t.Fatalf("weight %v outside range", weight)
			}
		}
	}
	// Rules mode stays brain-free and bit-identical.
	plain := mustWorld(t, 1, DefaultWorldConfig())
	for _, o := range plain.Organisms {
		if o.Brain != nil {
			t.Fatalf("rules-mode organism %d must have no brain", o.ID)
		}
	}
}

func TestNeuralModeIsDeterministic(t *testing.T) {
	run := func() []uint64 {
		w := mustWorld(t, 55, neuralConfig())
		hashes := []uint64{}
		for i := 0; i < 120; i++ {
			w.TickOnce()
			if (i+1)%40 == 0 {
				hashes = append(hashes, w.Hash())
			}
		}
		return hashes
	}
	a, b := run(), run()
	for i := range a {
		if a[i] != b[i] {
			t.Fatalf("neural runs diverged at checkpoint %d", i)
		}
	}
}

func TestMutateBrainDeterministicAndClamped(t *testing.T) {
	parent := make([]float64, BrainWeights)
	for i := range parent {
		parent[i] = BrainWeightMax
	}
	a := mutateBrain(parent, MutationRateMax, NewRNG(3))
	b := mutateBrain(parent, MutationRateMax, NewRNG(3))
	for i := range a {
		if a[i] != b[i] {
			t.Fatalf("weight %d not deterministic: %v vs %v", i, a[i], b[i])
		}
		if a[i] < BrainWeightMin || a[i] > BrainWeightMax {
			t.Fatalf("weight %d out of range: %v", i, a[i])
		}
	}
	unchanged := mutateBrain(parent, 0, NewRNG(3))
	for i := range unchanged {
		if unchanged[i] != parent[i] {
			t.Fatalf("zero rate must copy exactly, weight %d changed", i)
		}
	}
}

func TestBrainControlsMovement(t *testing.T) {
	cfg := neuralConfig()
	cfg.InitialOrganisms = 1
	cfg.FoodPatches = 1
	w := mustWorld(t, 2, cfg)
	o := w.Organisms[0]
	f := w.Food[0]
	f.X, f.Y = 0, 0 // nothing in sight: direction inputs are zero
	o.X, o.Y = 400, 300
	o.Heading = 0
	o.Brain = make([]float64, BrainWeights)
	o.Brain[BrainInputs+0] = 3 // thrust bias only: sigmoid(3) of max speed

	wantThrust := sigmoid(3) * o.Genome.Speed
	w.TickOnce()
	moved := math.Hypot(o.X-400, o.Y-300)
	if math.Abs(moved-wantThrust) > 1e-9 {
		t.Fatalf("moved %v, want thrust %v", moved, wantThrust)
	}
	if o.Heading != 0 {
		t.Fatalf("zero turn weights must keep heading, got %v", o.Heading)
	}
	if o.LastAction != "brain" {
		t.Fatalf("last action = %q, want brain", o.LastAction)
	}
}

func TestNeuralBrainInheritedOnReproduction(t *testing.T) {
	cfg := neuralConfig()
	cfg.InitialOrganisms = 1
	cfg.FoodPatches = 1
	w := mustWorld(t, 4, cfg)
	o := w.Organisms[0]
	f := w.Food[0]
	f.X, f.Y = 0, 0
	o.Energy = 95
	o.Age = 200
	w.TickOnce()
	var child *Organism
	for _, c := range w.Organisms {
		if c.ParentID == o.ID {
			child = c
		}
	}
	if child == nil {
		t.Fatal("expected reproduction")
	}
	if len(child.Brain) != BrainWeights {
		t.Fatalf("child brain has %d weights", len(child.Brain))
	}
	for _, weight := range child.Brain {
		if weight < BrainWeightMin || weight > BrainWeightMax {
			t.Fatalf("child weight out of range: %v", weight)
		}
	}
}

func TestSnapshotPreservesBrain(t *testing.T) {
	w := mustWorld(t, 8, neuralConfig())
	for i := 0; i < 40; i++ {
		w.TickOnce()
	}
	data, err := w.MarshalSnapshot()
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	restored, err := UnmarshalSnapshot(data)
	if err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if restored.Organisms[0].Brain == nil {
		t.Fatal("brain lost in snapshot")
	}
	for i := 0; i < 25; i++ {
		w.TickOnce()
		restored.TickOnce()
	}
	if w.Hash() != restored.Hash() {
		t.Fatal("restored neural world diverged")
	}
}

func TestSnapshotRejectsInvalidBrain(t *testing.T) {
	mutate := func(fn func(org map[string]any)) []byte {
		w := mustWorld(t, 1, neuralConfig())
		data, _ := w.MarshalSnapshot()
		var m map[string]any
		_ = json.Unmarshal(data, &m)
		fn(m["organisms"].([]any)[0].(map[string]any))
		out, _ := json.Marshal(m)
		return out
	}
	cases := map[string][]byte{
		"wrong length":        mutate(func(o map[string]any) { o["brain"] = []float64{1, 2, 3} }),
		"weight out of range": mutate(func(o map[string]any) { o["brain"].([]any)[0] = 1e9 }),
	}
	for name, data := range cases {
		if _, err := UnmarshalSnapshot(data); err == nil {
			t.Fatalf("%s: expected rejection", name)
		}
	}
}

func TestNeuralPresetIsValidAndDistinct(t *testing.T) {
	p, ok := PresetByName(PresetNeuralControllers)
	if !ok || !p.Config.NeuralControllers {
		t.Fatalf("neural preset missing or not neural: %+v", p)
	}
	if err := p.Config.Validate(); err != nil {
		t.Fatalf("neural preset invalid: %v", err)
	}
	a := mustWorld(t, 9, p.Config)
	b := mustWorld(t, 9, DefaultWorldConfig())
	for i := 0; i < 50; i++ {
		a.TickOnce()
		b.TickOnce()
	}
	if a.Hash() == b.Hash() {
		t.Fatal("neural preset must change the trajectory from rules mode")
	}
}
