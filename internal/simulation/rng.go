package simulation

import "math"

// RNG is a deterministic PCG32 generator owned by a World.
// Its entire state is one uint64, so snapshots restore the exact stream.
// Never use the global math/rand source inside the simulation.
type RNG struct {
	state uint64
	inc   uint64
}

// NewRNG seeds a PCG32 generator. Same seed => same sequence, forever,
// on every platform (integer arithmetic only).
func NewRNG(seed int64) *RNG {
	r := &RNG{}
	r.Seed(seed)
	return r
}

// Seed (re)initialises the generator from a seed.
func (r *RNG) Seed(seed int64) {
	r.state = 0
	r.inc = (uint64(seed) << 1) | 1
	// Warm up: advance twice, as in the PCG reference seeding procedure.
	r.Uint32()
	r.state += 0x853c49e6748fea9b
	r.Uint32()
}

// State returns the raw PCG state for snapshotting.
func (r *RNG) State() uint64 { return r.state }

// SetState restores a previously captured state (inc is derived from seed,
// so callers must restore onto an RNG seeded with the same seed).
func (r *RNG) SetState(state uint64) { r.state = state }

// Uint32 returns the next PCG32 value.
func (r *RNG) Uint32() uint32 {
	old := r.state
	r.state = old*6364136223846793005 + r.inc
	xorshifted := uint32(((old >> 18) ^ old) >> 27)
	rot := uint32(old >> 59)
	return (xorshifted >> rot) | (xorshifted << ((-rot) & 31))
}

// Uint64 combines two 32-bit outputs.
func (r *RNG) Uint64() uint64 {
	return uint64(r.Uint32())<<32 | uint64(r.Uint32())
}

// Float64 returns a value in [0, 1).
func (r *RNG) Float64() float64 {
	return float64(r.Uint32()) / float64(math.MaxUint32+1)
}

// Range returns a value in [min, max).
func (r *RNG) Range(min, max float64) float64 {
	if max <= min {
		return min
	}
	return min + r.Float64()*(max-min)
}

// IntN returns a value in [0, n). n must be positive.
func (r *RNG) IntN(n int) int {
	if n <= 0 {
		return 0
	}
	return int(r.Uint32() % uint32(n))
}

// Chance reports true with probability p. It always consumes exactly one
// draw so the random stream stays stable regardless of the outcome.
func (r *RNG) Chance(p float64) bool { return r.Float64() < p }

// Angle returns a random direction in radians [0, 2π).
func (r *RNG) Angle() float64 { return r.Float64() * 2 * math.Pi }
