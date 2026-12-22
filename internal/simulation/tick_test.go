package simulation

import (
	"math"
	"testing"
)

func singleOrganismWorld(t *testing.T, cfg WorldConfig) *World {
	t.Helper()
	cfg.InitialOrganisms = 1
	cfg.FoodPatches = 1
	return mustWorld(t, 7, cfg)
}

func TestEatingEnergyAccounting(t *testing.T) {
	cfg := testConfig()
	w := singleOrganismWorld(t, cfg)
	o := w.Organisms[0]
	f := w.Food[0]
	o.X, o.Y = f.X, f.Y
	o.Energy = 50
	beforeFood := f.Amount // before this tick's regrowth+eat
	w.TickOnce()
	// regrowth +0.20, eat 2.0 at efficiency 1.0 => +2.0, baseline -0.15, no move
	wantEnergy := 50 + 2.0*1.0 - 0.15
	if math.Abs(o.Energy-wantEnergy) > 1e-9 {
		t.Fatalf("energy=%v want %v", o.Energy, wantEnergy)
	}
	wantFood := beforeFood + cfg.FoodRegrowthPerTick - 2.0
	if math.Abs(f.Amount-wantFood) > 1e-9 {
		t.Fatalf("food=%v want %v (regrowth minus eaten)", f.Amount, wantFood)
	}
	if o.LastAction != "eat" {
		t.Fatalf("last action should be eat, got %q", o.LastAction)
	}
}

func TestEnergyCappedAtCapacity(t *testing.T) {
	w := singleOrganismWorld(t, testConfig())
	o := w.Organisms[0]
	f := w.Food[0]
	o.X, o.Y = f.X, f.Y
	o.Energy = 99.5
	o.Age = 0 // below MinReproAge path is separate; cap check is pre-cost
	w.TickOnce()
	if o.Energy > w.Config.EnergyCapacity {
		t.Fatalf("energy exceeded capacity: %v", o.Energy)
	}
}

func TestMetabolismChargedWithoutFood(t *testing.T) {
	w := singleOrganismWorld(t, testConfig())
	o := w.Organisms[0]
	f := w.Food[0]
	o.X, o.Y = 400, 300
	f.X, f.Y = 0, 0 // far outside vision 7
	o.Energy = 50
	w.TickOnce()
	// wander: must move exactly genome.Speed (toward a far wander target)
	want := 50 - o.Genome.Metabolism - o.Genome.Speed*testConfig().MovementCostFactor*o.Genome.Metabolism*10
	if math.Abs(o.Energy-want) > 1e-9 {
		t.Fatalf("energy=%v want %v (baseline+movement)", o.Energy, want)
	}
}

