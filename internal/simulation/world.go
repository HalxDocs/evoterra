package simulation

import (
	"fmt"
	"math"
)

// Hard limits from blueprint §10 — validation rejects anything beyond them.
const (
	MinWorldWidth, MaxWorldWidth   = 100.0, 4000.0
	MinWorldHeight, MaxWorldHeight = 100.0, 4000.0
	MaxInitialOrganisms            = 2000
	MaxOrganismsCap                = 5000
	MaxFoodPatches                 = 2000
	MinFoodPatches                 = 1
	// MaxCarnivores bounds the predator population founders so hunting
	// cost per tick stays predictable.
	MaxCarnivores = 500
	// MinSeasonPeriod avoids degenerate season cycles (event churn, phase
	// rounding); 0 still means "no seasons".
	MinSeasonPeriod = 10
)

// WorldConfig is the complete, serialisable configuration of a run.
// A run is identified by seed + WorldConfig + EngineVersion.
type WorldConfig struct {
	Width            float64 `json:"width"`
	Height           float64 `json:"height"`
	InitialOrganisms int     `json:"initial_organisms"`
	// Carnivores are extra founders with the carnivore diet (0 = none,
	// the V1 default). They inherit their diet and hunt herbivores.
	Carnivores int `json:"carnivores"`
	// NeuralControllers replaces the hand-written movement policy with a
	// 16-weight brain that is inherited and mutated (V2.0; default off).
	NeuralControllers   bool    `json:"neural_controllers"`
	MaxOrganisms        int     `json:"max_organisms"`
	FoodPatches         int     `json:"food_patches"`
	FoodCapacity        float64 `json:"food_capacity"`
	FoodRegrowthPerTick float64 `json:"food_regrowth_per_tick"`
	EnergyCapacity      float64 `json:"energy_capacity"`
	StartEnergy         float64 `json:"start_energy"`
	ReproductionCost    float64 `json:"reproduction_cost"`
	MinReproAge         uint32  `json:"min_repro_age"`
	MovementCostFactor  float64 `json:"movement_cost_factor"`
	EatRadius           float64 `json:"eat_radius"`
	EatPerTick          float64 `json:"eat_per_tick"`
	MetricsEveryNTicks  uint64  `json:"metrics_every_n_ticks"`
	SeasonPeriod        uint64  `json:"season_period"` // 0 = no seasons
	SeasonMinFactor     float64 `json:"season_min_factor"`
	// SpeciationThreshold is the normalised genetic distance at which an
	// offspring founds a new species label. 0 disables speciation.
	SpeciationThreshold float64 `json:"speciation_threshold"`
	FounderGenome       Genome  `json:"founder_genome"`
	// FounderJitter, when true, perturbs each founder genome by seed.
	// Default presets keep it false so experiments start comparable.
	FounderJitter bool `json:"founder_jitter"`
}

// DefaultWorldConfig returns the Balanced Meadow configuration.
func DefaultWorldConfig() WorldConfig {
	return WorldConfig{
		Width:               800,
		Height:              600,
		InitialOrganisms:    100,
		Carnivores:          0,
		NeuralControllers:   false,
		MaxOrganisms:        5000,
		FoodPatches:         120,
		FoodCapacity:        50,
		FoodRegrowthPerTick: 0.20,
		EnergyCapacity:      100,
		StartEnergy:         50,
		ReproductionCost:    25,
		MinReproAge:         20,
		MovementCostFactor:  0.10,
		EatRadius:           1.5,
		EatPerTick:          2.0,
		MetricsEveryNTicks:  10,
		SeasonPeriod:        0,
		SeasonMinFactor:     0.25,
		SpeciationThreshold: 0.15,
		FounderGenome:       DefaultGenome(),
		FounderJitter:       false,
	}
}

