package simulation

import "testing"

func TestRunSweepDeterministicAndAggregated(t *testing.T) {
	req := SweepRequest{Preset: PresetFastWorld, Seeds: 4, FirstSeed: 100, Ticks: 40}
	rowsA, sumA, err := RunSweep(req)
	if err != nil {
		t.Fatalf("sweep: %v", err)
	}
	rowsB, sumB, err := RunSweep(req)
	if err != nil {
		t.Fatalf("sweep again: %v", err)
	}
	if len(rowsA) != 4 || sumA.Seeds != 4 {
		t.Fatalf("expected 4 rows, got %d (summary %d)", len(rowsA), sumA.Seeds)
	}
	for i := range rowsA {
		if rowsA[i] != rowsB[i] {
			t.Fatalf("row %d not deterministic: %+v vs %+v", i, rowsA[i], rowsB[i])
		}
		if rowsA[i].Seed != 100+int64(i) {
			t.Fatalf("row %d seed = %d, want consecutive from 100", i, rowsA[i].Seed)
		}
	}
	if sumA != sumB {
		t.Fatalf("summary not deterministic: %+v vs %+v", sumA, sumB)
	}
	if sumA.MeanPopulation < 0 || sumA.StdPopulation < 0 || sumA.ExtinctionRate < 0 || sumA.ExtinctionRate > 1 {
		t.Fatalf("implausible aggregates: %+v", sumA)
	}
}

func TestRunSweepValidation(t *testing.T) {
	cases := []SweepRequest{
		{Preset: "nope", Seeds: 1, Ticks: 1},
		{Preset: PresetBalancedMeadow, Seeds: 0, Ticks: 1},
		{Preset: PresetBalancedMeadow, Seeds: MaxSweepSeeds + 1, Ticks: 1},
		{Preset: PresetBalancedMeadow, Seeds: 1, Ticks: -1},
		{Preset: PresetBalancedMeadow, Seeds: 1, Ticks: MaxSweepTicks + 1},
	}
	for _, req := range cases {
		if _, _, err := RunSweep(req); err == nil {
			t.Fatalf("request %+v: expected validation error", req)
		}
	}
	// Empty preset falls back to the default preset.
	if _, sum, err := RunSweep(SweepRequest{Seeds: 1, Ticks: 0}); err != nil || sum.Preset != PresetBalancedMeadow {
		t.Fatalf("default preset fallback failed: %v %+v", err, sum)
	}
}

func TestSummariseSweepExtinctionRate(t *testing.T) {
	rows := []SweepRow{
		{Seed: 1, Population: 10, Extinct: false},
		{Seed: 2, Population: 0, Extinct: true},
		{Seed: 3, Population: 0, Extinct: true},
		{Seed: 4, Population: 30, Extinct: false},
	}
	sum := SummariseSweep(rows, 100, "p")
	if sum.ExtinctionRate != 0.5 || sum.SurvivingSeeds != 2 {
		t.Fatalf("extinction aggregation wrong: %+v", sum)
	}
	if sum.MeanPopulation != 10 {
		t.Fatalf("mean population = %v, want 10", sum.MeanPopulation)
	}
	if empty := SummariseSweep(nil, 5, "p"); empty.Seeds != 0 || empty.MeanPopulation != 0 {
		t.Fatalf("empty summary must be zero-valued: %+v", empty)
	}
}

func TestRunSweepConfigOverride(t *testing.T) {
	base := SweepRequest{Preset: PresetBalancedMeadow, Seeds: 2, FirstSeed: 1, Ticks: 30}
	plain, _, err := RunSweep(base)
	if err != nil {
		t.Fatalf("plain sweep: %v", err)
	}
	empty := DefaultWorldConfig()
	empty.InitialOrganisms = 0
	withOverride := base
	withOverride.Config = &empty
	rows, _, err := RunSweep(withOverride)
	if err != nil {
		t.Fatalf("override sweep: %v", err)
	}
	for i, r := range rows {
		if r.Population != 0 {
			t.Fatalf("seed %d: empty world must stay empty, pop=%d", i, r.Population)
		}
	}
	if rows[0] == plain[0] {
		t.Fatal("override must change the run outcome")
	}
	// Invalid override is rejected before running anything.
	bad := DefaultWorldConfig()
	bad.Width = 1
	withBad := base
	withBad.Config = &bad
	if _, _, err := RunSweep(withBad); err == nil {
		t.Fatal("invalid sweep config must be rejected")
	}
}
