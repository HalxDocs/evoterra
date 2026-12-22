package simulation

import (
	"encoding/json"
	"testing"
)

// speciationConfig makes lineage drift fast so splits happen within a test.
func speciationConfig() WorldConfig {
	cfg := DefaultWorldConfig()
	cfg.FounderGenome.MutationRate = 0.25
	cfg.FoodPatches = 300
	cfg.FoodRegrowthPerTick = 2
	cfg.SpeciationThreshold = 0.10
	return cfg
}

func runTicks(w *World, n int) {
	for i := 0; i < n; i++ {
		w.TickOnce()
	}
}

func TestDefaultWorldHasFoundingSpecies(t *testing.T) {
	w := mustWorld(t, 1, DefaultWorldConfig())
	sp := w.Species()
	if len(sp) != 1 || sp[0].ID != "sp-1" || sp[0].ParentID != "" {
		t.Fatalf("expected a single founding species, got %+v", sp)
	}
	if sp[0].FounderGenome != DefaultGenome() {
		t.Fatal("founding species must reference the founder genome")
	}
	if w.SpeciesCount() != 1 {
		t.Fatalf("species count = %d, want 1", w.SpeciesCount())
	}
}

func TestSpeciationDisabledKeepsOneSpecies(t *testing.T) {
	cfg := speciationConfig()
	cfg.SpeciationThreshold = 0
	w := mustWorld(t, 0, cfg)
	runTicks(w, 1000)
	if len(w.Species()) != 1 {
		t.Fatalf("threshold 0 must disable speciation, registered %d", len(w.Species()))
	}
	for _, o := range w.Organisms {
		if o.SpeciesID != "sp-1" {
			t.Fatalf("organism %d has species %q while disabled", o.ID, o.SpeciesID)
		}
	}
}

