package simulation

import (
	"encoding/json"
	"fmt"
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
		Extinct: w.extinct, EngineVersion: EngineVersion,
	}
	return json.Marshal(st)
}

// UnmarshalSnapshot restores a world from MarshalSnapshot bytes.
// The restored world must tick identically to the original from this point.
func UnmarshalSnapshot(data []byte) (*World, error) {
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
	}
	w.RNG.SetState(st.RNGState)
	if w.Organisms == nil {
		w.Organisms = []*Organism{}
	}
	if w.Food == nil {
		w.Food = []*FoodPatch{}
	}
	return w, nil
}
