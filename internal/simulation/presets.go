package simulation

// Preset names (API-stable identifiers).
const (
	PresetBalancedMeadow       = "balanced-meadow"
	PresetScarceResources      = "scarce-resources"
	PresetFastWorld            = "fast-world"
	PresetHighMutation         = "high-mutation"
	PresetShortSeason          = "short-season"
	PresetPredatorIntroduction = "predator-introduction"
	PresetNeuralControllers    = "neural-controllers"
)

// Preset describes one named experiment configuration.
type Preset struct {
	Name        string      `json:"name"`
	Label       string      `json:"label"`
	Description string      `json:"description"`
	Question    string      `json:"question"` // what to observe
	Config      WorldConfig `json:"config"`
}

// Presets returns all V1 experiment presets (blueprint §4).
func Presets() []Preset {
	base := DefaultWorldConfig()

	scarce := base
	scarce.FoodPatches = 40
	scarce.FoodCapacity = 30
	scarce.FoodRegrowthPerTick = 0.05
	scarce.InitialOrganisms = 80

	fast := base
	fast.FoodPatches = 300
	fast.FoodCapacity = 80
	fast.FoodRegrowthPerTick = 0.80
	fast.InitialOrganisms = 150

	highMut := base
	highMut.FounderGenome = base.FounderGenome
	highMut.FounderGenome.MutationRate = 0.20
	// Tighter species threshold: high mutation should produce visible
	// lineage diversity within a few thousand ticks.
	highMut.SpeciationThreshold = 0.10

	season := base
	season.SeasonPeriod = 500
	season.SeasonMinFactor = 0.10

	neural := base
	neural.NeuralControllers = true

	predator := base
	// More plant food sustains the prey base that predators feed on.
	predator.FoodPatches = 200
	predator.FoodRegrowthPerTick = 0.35
	predator.Carnivores = 15

	return []Preset{
		{Name: PresetBalancedMeadow, Label: "Balanced Meadow",
			Description: "Moderate food, moderate regrowth.",
			Question:    "Does the population stabilise?",
			Config:      base},
		{Name: PresetScarceResources, Label: "Scarce Resources",
			Description: "Low food, slow regrowth.",
			Question:    "Which traits correlate with survival?",
			Config:      scarce},
		{Name: PresetFastWorld, Label: "Fast World",
			Description: "High food and high regrowth.",
			Question:    "How quickly can population grow?",
			Config:      fast},
		{Name: PresetHighMutation, Label: "High Mutation",
			Description: "Founder mutation rate raised to 0.20.",
			Question:    "How much trait diversity emerges?",
			Config:      highMut},
		{Name: PresetNeuralControllers, Label: "Neural Controllers",
			Description: "Organisms driven by a 16-weight neural brain.",
			Question:    "What behaviours emerge from selection on brains?",
			Config:      neural},
		{Name: PresetPredatorIntroduction, Label: "Predator Introduction",
			Description: "Balanced Meadow plus 15 carnivore founders.",
			Question:    "Do predator and prey populations cycle?",
			Config:      predator},
		{Name: PresetShortSeason, Label: "Short Season",
			Description: "500-tick seasons with deep famine troughs.",
			Question:    "Can the population survive resource shocks?",
			Config:      season},
	}
}

// PresetByName looks up a preset by API name.
func PresetByName(name string) (Preset, bool) {
	for _, p := range Presets() {
		if p.Name == name {
			return p, true
		}
	}
	return Preset{}, false
}
