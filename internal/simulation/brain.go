package simulation

import "math"

// Neural controllers (optional, V2.0): a tiny fixed-topology brain replaces
// the hand-written movement policy. Inputs (8) -> outputs (2), no hidden
// layer, so a genome is 16 weights that can be inspected, mutated and
// snapshotted like any other trait. With NeuralControllers disabled (the
// default) nothing here runs and rule-based worlds are bit-identical.

// Brain topology.
const (
	BrainInputs  = 8
	BrainOutputs = 2
	BrainWeights = BrainInputs * BrainOutputs

	BrainWeightMin = -5.0
	BrainWeightMax = 5.0
)

// BrainInputs names, in order, for docs and the inspector.
var brainInputNames = [BrainInputs]string{
	"bias", "target dx", "target dy", "target distance",
	"energy", "age", "heading cos", "heading sin",
}

func sigmoid(x float64) float64 { return 1 / (1 + math.Exp(-x)) }

// randomBrain draws BrainWeights uniform values from the world RNG. Draw
// order is fixed (index 0..15), keeping replays deterministic.
func randomBrain(rng *RNG) []float64 {
	b := make([]float64, BrainWeights)
	for i := range b {
		b[i] = rng.Range(BrainWeightMin/5, BrainWeightMax/5)
	}
	return b
}

// mutateBrain returns an inherited copy: each weight is perturbed with the
// parent's mutation rate, in fixed index order, then clamped.
func mutateBrain(brain []float64, mutationRate float64, rng *RNG) []float64 {
	out := make([]float64, len(brain))
	copy(out, brain)
	for i := range out {
		if rng.Chance(mutationRate) {
			out[i] = clamp(out[i]+rng.Range(-0.1, 0.1), BrainWeightMin, BrainWeightMax)
		}
	}
	return out
}

// brainInputs normalises the organism's situation into the input vector.
// The target is the nearest prey for carnivores, otherwise the nearest food;
// with nothing in sight the direction inputs are zero and distance is 1.
func (w *World) brainInputs(o *Organism, food *FoodPatch, prey *Organism) [BrainInputs]float64 {
	var in [BrainInputs]float64
	in[0] = 1 // bias
	tx, ty, known := 0.0, 0.0, false
	if o.Diet == DietCarnivore && prey != nil {
		tx, ty, known = prey.X, prey.Y, true
	} else if food != nil {
		tx, ty, known = food.X, food.Y, true
	}
	if known {
		dx, dy := tx-o.X, ty-o.Y
		d := math.Sqrt(dx*dx + dy*dy)
		if d > 0 {
			in[1], in[2] = dx/d, dy/d
		}
		in[3] = math.Min(d/o.Genome.Vision, 1)
	} else {
		in[3] = 1
	}
	in[4] = clamp(o.Energy/w.Config.EnergyCapacity, 0, 1)
	if o.Genome.MaxAge > 0 {
		in[5] = math.Min(float64(o.Age)/float64(o.Genome.MaxAge), 1)
	}
	in[6], in[7] = math.Cos(o.Heading), math.Sin(o.Heading)
	return in
}

// neuralMove runs the brain and returns the point to move toward this tick.
func (w *World) neuralMove(o *Organism, food *FoodPatch, prey *Organism) (tx, ty float64) {
	in := w.brainInputs(o, food, prey)
	var turn, thrustRaw float64
	for j := 0; j < BrainInputs; j++ {
		turn += o.Brain[j] * in[j]
		thrustRaw += o.Brain[BrainInputs+j] * in[j]
	}
	o.Heading += math.Tanh(turn) * math.Pi / 4 // at most 45° per tick
	thrust := sigmoid(thrustRaw) * o.Genome.Speed
	o.LastAction = "brain"
	return o.X + math.Cos(o.Heading)*thrust, o.Y + math.Sin(o.Heading)*thrust
}