// Validate enforces every blueprint limit; API surfaces these as 400s.
func (c WorldConfig) Validate() error {
	bad := func(format string, args ...any) error { return fmt.Errorf(format, args...) }
	if math.IsNaN(c.Width) || c.Width < MinWorldWidth || c.Width > MaxWorldWidth {
		return bad("width %v outside [%v,%v]", c.Width, MinWorldWidth, MaxWorldWidth)
	}
	if math.IsNaN(c.Height) || c.Height < MinWorldHeight || c.Height > MaxWorldHeight {
		return bad("height %v outside [%v,%v]", c.Height, MinWorldHeight, MaxWorldHeight)
	}
	if c.InitialOrganisms < 0 || c.InitialOrganisms > MaxInitialOrganisms {
		return bad("initial_organisms %d outside [0,%d]", c.InitialOrganisms, MaxInitialOrganisms)
	}
	if c.MaxOrganisms < 1 || c.MaxOrganisms > MaxOrganismsCap {
		return bad("max_organisms %d outside [1,%d]", c.MaxOrganisms, MaxOrganismsCap)
	}
	if c.InitialOrganisms > c.MaxOrganisms {
		return bad("initial_organisms %d exceeds max_organisms %d", c.InitialOrganisms, c.MaxOrganisms)
	}
	if c.Carnivores < 0 || c.Carnivores > MaxCarnivores {
		return bad("carnivores %d outside [0,%d]", c.Carnivores, MaxCarnivores)
	}
	if c.InitialOrganisms+c.Carnivores > c.MaxOrganisms {
		return bad("initial organisms + carnivores exceeds max_organisms %d", c.MaxOrganisms)
	}
	if c.FoodPatches < MinFoodPatches || c.FoodPatches > MaxFoodPatches {
		return bad("food_patches %d outside [%d,%d]", c.FoodPatches, MinFoodPatches, MaxFoodPatches)
	}
	if c.FoodCapacity <= 0 || c.FoodCapacity > 10000 {
		return bad("food_capacity %v outside (0,10000]", c.FoodCapacity)
	}
	if c.FoodRegrowthPerTick < 0 || c.FoodRegrowthPerTick > 100 {
		return bad("food_regrowth_per_tick %v outside [0,100]", c.FoodRegrowthPerTick)
	}
	if c.EnergyCapacity <= 0 || c.EnergyCapacity > 10000 {
		return bad("energy_capacity %v outside (0,10000]", c.EnergyCapacity)
	}
	if c.StartEnergy <= 0 || c.StartEnergy > c.EnergyCapacity {
		return bad("start_energy %v must be in (0, energy_capacity]", c.StartEnergy)
	}
	if c.ReproductionCost <= 0 || c.ReproductionCost >= c.EnergyCapacity {
		return bad("reproduction_cost %v must be in (0, energy_capacity)", c.ReproductionCost)
	}
	if c.MovementCostFactor < 0 || c.MovementCostFactor > 10 {
		return bad("movement_cost_factor %v outside [0,10]", c.MovementCostFactor)
	}
	if c.EatRadius <= 0 || c.EatRadius > 100 {
		return bad("eat_radius %v outside (0,100]", c.EatRadius)
	}
	if c.EatPerTick <= 0 || c.EatPerTick > 1000 {
		return bad("eat_per_tick %v outside (0,1000]", c.EatPerTick)
	}
	if c.MetricsEveryNTicks == 0 || c.MetricsEveryNTicks > 100000 {
		return bad("metrics_every_n_ticks %d outside [1,100000]", c.MetricsEveryNTicks)
	}
	if c.SeasonPeriod > 0 {
		if c.SeasonPeriod < MinSeasonPeriod {
			return bad("season_period %d below minimum %d (0 disables seasons)", c.SeasonPeriod, MinSeasonPeriod)
		}
		if c.SeasonMinFactor < 0 || c.SeasonMinFactor > 1 {
			return bad("season_min_factor %v outside [0,1]", c.SeasonMinFactor)
		}
	}
	if c.SpeciationThreshold < 0 || c.SpeciationThreshold > 1 {
		return bad("speciation_threshold %v outside [0,1]", c.SpeciationThreshold)
	}
	if err := c.FounderGenome.Validate(); err != nil {
		return err
	}
	return nil
}

// World is the full mutable simulation state. Deterministic: given the
// same seed+config, every method evolves it identically.
type World struct {
	Config    WorldConfig  `json:"config"`
	Seed      int64        `json:"seed"`
	Tick      uint64       `json:"tick"`
	Organisms []*Organism  `json:"organisms"`
	Food      []*FoodPatch `json:"food"`
	RNG       *RNG         `json:"-"`

	nextOrganismID uint64
	nextFoodID     uint64
	birthsTotal    uint64
	deathsTotal    uint64
	foodEatenTotal float64
	foodRegrown    float64 // external energy input, tracked for honesty
	events         []Event
	metrics        []MetricsSample
	lastSeasonBand string
	hasCarnivores  bool
	plugins        []Plugin
	species        []SpeciesRecord
	nextSpeciesID  uint64
	// per-interval counters reset at each metrics sample
	intervalBirths uint64
	intervalDeaths uint64
	intervalEaten  float64
	extinct        bool
}

