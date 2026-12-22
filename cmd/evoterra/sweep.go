package main

import (
	"encoding/csv"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"

	"github.com/HalxDocs/evoterra/internal/simulation"
)

// maxConfigFileBytes bounds configuration imports (untrusted input).
const maxConfigFileBytes = 1 << 20

// readWorldConfig loads a WorldConfig JSON file with a size bound.
func readWorldConfig(path string) (simulation.WorldConfig, error) {
	var cfg simulation.WorldConfig
	f, err := os.Open(path)
	if err != nil {
		return cfg, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxConfigFileBytes+1))
	if err != nil {
		return cfg, err
	}
	if len(data) > maxConfigFileBytes {
		return cfg, fmt.Errorf("config file %s exceeds %d bytes", path, maxConfigFileBytes)
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		return cfg, fmt.Errorf("config file %s: %w", path, err)
	}
	return cfg, nil
}

// cmdSweep runs a preset across consecutive seeds and reports aggregates.
// It answers questions like "what fraction of Balanced Meadow runs go
// extinct?" with reproducible per-seed rows. Execution lives in
// simulation.RunSweep; this command only parses flags and formats output.
func cmdSweep(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("sweep", flag.ContinueOnError)
	presetName := fs.String("preset", simulation.PresetBalancedMeadow, "experiment preset")
	seeds := fs.Int("seeds", 10, "number of consecutive seeds to run (1-1000)")
	firstSeed := fs.Int64("first-seed", 1, "first seed of the sweep")
	ticks := fs.Int("ticks", 500, "ticks per run")
	configFile := fs.String("config-file", "", "optional WorldConfig JSON replacing the preset parameters")
	format := fs.String("format", "table", "output format: table, json, or csv")
	if err := fs.Parse(args); err != nil {
		return err
	}
	req := simulation.SweepRequest{Preset: *presetName, Seeds: *seeds, FirstSeed: *firstSeed, Ticks: *ticks}
	if *configFile != "" {
		cfg, err := readWorldConfig(*configFile)
		if err != nil {
			return err
		}
		req.Config = &cfg
	}
	rows, sum, err := simulation.RunSweep(req)
	if err != nil {
		return err
	}

	switch *format {
	case "table":
		fmt.Fprintf(stdout, "sweep preset=%s ticks=%d seeds=%d..%d\n",
			sum.Preset, sum.Ticks, *firstSeed, *firstSeed+int64(*seeds)-1)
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