func TestSpeciationSplitsDriftedLineage(t *testing.T) {
	w := mustWorld(t, 0, speciationConfig())
	splitTick := uint64(0)
	for i := 0; i < 2000 && splitTick == 0; i++ {
		w.TickOnce()
		if len(w.Species()) > 1 {
			splitTick = w.Tick
		}
	}
	if splitTick == 0 {
		t.Fatal("expected speciation within 2000 ticks at max mutation")
	}
	sp := w.Species()
	if len(sp) < 2 {
		t.Fatalf("expected speciation within 1200 ticks at max mutation, got %d species", len(sp))
	}
	// Every new species descends from an existing one and has a valid genome.
	byID := map[string]SpeciesRecord{}
	for _, rec := range sp {
		if err := rec.FounderGenome.Validate(); err != nil {
			t.Fatalf("species %s invalid genome: %v", rec.ID, err)
		}
		byID[rec.ID] = rec
	}
	split := false
	for _, rec := range sp {
		if rec.ParentID != "" {
			if _, ok := byID[rec.ParentID]; !ok {
				t.Fatalf("species %s has unknown parent %q", rec.ID, rec.ParentID)
			}
			split = true
		}
	}
	if !split {
		t.Fatal("expected at least one species with a parent")
	}
	// Living organisms only carry registered labels, and the count matches.
	alive := map[string]bool{}
	for _, o := range w.Organisms {
		alive[o.SpeciesID] = true
		if _, ok := byID[o.SpeciesID]; !ok {
			t.Fatalf("organism %d carries unregistered species %q", o.ID, o.SpeciesID)
		}
	}
	if w.SpeciesCount() != len(alive) {
		t.Fatalf("SpeciesCount %d != distinct living %d", w.SpeciesCount(), len(alive))
	}
	// A speciation event was recorded at the split (checked immediately:
	// the bounded window later evicts it as births and deaths accumulate).
	found := false
	for _, e := range w.Events() {
		// Events are stamped during the tick, before the counter increments.
		if e.Type == EventSpeciation && e.Tick+1 == splitTick {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected a speciation event at tick %d in the log", splitTick)
	}
}

func TestClassifySpeciesJoinsNearestCluster(t *testing.T) {
	w := mustWorld(t, 1, DefaultWorldConfig())
	w.Config.SpeciationThreshold = 0.2
	w.species = []SpeciesRecord{
		{ID: "sp-1", FounderGenome: DefaultGenome()},
		{ID: "sp-2", FounderGenome: Genome{Speed: SpeedMax, Vision: VisionMax, Metabolism: MetabolismMax,
			Efficiency: EfficiencyMax, ReproductionThreshold: ReproductionThresholdMax,
			MaxAge: MaxAgeMax, MutationRate: MutationRateMax}},
	}
	nearTwo := w.species[1].FounderGenome
	nearTwo.Speed -= 0.05
	if got := w.classifySpecies("sp-1", nearTwo); got != "sp-2" {
		t.Fatalf("genome nearest sp-2 joined %q", got)
	}
	mid := DefaultGenome()
	if got := w.classifySpecies("sp-1", mid); got != "sp-1" {
		t.Fatalf("genome nearest sp-1 joined %q", got)
	}
}

func TestSpeciesRegistryCapInherits(t *testing.T) {
	w := mustWorld(t, 1, DefaultWorldConfig())
	w.Config.SpeciationThreshold = 0.05
	w.species = make([]SpeciesRecord, 0, MaxSpecies)
	w.species = append(w.species, SpeciesRecord{ID: "sp-1", FounderGenome: DefaultGenome()})
	for i := 1; i < MaxSpecies; i++ {
		w.species = append(w.species, SpeciesRecord{ID: "cap-" + itoa(i), FounderGenome: DefaultGenome()})
	}
	far := Genome{Speed: SpeedMax, Vision: VisionMax, Metabolism: MetabolismMax, Efficiency: EfficiencyMax,
		ReproductionThreshold: ReproductionThresholdMax, MaxAge: MaxAgeMax, MutationRate: MutationRateMax}
	if got := w.classifySpecies("sp-1", far); got != "sp-1" {
		t.Fatalf("at the registry cap the parent label must be inherited, got %q", got)
	}
	if len(w.Species()) != MaxSpecies {
		t.Fatalf("registry grew past the cap: %d", len(w.Species()))
	}
}

func TestSnapshotPreservesSpeciesRegistry(t *testing.T) {
	w := mustWorld(t, 0, speciationConfig())
	runTicks(w, 1200)
	before := w.Species()
	data, err := w.MarshalSnapshot()
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	restored, err := UnmarshalSnapshot(data)
	if err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	after := restored.Species()
	if len(after) != len(before) {
		t.Fatalf("species lost: %d -> %d", len(before), len(after))
	}
	for i := range before {
		if before[i].ID != after[i].ID || before[i].FounderGenome != after[i].FounderGenome {
			t.Fatalf("species %d changed: %+v -> %+v", i, before[i], after[i])
		}
	}
	// Continuation must stay identical.
	runTicks(w, 50)
	runTicks(restored, 50)
	if w.Hash() != restored.Hash() {
		t.Fatal("restored world diverged after snapshot")
	}
}

func TestSnapshotRejectsInvalidSpecies(t *testing.T) {
	mutate := func(fn func(m map[string]any)) []byte {
		w := mustWorld(t, 1, DefaultWorldConfig())
		data, _ := w.MarshalSnapshot()
		var m map[string]any
		_ = json.Unmarshal(data, &m)
		fn(m)
		out, _ := json.Marshal(m)
		return out
	}
	cases := map[string][]byte{
		"duplicate id": mutate(func(m map[string]any) {
			sp := m["species"].([]any)
			m["species"] = append(sp, sp[0])
		}),
		"invalid genome": mutate(func(m map[string]any) {
			sp := m["species"].([]any)
			sp[0].(map[string]any)["founder_genome"].(map[string]any)["speed"] = 99.0
		}),
	}
	for name, data := range cases {
		if _, err := UnmarshalSnapshot(data); err == nil {
			t.Fatalf("%s: expected rejection", name)
		}
	}
}

func TestLegacySnapshotWithoutSpeciesStillLoads(t *testing.T) {
	w := mustWorld(t, 2, DefaultWorldConfig())
	data, _ := w.MarshalSnapshot()
	var m map[string]any
	_ = json.Unmarshal(data, &m)
	delete(m, "species")
	delete(m, "next_species_id")
	legacy, _ := json.Marshal(m)
	restored, err := UnmarshalSnapshot(legacy)
	if err != nil {
		t.Fatalf("legacy snapshot must stay loadable: %v", err)
	}
	if sp := restored.Species(); len(sp) != 1 || sp[0].ID != "sp-1" {
		t.Fatalf("legacy snapshot must rebuild the founding species, got %+v", sp)
	}
}
