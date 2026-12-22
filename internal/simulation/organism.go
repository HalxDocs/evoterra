package simulation

// CauseOfDeath values recorded on death events (explainable rules).
const (
	CauseStarvation = "starvation"
	CauseOldAge     = "old_age"
	CausePredation  = "predation"
)

// Diets. The empty string means herbivore (the V1 default), so existing
// snapshots and hashes of herbivore-only worlds are unchanged.
const (
	DietHerbivore = ""
	DietCarnivore = "carnivore"
)

// Organism is one simulated entity. Traits live in Genome; everything else
// is current state. Only living organisms are kept in World.Organisms;
// a snapshot of the dead is emitted as an Event.
type Organism struct {
	ID         uint64  `json:"id"`
	ParentID   uint64  `json:"parent_id"` // 0 = founder lineage root
	Generation uint32  `json:"generation"`
	SpeciesID  string  `json:"species_id"`
	X          float64 `json:"x"`
	Y          float64 `json:"y"`
	Energy     float64 `json:"energy"`
	Age        uint32  `json:"age"`
	Alive      bool    `json:"alive"`
	Genome     Genome  `json:"genome"`
	// Diet is inherited: "carnivore" hunts other organisms, empty means
	// herbivore (grazes food patches).
	Diet string `json:"diet,omitempty"`
	// Brain holds NeuralControllers weights (nil = hand-written rules).
	Brain []float64 `json:"brain,omitempty"`

	// LastAction is updated each tick for the inspector:
	// "seek", "wander", "eat", "reproduce", "idle".
	LastAction string `json:"last_action,omitempty"`
	// TargetFoodID is the food patch pursued this tick (0 = none).
	TargetFoodID uint64 `json:"target_food_id,omitempty"`
	// Heading (radians) is the persistent wander direction. Persistent
	// headings give ballistic search instead of a slow random walk, so
	// organisms actually encounter dispersed food patches within a lifetime.
	Heading float64 `json:"heading"`
}

// Health is a derived display vitality 0–100: energy fraction blended with
// age fraction remaining. It never feeds back into rules (death is governed
// by energy and max_age only), so keeping it derived cannot hide energy.
func (o *Organism) Health(energyCapacity float64) float64 {
	if !o.Alive || energyCapacity <= 0 {
		return 0
	}
	energyFrac := o.Energy / energyCapacity
	ageFrac := 1.0
	if o.Genome.MaxAge > 0 {
		ageFrac = 1 - float64(o.Age)/float64(o.Genome.MaxAge)
	}
	if ageFrac < 0 {
		ageFrac = 0
	}
	return 100 * (0.7*energyFrac + 0.3*ageFrac)
}
