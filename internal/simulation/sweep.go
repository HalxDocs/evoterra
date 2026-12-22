package simulation

import (
	"fmt"
	"math"
)

// Sweep limits keep batch runs bounded (blueprint §9: no unbounded work).
const (
	MaxSweepSeeds = 1000
	MaxSweepTicks = 100000
)

// SweepRow is one seed's outcome in a batch sweep.
type SweepRow struct {
	Seed       int64   `json:"seed"`
	Population int     `json:"population"`
	Births     uint64  `json:"births"`
	Deaths     uint64  `json:"deaths"`
	Extinct    bool    `json:"extinct"`
	FoodEaten  float64 `json:"food_eaten"`
	AvgEnergy  float64 `json:"avg_energy"`
}

// SweepSummary aggregates a sweep across seeds.
type SweepSummary struct {
	Seeds          int     `json:"seeds"`
	Ticks          int     `json:"ticks"`
	Preset         string  `json:"preset"`
	MeanPopulation float64 `json:"mean_population"`
	StdPopulation  float64 `json:"std_population"`
	MeanBirths     float64 `json:"mean_births"`
	MeanDeaths     float64 `json:"mean_deaths"`
	MeanFoodEaten  float64 `json:"mean_food_eaten"`
	ExtinctionRate float64 `json:"extinction_rate"`
	SurvivingSeeds int     `json:"surviving_seeds"`
}

// SweepRequest configures a batch run. Config, when set, replaces the
// preset configuration entirely (validated like any world config), which is
// what makes parameter sweeps possible, not just seed sweeps.
type SweepRequest struct {
	Preset    string       `json:"preset"`
	Seeds     int          `json:"seeds"`
	FirstSeed int64        `json:"first_seed"`
	Ticks     int          `json:"ticks"`
	Config    *WorldConfig `json:"config,omitempty"`
}

// RunSweep runs one preset across consecutive seeds and aggregates outcomes.
// Deterministic: identical requests always produce identical rows.
func RunSweep(req SweepRequest) ([]SweepRow, SweepSummary, error) {
	if req.Preset == "" {
		req.Preset = PresetBalancedMeadow
	}
	preset, ok := PresetByName(req.Preset)
	if !ok {
		return nil, SweepSummary{}, fmt.Errorf("unknown preset %q", req.Preset)
	}
	if req.Seeds < 1 || req.Seeds > MaxSweepSeeds {
		return nil, SweepSummary{}, fmt.Errorf("seeds %d outside [1,%d]", req.Seeds, MaxSweepSeeds)
	}
	if req.Ticks < 0 || req.Ticks > MaxSweepTicks {
		return nil, SweepSummary{}, fmt.Errorf("ticks %d outside [0,%d]", req.Ticks, MaxSweepTicks)
	}
	cfg := preset.Config
	if req.Config != nil {
		cfg = *req.Config
		if err := cfg.Validate(); err != nil {
			return nil, SweepSummary{}, fmt.Errorf("sweep config: %w", err)
		}
	}
	rows := make([]SweepRow, 0, req.Seeds)
	for i := 0; i < req.Seeds; i++ {
		seed := req.FirstSeed + int64(i)
		w, err := NewWorld(seed, cfg)
		if err != nil {
			return nil, SweepSummary{}, err
		}
		for t := 0; t < req.Ticks; t++ {
			w.TickOnce()
		}
		births, deaths, eaten, _ := w.Totals()
		rows = append(rows, SweepRow{
			Seed: seed, Population: w.Population(), Births: births, Deaths: deaths,
			Extinct: w.IsExtinct(), FoodEaten: eaten, AvgEnergy: w.CurrentMetrics().AvgEnergy,
		})
	}
	return rows, SummariseSweep(rows, req.Ticks, preset.Name), nil
}

// SummariseSweep aggregates rows deterministically.
func SummariseSweep(rows []SweepRow, ticks int, preset string) SweepSummary {
	sum := SweepSummary{Seeds: len(rows), Ticks: ticks, Preset: preset}
	if len(rows) == 0 {
		return sum
	}
	var popSum, birthSum, deathSum, foodSum float64
	for _, r := range rows {
		popSum += float64(r.Population)
		birthSum += float64(r.Births)
		deathSum += float64(r.Deaths)
		foodSum += r.FoodEaten
		if !r.Extinct {
			sum.SurvivingSeeds++
		}
	}
	n := float64(len(rows))
	sum.MeanPopulation = popSum / n
	sum.MeanBirths = birthSum / n
	sum.MeanDeaths = deathSum / n
	sum.MeanFoodEaten = foodSum / n
	sum.ExtinctionRate = float64(len(rows)-sum.SurvivingSeeds) / n
	var variance float64
	for _, r := range rows {
		d := float64(r.Population) - sum.MeanPopulation
		variance += d * d
	}
	sum.StdPopulation = math.Sqrt(variance / n)
	return sum
}
