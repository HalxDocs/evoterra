package main

import (
	"encoding/csv"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"math"
	"strconv"

	"github.com/HalxDocs/evoterra/internal/simulation"
)

// sweepRow is one seed's outcome in a sweep.
type sweepRow struct {
	Seed       int64   `json:"seed"`
	Population int     `json:"population"`
	Births     uint64  `json:"births"`
	Deaths     uint64  `json:"deaths"`
	Extinct    bool    `json:"extinct"`
	FoodEaten  float64 `json:"food_eaten"`
	AvgEnergy  float64 `json:"avg_energy"`
}

// sweepSummary aggregates a sweep across seeds.
type sweepSummary struct {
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

// cmdSweep runs a preset across consecutive seeds and reports aggregates.
// It answers questions like "what fraction of Balanced Meadow runs go
// extinct?" with reproducible per-seed rows.
func cmdSweep(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("sweep", flag.ContinueOnError)
	presetName := fs.String("preset", simulation.PresetBalancedMeadow, "experiment preset")
	seeds := fs.Int("seeds", 10, "number of consecutive seeds to run (1-1000)")
	firstSeed := fs.Int64("first-seed", 1, "first seed of the sweep")
	ticks := fs.Int("ticks", 500, "ticks per run")
	format := fs.String("format", "table", "output format: table, json, or csv")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *seeds < 1 || *seeds > 1000 {
		return fmt.Errorf("--seeds must be in [1,1000]")
	}
	if *ticks < 0 || *ticks > 100000 {
		return fmt.Errorf("--ticks must be in [0,100000]")
	}
	preset, ok := simulation.PresetByName(*presetName)
	if !ok {
		return fmt.Errorf("unknown preset %q", *presetName)
	}

	rows := make([]sweepRow, 0, *seeds)
	for i := 0; i < *seeds; i++ {
		seed := *firstSeed + int64(i)
		w, err := simulation.NewWorld(seed, preset.Config)
		if err != nil {
			return err
		}
		for t := 0; t < *ticks; t++ {
			w.TickOnce()
		}
		births, deaths, eaten, _ := w.Totals()
		rows = append(rows, sweepRow{
			Seed: seed, Population: w.Population(), Births: births, Deaths: deaths,
			Extinct: w.IsExtinct(), FoodEaten: eaten,
			AvgEnergy: w.CurrentMetrics().AvgEnergy,
		})
	}

	sum := summarise(rows, *ticks, preset.Name)
	switch *format {
	case "table":
		fmt.Fprintf(stdout, "sweep preset=%s ticks=%d seeds=%d..%d\n",
			preset.Name, *ticks, *firstSeed, *firstSeed+int64(*seeds)-1)
		fmt.Fprintf(stdout, "%-10s %8s %7s %7s %8s %10s\n", "seed", "pop", "births", "deaths", "extinct", "avg energy")
		for _, r := range rows {
			fmt.Fprintf(stdout, "%-10d %8d %7d %7d %8v %10.2f\n",
				r.Seed, r.Population, r.Births, r.Deaths, r.Extinct, r.AvgEnergy)
		}
		fmt.Fprintf(stdout, "mean pop=%.2f sd=%.2f extinctions=%d/%d (%.0f%%) mean births=%.1f mean deaths=%.1f\n",
			sum.MeanPopulation, sum.StdPopulation, *seeds-sum.SurvivingSeeds, *seeds,
			sum.ExtinctionRate*100, sum.MeanBirths, sum.MeanDeaths)
	case "json":
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(map[string]any{"summary": sum, "runs": rows})
	case "csv":
		cw := csv.NewWriter(stdout)
		defer cw.Flush()
		_ = cw.Write([]string{"seed", "population", "births", "deaths", "extinct", "food_eaten", "avg_energy"})
		for _, r := range rows {
			_ = cw.Write([]string{
				strconv.FormatInt(r.Seed, 10), strconv.Itoa(r.Population),
				strconv.FormatUint(r.Births, 10), strconv.FormatUint(r.Deaths, 10),
				strconv.FormatBool(r.Extinct), strconv.FormatFloat(r.FoodEaten, 'f', 2, 64),
				strconv.FormatFloat(r.AvgEnergy, 'f', 4, 64),
			})
		}
	default:
		return fmt.Errorf("unknown --format %q (want table|json|csv)", *format)
	}
	return nil
}

// summarise aggregates rows deterministically.
func summarise(rows []sweepRow, ticks int, preset string) sweepSummary {
	sum := sweepSummary{Seeds: len(rows), Ticks: ticks, Preset: preset}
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
