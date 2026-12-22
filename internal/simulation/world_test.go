package simulation

import "testing"

func testConfig() WorldConfig { return DefaultWorldConfig() }

func mustWorld(t *testing.T, seed int64, cfg WorldConfig) *World {
	t.Helper()
	w, err := NewWorld(seed, cfg)
	if err != nil {
		t.Fatalf("NewWorld: %v", err)
	}
	return w
}

func TestWorldInitCountsAndBounds(t *testing.T) {
	cfg := testConfig()
	w := mustWorld(t, 481029, cfg)
	if len(w.Organisms) != cfg.InitialOrganisms {
		t.Fatalf("organisms=%d want %d", len(w.Organisms), cfg.InitialOrganisms)
	}
	if len(w.Food) != cfg.FoodPatches {
		t.Fatalf("food=%d want %d", len(w.Food), cfg.FoodPatches)
	}
	if w.Tick != 0 || w.Seed != 481029 {
		t.Fatalf("tick/seed wrong: %d/%d", w.Tick, w.Seed)
	}
	for _, o := range w.Organisms {
		if o.X < 0 || o.X > cfg.Width || o.Y < 0 || o.Y > cfg.Height {
			t.Fatalf("organism %d out of bounds (%v,%v)", o.ID, o.X, o.Y)
		}
		if o.Energy != cfg.StartEnergy || o.ParentID != 0 || o.Generation != 0 {
			t.Fatalf("founder %d wrong state: %+v", o.ID, o)
		}
	}
}

func TestWorldInitDeterministic(t *testing.T) {
	a := mustWorld(t, 42, testConfig())
	b := mustWorld(t, 42, testConfig())
	if a.Hash() != b.Hash() {
		t.Fatal("identical seed+config must hash identically at init")
	}
	c := mustWorld(t, 43, testConfig())
	if a.Hash() == c.Hash() {
		t.Fatal("different seeds must (with overwhelming probability) hash differently")
	}
}

func TestWorldConfigValidation(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(c *WorldConfig)
	}{
		{"width too small", func(c *WorldConfig) { c.Width = 10 }},
		{"width too large", func(c *WorldConfig) { c.Width = 99999 }},
		{"height zero", func(c *WorldConfig) { c.Height = 0 }},
		{"negative organisms", func(c *WorldConfig) { c.InitialOrganisms = -1 }},
		{"too many initial", func(c *WorldConfig) { c.InitialOrganisms = MaxInitialOrganisms + 1 }},
		{"max organisms over cap", func(c *WorldConfig) { c.MaxOrganisms = MaxOrganismsCap + 1 }},
		{"initial exceeds max", func(c *WorldConfig) { c.MaxOrganisms = 10 }},
		{"no food patches", func(c *WorldConfig) { c.FoodPatches = 0 }},
		{"too many food patches", func(c *WorldConfig) { c.FoodPatches = MaxFoodPatches + 1 }},
		{"start energy over capacity", func(c *WorldConfig) { c.StartEnergy = c.EnergyCapacity + 1 }},
		{"reproduction cost equals capacity", func(c *WorldConfig) { c.ReproductionCost = c.EnergyCapacity }},
		{"bad founder genome", func(c *WorldConfig) { c.FounderGenome.Speed = 99 }},
		{"metrics every zero", func(c *WorldConfig) { c.MetricsEveryNTicks = 0 }},
	}
	for _, tc := range cases {
		cfg := testConfig()
		tc.mutate(&cfg)
		if err := cfg.Validate(); err == nil {
			t.Fatalf("%s: expected validation error", tc.name)
		}
		if _, err := NewWorld(1, cfg); err == nil {
			t.Fatalf("%s: NewWorld must reject invalid config", tc.name)
		}
	}
	if err := testConfig().Validate(); err != nil {
		t.Fatalf("default config must validate: %v", err)
	}
}

func TestPresetsAreValidAndDistinct(t *testing.T) {
	seen := map[string]bool{}
	for _, p := range Presets() {
		if seen[p.Name] {
			t.Fatalf("duplicate preset %q", p.Name)
		}
		seen[p.Name] = true
		if err := p.Config.Validate(); err != nil {
			t.Fatalf("preset %s invalid: %v", p.Name, err)
		}
	}
	scarce, _ := PresetByName(PresetScarceResources)
	base, _ := PresetByName(PresetBalancedMeadow)
	if !(scarce.Config.FoodPatches < base.Config.FoodPatches &&
		scarce.Config.FoodRegrowthPerTick < base.Config.FoodRegrowthPerTick) {
		t.Fatal("scarce preset must differ as documented")
	}
	hm, _ := PresetByName(PresetHighMutation)
	if hm.Config.FounderGenome.MutationRate <= base.Config.FounderGenome.MutationRate {
		t.Fatal("high-mutation preset must raise mutation rate")
	}
	if _, ok := PresetByName("does-not-exist"); ok {
		t.Fatal("unknown preset must not be found")
	}
}

func TestSpatialGridFindsNearestWithinVision(t *testing.T) {
	cfg := testConfig()
	cfg.FoodPatches = 2
	w := mustWorld(t, 1, cfg)
	w.Food[0].X, w.Food[0].Y, w.Food[0].Amount = 10, 10, 5
	w.Food[1].X, w.Food[1].Y, w.Food[1].Amount = 12, 10, 5
	grid := buildSpatialGrid(w)
	got := grid.nearestFoodWithin(11, 10, 7)
	if got == nil || got.ID != w.Food[0].ID {
		// both at distance 1: lower ID wins the tie deterministically
		t.Fatalf("expected first patch on tie, got %+v", got)
	}
	if got := grid.nearestFoodWithin(500, 500, 7); got != nil {
		t.Fatalf("no food within vision expected, got patch %d", got.ID)
	}
	w.Food[0].Amount = 0
	w.Food[1].Amount = 0
	if got := grid.nearestFoodWithin(11, 10, 7); got != nil {
		t.Fatal("depleted patches must be ignored")
	}
}