// NewWorld builds a world deterministically from seed+config.
// Food is placed first, then founder organisms — fixed draw order.
func NewWorld(seed int64, cfg WorldConfig) (*World, error) {
	return NewWorldWithPlugins(seed, cfg)
}

// NewWorldWithPlugins is NewWorld plus deterministic observer plugins
// (see Plugin). Plugins are not persisted in snapshots.
func NewWorldWithPlugins(seed int64, cfg WorldConfig, plugins ...Plugin) (*World, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	w := &World{Config: cfg, Seed: seed, RNG: NewRNG(seed), plugins: plugins}
	w.nextOrganismID = 1
	w.nextFoodID = 1

	for i := 0; i < cfg.FoodPatches; i++ {
		w.Food = append(w.Food, &FoodPatch{
			ID:       w.nextFoodID,
			X:        w.RNG.Range(0, cfg.Width),
			Y:        w.RNG.Range(0, cfg.Height),
			Amount:   cfg.FoodCapacity * 0.8,
			Capacity: cfg.FoodCapacity,
		})
		w.nextFoodID++
	}
	for i := 0; i < cfg.InitialOrganisms; i++ {
		genome := cfg.FounderGenome
		if cfg.FounderJitter {
			genome = genome.Mutate(w.RNG)
		}
		w.Organisms = append(w.Organisms, &Organism{
			ID:         w.nextOrganismID,
			ParentID:   0,
			Generation: 0,
			SpeciesID:  "sp-1",
			X:          w.RNG.Range(0, cfg.Width),
			Y:          w.RNG.Range(0, cfg.Height),
			Energy:     cfg.StartEnergy,
			Alive:      true,
			Genome:     genome,
			Brain:      w.founderBrain(cfg),
		})
		w.nextOrganismID++
	}
	// Carnivore founders: same genome distribution, different diet. With
	// Carnivores == 0 this loop consumes no random draws, so herbivore-only
	// worlds (and their hashes) are exactly unchanged.
	for i := 0; i < cfg.Carnivores; i++ {
		genome := cfg.FounderGenome
		if cfg.FounderJitter {
			genome = genome.Mutate(w.RNG)
		}
		w.Organisms = append(w.Organisms, &Organism{
			ID:         w.nextOrganismID,
			ParentID:   0,
			Generation: 0,
			SpeciesID:  "sp-1",
			X:          w.RNG.Range(0, cfg.Width),
			Y:          w.RNG.Range(0, cfg.Height),
			Energy:     cfg.StartEnergy,
			Alive:      true,
			Genome:     genome,
			Diet:       DietCarnivore,
			Brain:      w.founderBrain(cfg),
		})
		w.nextOrganismID++
	}
	// Founding species label: the first founder's genome is the reference
	// (with jitter disabled this is exactly the configured founder genome).
	w.nextSpeciesID = 1
	ref := cfg.FounderGenome
	if len(w.Organisms) > 0 {
		ref = w.Organisms[0].Genome
	}
	w.species = append(w.species, SpeciesRecord{ID: "sp-1", FounderGenome: ref})
	w.hasCarnivores = cfg.Carnivores > 0
	if cfg.SeasonPeriod > 0 {
		w.lastSeasonBand = seasonBand(w.SeasonFactor())
	}
	w.sampleMetrics()
	return w, nil
}

// founderBrain returns random weights when neural controllers are enabled.
// Disabled worlds draw nothing, keeping the RNG stream unchanged.
func (w *World) founderBrain(cfg WorldConfig) []float64 {
	if !cfg.NeuralControllers {
		return nil
	}
	return randomBrain(w.RNG)
}

// ClampPosition pulls (x,y) inside world bounds.
func (w *World) ClampPosition(x, y float64) (float64, float64) {
	if x < 0 {
		x = 0
	}
	if y < 0 {
		y = 0
	}
	if x > w.Config.Width {
		x = w.Config.Width
	}
	if y > w.Config.Height {
		y = w.Config.Height
	}
	return x, y
}

// Population returns the number of living organisms.
func (w *World) Population() int { return len(w.Organisms) }

// OrganismByID finds a living organism (nil if absent/dead).
func (w *World) OrganismByID(id uint64) *Organism {
	for _, o := range w.Organisms {
		if o.ID == id {
			return o
		}
	}
	return nil
}

// Totals exposes cumulative counters for API/UI display.
func (w *World) Totals() (births, deaths uint64, foodEaten, foodRegrown float64) {
	return w.birthsTotal, w.deathsTotal, w.foodEatenTotal, w.foodRegrown
}

// IsExtinct reports whether the population has reached zero after having lived.
func (w *World) IsExtinct() bool { return w.extinct }