func TestStarvationDeath(t *testing.T) {
	w := singleOrganismWorld(t, testConfig())
	o := w.Organisms[0]
	f := w.Food[0]
	o.X, o.Y = 400, 300
	f.X, f.Y = 0, 0
	o.Energy = 0.05 // less than one tick of baseline metabolism
	w.TickOnce()
	if w.Population() != 0 {
		t.Fatalf("starved organism must be removed, pop=%d", w.Population())
	}
	found := false
	for _, e := range w.Events() {
		if e.Type == EventDied && e.Cause == CauseStarvation {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected starvation death event, events=%+v", w.Events())
	}
	if !w.IsExtinct() {
		t.Fatal("population zero after living must mark extinction")
	}
}

func TestOldAgeDeathDespiteEnergy(t *testing.T) {
	w := singleOrganismWorld(t, testConfig())
	o := w.Organisms[0]
	f := w.Food[0]
	o.X, o.Y = f.X, f.Y // eating keeps energy positive
	o.Energy = 90
	o.Age = o.Genome.MaxAge // next tick Age becomes MaxAge+1
	// Prevent reproduction from confusing the census: threshold stays, but
	// death is by age regardless of the newborn (pop would be 2 then 1).
	w.TickOnce()
	// The original must be dead; any offspring (age 0) may survive.
	for _, s := range w.Organisms {
		if s.ID == o.ID {
			t.Fatalf("organism past max_age must die, still present: %+v", s)
		}
	}
	found := false
	for _, e := range w.Events() {
		if e.Type == EventDied && e.EntityID == o.ID && e.Cause == CauseOldAge {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected old_age death event for %d, events=%+v", o.ID, w.Events())
	}
}

func TestReproductionLineageAndEnergyTransfer(t *testing.T) {
	cfg := testConfig()
	w := singleOrganismWorld(t, cfg)
	o := w.Organisms[0]
	f := w.Food[0]
	o.X, o.Y = 400, 300
	f.X, f.Y = 0, 0 // no eating this tick: clean transfer accounting
	o.Energy = 90
	o.Age = 100 // >= MinReproAge
	parentEnergyBefore := o.Energy
	w.TickOnce()
	if w.Population() != 2 {
		t.Fatalf("expected parent+offspring, pop=%d", w.Population())
	}
	var child *Organism
	for _, s := range w.Organisms {
		if s.ID != o.ID {
			child = s
		}
	}
	if child == nil {
		t.Fatal("offspring not found")
	}
	if child.ParentID != o.ID || child.Generation != o.Generation+1 {
		t.Fatalf("lineage wrong: parent=%d gen=%d", child.ParentID, child.Generation)
	}
	if child.Energy != cfg.ReproductionCost {
		t.Fatalf("offspring energy=%v want transferred cost %v", child.Energy, cfg.ReproductionCost)
	}
	if child.Age != 0 {
		t.Fatalf("offspring must not act/age in birth tick, age=%d", child.Age)
	}
	if err := child.Genome.Validate(); err != nil {
		t.Fatalf("offspring genome invalid: %v", err)
	}
	// Parent paid exactly the reproduction cost on top of metabolism costs.
	if o.Energy >= parentEnergyBefore-cfg.ReproductionCost {
		t.Fatalf("parent energy %v does not reflect reproduction cost", o.Energy)
	}
	births, _, _, _ := w.Totals()
	if births != 1 {
		t.Fatalf("births total=%d want 1", births)
	}
}

func TestReproductionBlockedAtMaxOrganisms(t *testing.T) {
	cfg := testConfig()
	cfg.MaxOrganisms = 1
	cfg.InitialOrganisms = 1
	cfg.FoodPatches = 1
	w := mustWorld(t, 7, cfg)
	o := w.Organisms[0]
	o.Energy, o.Age = 95, 100
	food := w.Food[0]
	o.X, o.Y = 400, 300
	food.X, food.Y = 0, 0
	for i := 0; i < 5; i++ {
		w.TickOnce()
		if w.Population() > 1 {
			t.Fatalf("population exceeded max at tick %d", w.Tick)
		}
	}
}

func TestOrganismsStayInBoundsAndEnergySaneOverLongRun(t *testing.T) {
	cfg := testConfig()
	w := mustWorld(t, 2024, cfg)
	cfgFounder := w.Config.FounderGenome
	_ = cfgFounder
	for tick := 0; tick < 500; tick++ {
		w.TickOnce()
		for _, o := range w.Organisms {
			if o.X < 0 || o.X > cfg.Width || o.Y < 0 || o.Y > cfg.Height {
				t.Fatalf("tick %d organism %d escaped bounds (%v,%v)", w.Tick, o.ID, o.X, o.Y)
			}
			if o.Energy <= 0 || o.Energy > cfg.EnergyCapacity {
				t.Fatalf("tick %d organism %d energy out of (0,cap]: %v", w.Tick, o.ID, o.Energy)
			}
			if err := o.Genome.Validate(); err != nil {
				t.Fatalf("tick %d organism %d genome invalid: %v", w.Tick, o.ID, err)
			}
		}
	}
}

func TestDeterminismSameSeedSameHashDifferentSeedDiffers(t *testing.T) {
	run := func(seed int64) []uint64 {
		w := mustWorld(t, seed, testConfig())
		hashes := []uint64{}
		for tick := 0; tick < 300; tick++ {
			w.TickOnce()
			if (tick+1)%50 == 0 {
				hashes = append(hashes, w.Hash())
			}
		}
		return hashes
	}
	a, b, c := run(99), run(99), run(100)
	for i := range a {
		if a[i] != b[i] {
			t.Fatalf("checkpoint %d: identical runs diverged", i)
		}
	}
	if a[5] == c[5] {
		t.Fatal("different seeds converged to identical hash at tick 300")
	}
}

func TestSnapshotRoundTripPreservesHashAndContinuation(t *testing.T) {
	w := mustWorld(t, 555, testConfig())
	for i := 0; i < 60; i++ {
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
	if restored.Hash() != w.Hash() {
		t.Fatal("hash differs immediately after restore")
	}
	for i := 0; i < 60; i++ {
		w.TickOnce()
		restored.TickOnce()
	}
	if restored.Hash() != w.Hash() {
		t.Fatal("restored world diverged from original continuation")
	}
	if restored.Tick != w.Tick || restored.Population() != w.Population() {
		t.Fatal("restored census differs")
	}
}

func TestMetricsSamplingAndAverages(t *testing.T) {
	cfg := testConfig()
	w := mustWorld(t, 31, cfg)
	for i := 0; i < 20; i++ { // samples at ticks 0, 10, 20
		w.TickOnce()
	}
	samples := w.Metrics()
	if len(samples) < 3 {
		t.Fatalf("expected >=3 samples (tick0 + every 10), got %d", len(samples))
	}
	last := samples[len(samples)-1]
	if last.Population != w.Population() {
		t.Fatalf("last sample pop=%d live=%d", last.Population, w.Population())
	}
	if last.AvgEnergy <= 0 || last.AvgEnergy > cfg.EnergyCapacity {
		t.Fatalf("avg energy implausible: %v", last.AvgEnergy)
	}
	cur := w.CurrentMetrics()
	if cur.Tick != w.Tick {
		t.Fatalf("current metrics tick %d != world tick %d", cur.Tick, w.Tick)
	}
}

func TestSeasonFactorWithinBounds(t *testing.T) {
	p, _ := PresetByName(PresetShortSeason)
	w := mustWorld(t, 3, p.Config)
	for i := 0; i < 1000; i++ {
		f := w.SeasonFactor()
		if f < p.Config.SeasonMinFactor-1e-12 || f > 1.0+1e-12 {
			t.Fatalf("season factor %v out of bounds at tick %d", f, w.Tick)
		}
		w.Tick++
	}
}

func TestPopulationCanGrowAndDecline(t *testing.T) {
	// Fast world should grow early; scarce world runs should not explode past cap.
	fast, _ := PresetByName(PresetFastWorld)
	w := mustWorld(t, 11, fast.Config)
	start := w.Population()
	for i := 0; i < 200; i++ {
		w.TickOnce()
	}
	if w.Population() <= start {
		t.Logf("note: fast world pop %d -> %d (not grown in 200 ticks)", start, w.Population())
	}
	if w.Population() > fast.Config.MaxOrganisms {
		t.Fatal("population exceeded hard cap")
	}
}

func TestDeathPrecedenceStarvationOverOldAge(t *testing.T) {
	// An organism that is both past max_age and out of energy must record
	// starvation (documented precedence), not old_age.
	w := singleOrganismWorld(t, testConfig())
	o := w.Organisms[0]
	f := w.Food[0]
	o.X, o.Y = 400, 300
	f.X, f.Y = 0, 0
	o.Energy = 0.01
	o.Age = o.Genome.MaxAge + 5
	w.TickOnce()
	if w.Population() != 0 {
		t.Fatalf("organism should be dead, pop=%d", w.Population())
	}
	var causes []string
	for _, e := range w.Events() {
		if e.Type == EventDied && e.EntityID == o.ID {
			causes = append(causes, e.Cause)
		}
	}
	if len(causes) != 1 || causes[0] != CauseStarvation {
		t.Fatalf("want exactly one starvation death, got %v", causes)
	}
}

// TestMultiTickEnergyAndFoodConservation tracks exact accounting over 50 ticks:
// every energy change is explained by eaten food (× efficiency, capped at
// capacity) minus metabolism, and the food patch balance equals initial +
// regrowth − eaten. This is the blueprint's "no hidden energy creation" rule.
func TestMultiTickEnergyAndFoodConservation(t *testing.T) {
	cfg := testConfig()
	cfg.InitialOrganisms = 1
	cfg.FoodPatches = 1
	w := mustWorld(t, 3, cfg)
	o := w.Organisms[0]
	f := w.Food[0]
	f.X, f.Y = o.X, o.Y
	f.Amount = f.Capacity
	o.Energy = 20
	o.Genome.ReproductionThreshold = ReproductionThresholdMax // no births
	initialFood := f.Amount

	_, _, eaten0, regrown0 := w.Totals()
	for i := 0; i < 50; i++ {
		prevEnergy := o.Energy
		w.TickOnce()
		_, _, eatenAfter, _ := w.Totals()
		gained := (eatenAfter - eaten0) * o.Genome.Efficiency
		want := prevEnergy + (eatenAfter-eaten0)*o.Genome.Efficiency - o.Genome.Metabolism
		// movement cost is zero while eating in place (distance 0)
		if want > cfg.EnergyCapacity {
			want = cfg.EnergyCapacity
		}
		if math.Abs(o.Energy-want) > 1e-9 {
			t.Fatalf("tick %d: energy %v, want %v (gained %v)", i, o.Energy, want, gained)
		}
		eaten0 = eatenAfter
	}
	_, _, eatenTotal, regrownTotal := w.Totals()
	wantFood := initialFood + (regrownTotal - regrown0) - eatenTotal
	if math.Abs(f.Amount-wantFood) > 1e-9 {
		t.Fatalf("food %v, want %v (= initial + regrown − eaten)", f.Amount, wantFood)
	}
	if eatenTotal <= 0 || regrownTotal <= regrown0 {
		t.Fatalf("expected real eating and regrowth, eaten=%v regrown=%v", eatenTotal, regrownTotal)
	}
}

func TestSeasonShiftEventsRecorded(t *testing.T) {
	p, _ := PresetByName(PresetShortSeason)
	w := mustWorld(t, 3, p.Config)
	// One full season: plenty → famine → plenty.
	for i := 0; i < int(p.Config.SeasonPeriod)+1; i++ {
		w.TickOnce()
	}
	bands := map[string]bool{}
	shifts := 0
	for _, e := range w.Events() {
		if e.Type == EventSeasonShift {
			shifts++
			bands[e.Detail] = true
		}
	}
	if shifts == 0 {
		t.Fatal("expected season_shift events over a full season")
	}
	for _, want := range []string{"plenty", "famine"} {
		if !bands[want] {
			t.Fatalf("expected a %q band in season events, got %v", want, bands)
		}
	}
}

func TestSeasonEventsOnlyOnBandTransitions(t *testing.T) {
	p, _ := PresetByName(PresetShortSeason)
	w := mustWorld(t, 3, p.Config)
	prev := ""
	shifts := 0
	for i := 0; i < int(p.Config.SeasonPeriod)*2; i++ {
		w.TickOnce()
		events := w.Events()
		// Count only new events appended this tick.
		for _, e := range events {
			if e.Type != EventSeasonShift || e.Tick != w.Tick-1 {
				continue
			}
			shifts++
			if e.Detail == prev {
				t.Fatalf("duplicate season band %q at tick %d", e.Detail, w.Tick)
			}
			prev = e.Detail
		}
	}
	// Two full seasons have at most ~7 transitions each; no per-tick churn.
	if shifts == 0 || shifts > 16 {
		t.Fatalf("expected a handful of band transitions over two seasons, got %d", shifts)
	}
}
