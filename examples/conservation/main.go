// Command conservation demonstrates the EvoTerra plugin API: a read-only
// observer that prints ecosystem energy totals while a world runs.
//
//	go run ./examples/conservation
package main

import (
	"fmt"
	"io"
	"os"

	"github.com/HalxDocs/evoterra/internal/simulation"
)

// run executes a short world with the monitor attached and writes a report.
func run(out io.Writer) error {
	cfg := simulation.DefaultWorldConfig()
	cfg.MetricsEveryNTicks = 10

	monitor := simulation.PluginFuncs{
		PluginName: "conservation-monitor",
		TickEnd: func(w *simulation.World) {
			if w.Tick%250 != 0 {
				return
			}
			var organismEnergy, food float64
			for _, o := range w.Organisms {
				organismEnergy += o.Energy
			}
			for _, f := range w.Food {
				food += f.Amount
			}
			fmt.Fprintf(out, "tick %4d · pop %4d · organism energy %8.1f · food %8.1f\n",
				w.Tick, w.Population(), organismEnergy, food)
		},
	}

	w, err := simulation.NewWorldWithPlugins(481029, cfg, monitor)
	if err != nil {
		return err
	}
	for i := 0; i < 1000; i++ {
		w.TickOnce()
	}
	fmt.Fprintf(out, "final hash %016x (reproducible: seed 481029, default config, 1000 ticks)\n", w.Hash())
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
