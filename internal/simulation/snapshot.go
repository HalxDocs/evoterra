package simulation

import (
	"encoding/json"
	"fmt"
	"math"
)

// worldState is the serialisable form of a World (RNG state included so a
// restored world continues the exact same random stream).
type worldState struct {
	Config         WorldConfig     `json:"config"`
	Seed           int64           `json:"seed"`
	Tick           uint64          `json:"tick"`
	Organisms      []*Organism     `json:"organisms"`
	Food           []*FoodPatch    `json:"food"`
	RNGState       uint64          `json:"rng_state"`
	NextOrganismID uint64          `json:"next_organism_id"`
	NextFoodID     uint64          `json:"next_food_id"`
	BirthsTotal    uint64          `json:"births_total"`
	DeathsTotal    uint64          `json:"deaths_total"`
	FoodEatenTotal float64         `json:"food_eaten_total"`
	FoodRegrown    float64         `json:"food_regrown"`
	Events         []Event         `json:"events"`
	Metrics        []MetricsSample `json:"metrics"`
	Species        []SpeciesRecord `json:"species"`
	NextSpeciesID  uint64          `json:"next_species_id"`
	Extinct        bool            `json:"extinct"`
	EngineVersion  string          `json:"engine_version"`
}

// MarshalSnapshot encodes the world as JSON bytes (for SQLite/file storage).
func (w *World) MarshalSnapshot() ([]byte, error) {
	st := worldState{
		Config: w.Config, Seed: w.Seed, Tick: w.Tick,
		Organisms: w.Organisms, Food: w.Food,
		RNGState:       w.RNG.State(),
		NextOrganismID: w.nextOrganismID, NextFoodID: w.nextFoodID,
		BirthsTotal: w.birthsTotal, DeathsTotal: w.deathsTotal,
		FoodEatenTotal: w.foodEatenTotal, FoodRegrown: w.foodRegrown,
		Events: w.Events(), Metrics: w.Metrics(),
		Species: w.Species(), NextSpeciesID: w.nextSpeciesID,
		Extinct: w.extinct, EngineVersion: EngineVersion,
	}
	return json.Marshal(st)
}

// MaxSnapshotBytes caps imported snapshot size (blueprint §10: validate
// imported simulation files; reject oversized imports). 64 MiB comfortably
// fits a 5,000-organism world with its event and metric windows.
const MaxSnapshotBytes = 64 << 20

// UnmarshalSnapshot restores a world from MarshalSnapshot bytes.
// The restored world must tick identically to the original from this point.
func UnmarshalSnapshot(data []byte) (*World, error) {
	if len(data) > MaxSnapshotBytes {
		return nil, fmt.Errorf("snapshot too large: %d bytes (max %d)", len(data), MaxSnapshotBytes)
	}
	var st worldState
	if err := json.Unmarshal(data, &st); err != nil {
		return nil, fmt.Errorf("snapshot decode: %w", err)
	}
	if st.EngineVersion != "" && st.EngineVersion != EngineVersion {
		return nil, fmt.Errorf("snapshot engine %q != current %q", st.EngineVersion, EngineVersion)
	}
	if err := st.Config.Validate(); err != nil {
		return nil, fmt.Errorf("snapshot config: %w", err)
	}
	w := &World{
		Config: st.Config, Seed: st.Seed, Tick: st.Tick,
		Organisms: st.Organisms, Food: st.Food,
		RNG:            NewRNG(st.Seed),
		nextOrganismID: st.NextOrganismID, nextFoodID: st.NextFoodID,
		birthsTotal: st.BirthsTotal, deathsTotal: st.DeathsTotal,
		foodEatenTotal: st.FoodEatenTotal, foodRegrown: st.FoodRegrown,
		events: st.Events, metrics: st.Metrics, extinct: st.Extinct,
		species: st.Species, nextSpeciesID: st.NextSpeciesID,
	}
	w.RNG.SetState(st.RNGState)
	// Older snapshots predate species records: rebuild the founding label
	// from the first living organism so the world remains loadable.
	if len(w.species) == 0 && len(w.Organisms) > 0 {
		w.species = []SpeciesRecord{{ID: "sp-1", FounderGenome: w.Organisms[0].Genome}}
		w.nextSpeciesID = 1
	}
	if w.Organisms == nil {
		w.Organisms = []*Organism{}
	}
	if w.Food == nil {
		w.Food = []*FoodPatch{}
	}
	if err := w.validateState(); err != nil {
		return nil, fmt.Errorf("snapshot state: %w", err)
	}
	for _, o := range w.Organisms {
		if o.Diet == DietCarnivore {
			w.hasCarnivores = true
			break
		}
	}
	return w, nil
}

