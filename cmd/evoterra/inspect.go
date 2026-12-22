package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/HalxDocs/evoterra/internal/simulation"
)

// maxStateFileBytes bounds imported state documents (untrusted input),
// matching the engine's snapshot cap.
const maxStateFileBytes = simulation.MaxSnapshotBytes

// readLimited reads at most max+1 bytes so oversize input is detected
// without loading it all.
func readLimited(r io.Reader, max int64) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(r, max+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > max {
		return nil, fmt.Errorf("input exceeds %d bytes", max)
	}
	return data, nil
}

// cmdInspect summarises an exported state document (file argument or stdin),
// so a shared run can be checked without opening the app.
func cmdInspect(args []string, stdin io.Reader, stdout io.Writer) error {
	fs := flag.NewFlagSet("inspect", flag.ContinueOnError)
	format := fs.String("format", "text", "output format: text or json")
	if err := fs.Parse(args); err != nil {
		return err
	}
	var (
		data []byte
		err  error
	)
	if fs.NArg() > 0 {
		f, openErr := os.Open(fs.Arg(0))
		if openErr != nil {
			return openErr
		}
		defer f.Close()
		data, err = readLimited(f, maxStateFileBytes)
	} else {
		data, err = readLimited(stdin, maxStateFileBytes)
	}
	if err != nil {
		return err
	}
	world, err := simulation.UnmarshalSnapshot(data)
	if err != nil {
		return fmt.Errorf("not a valid EvoTerra state document: %w", err)
	}
	births, deaths, eaten, regrown := world.Totals()
	hash := fmt.Sprintf("%016x", world.Hash())
	foodTotal := 0.0
	for _, f := range world.Food {
		foodTotal += f.Amount
	}
	summary := map[string]any{
		"engine": simulation.EngineVersion, "seed": world.Seed, "tick": world.Tick,
		"population": world.Population(), "species": world.SpeciesCount(),
		"food_patches": len(world.Food), "food_total": foodTotal,
		"births_total": births, "deaths_total": deaths,
		"food_eaten_total": eaten, "food_regrown_total": regrown,
		"extinct": world.IsExtinct(),
		"hash":    hash,
	}
	switch *format {
	case "text":
		fmt.Fprintf(stdout, "EvoTerra state  engine=%s seed=%d tick=%d\n", simulation.EngineVersion, world.Seed, world.Tick)
		fmt.Fprintf(stdout, "population=%d species=%d food patches=%d food total=%.1f extinct=%v\n",
			world.Population(), world.SpeciesCount(), len(world.Food), foodTotal, world.IsExtinct())
		fmt.Fprintf(stdout, "births=%d deaths=%d food eaten=%.1f regrown(external input)=%.1f\n",
			births, deaths, eaten, regrown)
		fmt.Fprintf(stdout, "hash=%s (same hash ⇒ same state)\n", hash)
	case "json":
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(summary)
	default:
		return fmt.Errorf("unknown --format %q (want text|json)", *format)
	}
	return nil
}
