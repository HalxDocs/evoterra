package simulation

// FoodPatch is a regenerating resource node. Regrowth is the world's
// external energy input and is tracked explicitly in metrics.
type FoodPatch struct {
	ID       uint64  `json:"id"`
	X        float64 `json:"x"`
	Y        float64 `json:"y"`
	Amount   float64 `json:"amount"`
	Capacity float64 `json:"capacity"`
}

// Regrow adds amount per tick, capped at capacity. Returns the amount added.
func (f *FoodPatch) Regrow(perTick float64) float64 {
	if perTick <= 0 || f.Amount >= f.Capacity {
		return 0
	}
	added := perTick
	if f.Amount+added > f.Capacity {
		added = f.Capacity - f.Amount
	}
	f.Amount += added
	return added
}

// Eat removes up to wanted units (never below zero) and returns the amount taken.
func (f *FoodPatch) Eat(wanted float64) float64 {
	if wanted <= 0 || f.Amount <= 0 {
		return 0
	}
	taken := wanted
	if taken > f.Amount {
		taken = f.Amount
	}
	f.Amount -= taken
	return taken
}
