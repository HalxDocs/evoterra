package simulation

import (
	"math"
	"testing"
)

func TestEventLogBoundedDropsOldest(t *testing.T) {
	w := mustWorld(t, 1, DefaultWorldConfig())
	for i := 0; i < MaxEvents+5; i++ {
		w.emit(Event{Type: EventAte, EntityID: uint64(i), Amount: 1})
	}
	events := w.Events()
	if len(events) != MaxEvents {
		t.Fatalf("event log len = %d, want %d", len(events), MaxEvents)
	}
	if events[0].EntityID != 5 {
		t.Fatalf("oldest 5 events should be dropped, first kept id = %d", events[0].EntityID)
	}
	if events[len(events)-1].EntityID != MaxEvents+4 {
		t.Fatalf("newest event lost, last id = %d", events[len(events)-1].EntityID)
	}
}

func TestMetricsIntervalCountersReset(t *testing.T) {
	cfg := DefaultWorldConfig()
	cfg.MetricsEveryNTicks = 1
	w := mustWorld(t, 9, cfg)
	for i := 0; i < 12; i++ {
		w.TickOnce()
	}
	samples := w.Metrics()
	// Each sample after the first covers exactly one tick; the per-interval
	// births/deaths must not accumulate across samples.
	var sumBirths uint64
	for _, m := range samples[1:] {
		sumBirths += m.Births
	}
	births, _, _, _ := w.Totals()
	if sumBirths != births {
		t.Fatalf("interval births sum %d != total births %d (counters not reset)", sumBirths, births)
	}
	last := samples[len(samples)-1]
	if last.Births+last.Deaths > uint64(w.Population())+last.Deaths {
		t.Fatalf("implausible interval counts: %+v", last)
	}
}

func TestClampPositionBoundaries(t *testing.T) {
	w := mustWorld(t, 1, DefaultWorldConfig())
	cases := []struct{ x, y, wx, wy float64 }{
		{-5, -5, 0, 0},
		{10000, 10000, w.Config.Width, w.Config.Height},
		{123.5, 456.5, 123.5, 456.5},
	}
	for _, c := range cases {
		x, y := w.ClampPosition(c.x, c.y)
		if x != c.wx || y != c.wy {
			t.Fatalf("ClampPosition(%v,%v) = (%v,%v), want (%v,%v)", c.x, c.y, x, y, c.wx, c.wy)
		}
	}
}

func TestRNGFloatMeanNearHalf(t *testing.T) {
	r := NewRNG(2024)
	const n = 50000
	sum := 0.0
	buckets := make([]int, 10)
	for i := 0; i < n; i++ {
		v := r.Float64()
		sum += v
		buckets[int(v*10)]++
	}
	mean := sum / n
	if math.Abs(mean-0.5) > 0.01 {
		t.Fatalf("mean %v far from 0.5", mean)
	}
	for i, count := range buckets {
		if math.Abs(float64(count)/n-0.1) > 0.01 {
			t.Fatalf("bucket %d share %v far from 0.1 (non-uniform?)", i, float64(count)/n)
		}
	}
}

func TestFounderJitterChangesGenomes(t *testing.T) {
	plain := mustWorld(t, 5, DefaultWorldConfig())
	jitterCfg := DefaultWorldConfig()
	jitterCfg.FounderJitter = true
	jittered := mustWorld(t, 5, jitterCfg)
	differ := false
	for i := range plain.Organisms {
		if plain.Organisms[i].Genome != jittered.Organisms[i].Genome {
			differ = true
			break
		}
	}
	if !differ {
		t.Fatal("founder jitter enabled must perturb at least one founder genome")
	}
	if plain.Organisms[0].Genome != DefaultGenome() {
		t.Fatal("without jitter founders must carry the exact default genome")
	}
}

func TestOrganismByID(t *testing.T) {
	w := mustWorld(t, 1, DefaultWorldConfig())
	id := w.Organisms[3].ID
	if got := w.OrganismByID(id); got == nil || got.ID != id {
		t.Fatalf("OrganismByID(%d) = %+v", id, got)
	}
	if got := w.OrganismByID(999999); got != nil {
		t.Fatalf("unknown id must return nil, got %+v", got)
	}
}

func TestMetricsHistoryBounded(t *testing.T) {
	saved := maxMetricsSamples
	maxMetricsSamples = 10
	t.Cleanup(func() { maxMetricsSamples = saved })

	cfg := DefaultWorldConfig()
	cfg.MetricsEveryNTicks = 1
	w := mustWorld(t, 12, cfg)
	for i := 0; i < 40; i++ {
		w.TickOnce()
		if len(w.Metrics()) > 10 {
			t.Fatalf("metrics history exceeded cap at tick %d: %d", w.Tick, len(w.Metrics()))
		}
	}
	samples := w.Metrics()
	if len(samples) == 0 {
		t.Fatal("expected retained samples")
	}
	// The newest sample is always retained; the oldest are the ones dropped.
	if last := samples[len(samples)-1]; last.Tick != w.Tick {
		t.Fatalf("newest sample tick %d != world tick %d", last.Tick, w.Tick)
	}
	if samples[0].Tick >= samples[len(samples)-1].Tick {
		t.Fatal("samples must remain in ascending tick order")
	}
}