// validateState rejects malformed or out-of-bounds imported state so a
// hostile file can never inject NaN positions, absurd energy or bad genomes.
func (w *World) validateState() error {
	finite := func(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }
	for _, o := range w.Organisms {
		if o == nil {
			return fmt.Errorf("nil organism")
		}
		if !finite(o.X) || !finite(o.Y) || o.X < 0 || o.X > w.Config.Width || o.Y < 0 || o.Y > w.Config.Height {
			return fmt.Errorf("organism %d position out of bounds", o.ID)
		}
		if !finite(o.Energy) || o.Energy <= 0 || o.Energy > w.Config.EnergyCapacity {
			return fmt.Errorf("organism %d energy %v out of (0,%v]", o.ID, o.Energy, w.Config.EnergyCapacity)
		}
		if err := o.Genome.Validate(); err != nil {
			return fmt.Errorf("organism %d: %w", o.ID, err)
		}
		if o.Diet != DietHerbivore && o.Diet != DietCarnivore {
			return fmt.Errorf("organism %d has unknown diet %q", o.ID, o.Diet)
		}
		if n := len(o.Brain); n != 0 && n != BrainWeights {
			return fmt.Errorf("organism %d brain has %d weights, want %d", o.ID, n, BrainWeights)
		}
		for _, weight := range o.Brain {
			if !finite(weight) || weight < BrainWeightMin || weight > BrainWeightMax {
				return fmt.Errorf("organism %d brain weight %v outside [%v,%v]", o.ID, weight, BrainWeightMin, BrainWeightMax)
			}
		}
	}
	for _, f := range w.Food {
		if f == nil {
			return fmt.Errorf("nil food patch")
		}
		if !finite(f.X) || !finite(f.Y) || f.X < 0 || f.X > w.Config.Width || f.Y < 0 || f.Y > w.Config.Height {
			return fmt.Errorf("food %d position out of bounds", f.ID)
		}
		if !finite(f.Amount) || f.Amount < 0 || !finite(f.Capacity) || f.Capacity <= 0 || f.Amount > f.Capacity {
			return fmt.Errorf("food %d amount %v outside [0,%v]", f.ID, f.Amount, f.Capacity)
		}
	}
	if len(w.Organisms) > w.Config.MaxOrganisms {
		return fmt.Errorf("organism count %d exceeds cap %d", len(w.Organisms), w.Config.MaxOrganisms)
	}
	if len(w.Food) > MaxFoodPatches {
		return fmt.Errorf("food patch count %d exceeds cap %d", len(w.Food), MaxFoodPatches)
	}
	if len(w.species) > MaxSpecies {
		return fmt.Errorf("species count %d exceeds cap %d", len(w.species), MaxSpecies)
	}
	seen := make(map[string]bool, len(w.species))
	for _, sp := range w.species {
		if sp.ID == "" || seen[sp.ID] {
			return fmt.Errorf("invalid or duplicate species id %q", sp.ID)
		}
		seen[sp.ID] = true
		if err := sp.FounderGenome.Validate(); err != nil {
			return fmt.Errorf("species %s: %w", sp.ID, err)
		}
	}
	return nil
}