func TestWorldConfigExactLimitsAccepted(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(c *WorldConfig)
	}{
		{"min width/height", func(c *WorldConfig) { c.Width, c.Height = MinWorldWidth, MinWorldHeight }},
		{"max width/height", func(c *WorldConfig) { c.Width, c.Height = MaxWorldWidth, MaxWorldHeight }},
		{"max food patches", func(c *WorldConfig) { c.FoodPatches = MaxFoodPatches }},
		{"max organisms cap", func(c *WorldConfig) { c.MaxOrganisms = MaxOrganismsCap }},
		{"max initial organisms", func(c *WorldConfig) { c.InitialOrganisms = MaxInitialOrganisms }},
	}
	for _, tc := range cases {
		cfg := testConfig()
		tc.mutate(&cfg)
		if err := cfg.Validate(); err != nil {
			t.Fatalf("%s must be accepted: %v", tc.name, err)
		}
	}
}

func TestEmptyWorldTicksSafely(t *testing.T) {
	cfg := testConfig()
	cfg.InitialOrganisms = 0
	cfg.FoodPatches = 1
	w := mustWorld(t, 4, cfg)
	for i := 0; i < 20; i++ {
		w.TickOnce()
	}
	if w.Population() != 0 {
		t.Fatalf("empty world grew organisms: %d", w.Population())
	}
	if w.IsExtinct() {
		t.Fatal("a world that never had life must not report extinction")
	}
	if w.Tick != 20 {
		t.Fatalf("tick = %d, want 20", w.Tick)
	}
}

func TestTickZeroSnapshotRoundTrips(t *testing.T) {
	w := mustWorld(t, 321, testConfig())
	data, err := w.MarshalSnapshot()
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	restored, err := UnmarshalSnapshot(data)
	if err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if restored.Tick != 0 || restored.Hash() != w.Hash() {
		t.Fatal("tick-0 snapshot must restore identical state")
	}
	// And the restored world must continue identically.
	for i := 0; i < 25; i++ {
		w.TickOnce()
		restored.TickOnce()
	}
	if w.Hash() != restored.Hash() {
		t.Fatal("tick-0 restored world diverged")
	}
}

func TestSpatialGridBoundaries(t *testing.T) {
	cfg := testConfig()
	cfg.FoodPatches = 3
	w := mustWorld(t, 1, cfg)
	// Exactly at the search radius: inclusive (d <= radius).
	w.Food[0].X, w.Food[0].Y, w.Food[0].Amount = 17, 10, 5
	w.Food[1].X, w.Food[1].Y, w.Food[1].Amount = 17.0001, 10, 5
	w.Food[2].X, w.Food[2].Y, w.Food[2].Amount = 1000, 1000, 5
	grid := buildSpatialGrid(w)
	if got := grid.nearestFoodWithin(10, 10, 7); got == nil || got.ID != w.Food[0].ID {
		t.Fatalf("patch exactly at radius must be included, got %+v", got)
	}
	// Just outside (7.0001 > 7): excluded. Deplete the exact-radius patch so
	// the next-nearest is the only candidate.
	w.Food[0].Amount = 0
	if got := grid.nearestFoodWithin(10, 10, 7); got != nil {
		t.Fatalf("patch just outside the radius must be excluded, got %+v", got)
	}
	if got := grid.nearestFoodWithin(10, 10, 7.0002); got == nil || got.ID != w.Food[1].ID {
		t.Fatalf("expected the slightly farther patch at a larger radius, got %+v", got)
	}
	// Query at the far corner of the world clamps cell indices safely.
	if got := grid.nearestFoodWithin(w.Config.Width, w.Config.Height, 7); got != nil {
		t.Fatalf("no patch near far corner, got %+v", got)
	}
	// Negative coordinates clamp without panicking.
	if got := grid.nearestFoodWithin(-5, -5, 7); got != nil {
		t.Fatalf("no patch near negative corner, got %+v", got)
	}
}

func TestSeasonPeriodValidation(t *testing.T) {
	for _, period := range []uint64{1, 9} {
		cfg := testConfig()
		cfg.SeasonPeriod = period
		if err := cfg.Validate(); err == nil {
			t.Fatalf("season_period %d must be rejected", period)
		}
	}
	cfg := testConfig()
	cfg.SeasonPeriod = MinSeasonPeriod
	if err := cfg.Validate(); err != nil {
		t.Fatalf("minimum season period must be accepted: %v", err)
	}
	cfg.SeasonPeriod = 0 // seasons disabled: no constraint
	if err := cfg.Validate(); err != nil {
		t.Fatalf("disabled seasons must be valid: %v", err)
	}
}

func TestPresetsProduceDistinctTrajectories(t *testing.T) {
	// Each preset must actually change the dynamics: same seed, different
	// preset => different state hash after 150 ticks (deterministic check).
	seen := map[uint64]string{}
	for _, p := range Presets() {
		w := mustWorld(t, 481029, p.Config)
		for i := 0; i < 150; i++ {
			w.TickOnce()
		}
		h := w.Hash()
		if other, dup := seen[h]; dup {
			t.Fatalf("presets %q and %q produced identical worlds", other, p.Name)
		}
		seen[h] = p.Name
	}
}
