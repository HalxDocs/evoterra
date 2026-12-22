// Command evoterra is the EvoTerra CLI and local server.
//
// Subcommands:
//
//	demo    run a headless simulation and print metrics (text/json/csv)
//	serve   start the local HTTP API + web UI (see internal/api)
//	version print engine version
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

func main() {
	os.Exit(runCLI(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

// runCLI dispatches a subcommand and returns the process exit code
// (0 ok, 1 runtime error, 2 usage error). Kept separate from main so the
// whole CLI surface is testable.
func runCLI(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		usage(stderr)
		return 2
	}
	fail := func(err error) int {
		fmt.Fprintln(stderr, "error:", err)
		return 1
	}
	switch args[0] {
	case "demo":
		if err := cmdDemo(args[1:], stdout); err != nil {
			return fail(err)
		}
	case "inspect":
		if err := cmdInspect(args[1:], stdin, stdout); err != nil {
			return fail(err)
		}
	case "sweep":
		if err := cmdSweep(args[1:], stdout); err != nil {
			return fail(err)
		}
	case "serve":
		if err := cmdServe(args[1:]); err != nil {
			return fail(err)
		}
	case "version":
		fmt.Fprintln(stdout, simulation.EngineVersion)
	default:
		fmt.Fprintf(stderr, "unknown command %q\n", args[0])
		usage(stderr)
		return 2
	}
	return 0
}

func usage(w io.Writer) {
	fmt.Fprintln(w, `EvoTerra — Artificial Life Laboratory

Usage:
  evoterra demo    [--seed N] [--ticks N] [--preset NAME] [--format text|json|csv]
  evoterra sweep   [--preset NAME] [--seeds N] [--first-seed S] [--ticks N] [--format table|json|csv]
  evoterra inspect [FILE] [--format text|json]   (reads stdin when FILE is omitted)
  evoterra serve   [--addr 127.0.0.1:8080]
  evoterra version`)
}

// cmdServe is implemented in serve.go (API + app layers).
func cmdDemo(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("demo", flag.ContinueOnError)
	seed := fs.Int64("seed", 481029, "world seed")
	ticks := fs.Int("ticks", 500, "number of ticks to simulate")
	presetName := fs.String("preset", simulation.PresetBalancedMeadow, "experiment preset")
	format := fs.String("format", "text", "output format: text, json, or csv")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *ticks < 0 {
		return fmt.Errorf("--ticks must be >= 0")
	}
	preset, ok := simulation.PresetByName(*presetName)
	if !ok {
		return fmt.Errorf("unknown preset %q (try: balanced-meadow, scarce-resources, fast-world, high-mutation, short-season)", *presetName)
	}
	w, err := simulation.NewWorld(*seed, preset.Config)
	if err != nil {
		return err
	}
	for i := 0; i < *ticks; i++ {
		w.TickOnce()
	}
	switch *format {
	case "text":
		births, deaths, eaten, regrown := w.Totals()
		fmt.Fprintf(stdout, "EvoTerra demo  preset=%s seed=%d ticks=%d engine=%s\n",
			preset.Name, *seed, w.Tick, simulation.EngineVersion)
		fmt.Fprintf(stdout, "population=%d births=%d deaths=%d extinct=%v\n",
			w.Population(), births, deaths, w.IsExtinct())
		fmt.Fprintf(stdout, "food eaten=%.2f regrown(external input)=%.2f hash=%016x\n",
			eaten, regrown, w.Hash())
		if m := w.CurrentMetrics(); w.Population() > 0 {
			fmt.Fprintf(stdout, "avg energy=%.2f avg speed=%.3f avg vision=%.2f avg metabolism=%.3f avg efficiency=%.3f\n",
				m.AvgEnergy, m.AvgSpeed, m.AvgVision, m.AvgMetabolism, m.AvgEfficiency)
		}
	case "json":
		births, deaths, eaten, regrown := w.Totals()
		out := map[string]any{
			"preset": preset.Name, "seed": *seed, "tick": w.Tick,
			"engine": simulation.EngineVersion, "hash": fmt.Sprintf("%016x", w.Hash()),
			"population": w.Population(), "births_total": births, "deaths_total": deaths,
			"extinct": w.IsExtinct(), "food_eaten_total": eaten, "food_regrown_total": regrown,
			"current": w.CurrentMetrics(), "metrics": w.Metrics(),
		}
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(out)
	case "csv":
		cw := csv.NewWriter(stdout)
		defer cw.Flush()
		_ = cw.Write([]string{"tick", "population", "species", "herbivores", "carnivores", "births", "deaths", "avg_energy", "median_energy", "food_total", "food_eaten", "avg_speed", "avg_vision", "avg_metabolism", "avg_efficiency"})
		for _, m := range w.Metrics() {
			_ = cw.Write([]string{
				strconv.FormatUint(m.Tick, 10), strconv.Itoa(m.Population), strconv.Itoa(m.SpeciesCount),
				strconv.Itoa(m.Herbivores), strconv.Itoa(m.Carnivores),
				strconv.FormatUint(m.Births, 10), strconv.FormatUint(m.Deaths, 10),
				strconv.FormatFloat(m.AvgEnergy, 'f', 4, 64),
				strconv.FormatFloat(m.MedianEnergy, 'f', 4, 64),
				strconv.FormatFloat(m.FoodTotal, 'f', 4, 64),
				strconv.FormatFloat(m.FoodEaten, 'f', 4, 64),
				strconv.FormatFloat(m.AvgSpeed, 'f', 4, 64),
				strconv.FormatFloat(m.AvgVision, 'f', 4, 64),
				strconv.FormatFloat(m.AvgMetabolism, 'f', 4, 64),
				strconv.FormatFloat(m.AvgEfficiency, 'f', 4, 64),
			})
		}
	default:
		return fmt.Errorf("unknown --format %q (want text|json|csv)", *format)
	}
	return nil
}
