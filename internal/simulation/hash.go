package simulation

import (
	"encoding/binary"
	"hash/fnv"
	"math"
)

// Hash returns a deterministic FNV-1a hash of the living world state at the
// current tick. Two worlds with the same seed+config must hash identically
// after the same number of ticks — this is the determinism test oracle.
func (w *World) Hash() uint64 {
	h := fnv.New64a()
	var buf [8]byte
	putU64 := func(v uint64) {
		binary.LittleEndian.PutUint64(buf[:], v)
		_, _ = h.Write(buf[:])
	}
	putF64 := func(v float64) { putU64(math.Float64bits(v)) }

	putU64(w.Tick)
	putU64(uint64(w.Seed))
	putU64(uint64(len(w.Organisms)))
	for _, o := range w.Organisms {
		putU64(o.ID)
		putU64(o.ParentID)
		putU64(uint64(o.Generation))
		putF64(o.X)
		putF64(o.Y)
		putF64(o.Heading)
		putF64(o.Energy)
		putU64(uint64(o.Age))
		g := o.Genome
		putF64(g.Speed)
		putF64(g.Vision)
		putF64(g.Metabolism)
		putF64(g.Efficiency)
		putF64(g.ReproductionThreshold)
		putU64(uint64(g.MaxAge))
		putF64(g.MutationRate)
		if o.Diet != "" { // optional field: omitted for herbivores
			putU64(uint64(len(o.Diet)))
			_, _ = h.Write([]byte(o.Diet))
		}
		if len(o.Brain) > 0 { // optional field: omitted for rule-based organisms
			putU64(uint64(len(o.Brain)))
			for _, weight := range o.Brain {
				putF64(weight)
			}
		}
	}
	putU64(uint64(len(w.Food)))
	for _, f := range w.Food {
		putU64(f.ID)
		putF64(f.X)
		putF64(f.Y)
		putF64(f.Amount)
	}
	putU64(w.birthsTotal)
	putU64(w.deathsTotal)
	putF64(w.foodEatenTotal)
	// RNG position matters for future evolution, so completed runs with the
	// same visible state but different streams must not collide.
	putU64(w.RNG.State())
	return h.Sum64()
}
