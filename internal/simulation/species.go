package simulation

import (
	"math"
	"strconv"
)

// MaxSpecies bounds the species registry so a mutated import cannot grow it
// without limit.
const MaxSpecies = 10000

// SpeciesRecord is one founding lineage label. Classification is deliberately
// basic (blueprint §3): an offspring keeps its parent's species unless its
// genome has drifted further than SpeciationThreshold from that species'
// founding genome, in which case a new species is registered.
type SpeciesRecord struct {
	ID            string `json:"id"`
	ParentID      string `json:"parent_id,omitempty"`
	FounderGenome Genome `json:"founder_genome"`
	BornTick      uint64 `json:"born_tick"`
}

// EventSpeciation marks a lineage splitting into a new species label.
const EventSpeciation = "speciation"

// Species returns a copy of the registered species, oldest first.
func (w *World) Species() []SpeciesRecord {
	out := make([]SpeciesRecord, len(w.species))
	copy(out, w.species)
	return out
}

// SpeciesCount reports how many distinct species are alive right now.
// Counting is order-independent, so it is deterministic.
func (w *World) SpeciesCount() int {
	seen := make(map[string]struct{}, len(w.species))
	for _, o := range w.Organisms {
		seen[o.SpeciesID] = struct{}{}
	}
	return len(seen)
}

func (w *World) speciesByID(id string) *SpeciesRecord {
	for i := range w.species {
		if w.species[i].ID == id {
			return &w.species[i]
		}
	}
	return nil
}

// registerSpecies adds a species record (deterministic ID from a counter).
func (w *World) registerSpecies(parentID string, founder Genome) string {
	w.nextSpeciesID++
	id := "sp-" + strconv.FormatUint(w.nextSpeciesID, 10)
	w.species = append(w.species, SpeciesRecord{
		ID: id, ParentID: parentID, FounderGenome: founder, BornTick: w.Tick,
	})
	return id
}

// classifySpecies decides an offspring's species label by nearest founding
// genome. Within the threshold it joins the nearest cluster; beyond it, it
// founds a new species (unless the registry is at its cap). With
// SpeciationThreshold == 0 classification is disabled (always inherits).
func (w *World) classifySpecies(parentSpecies string, child Genome) string {
	if w.Config.SpeciationThreshold <= 0 {
		return parentSpecies
	}
	bestID := parentSpecies
	bestDist := math.Inf(1)
	for i := range w.species {
		d := child.Distance(w.species[i].FounderGenome)
		if d < bestDist {
			bestDist = d
			bestID = w.species[i].ID
		}
	}
	if bestDist <= w.Config.SpeciationThreshold {
		return bestID
	}
	if len(w.species) >= MaxSpecies {
		return parentSpecies // registry cap: inherit rather than grow
	}
	id := w.registerSpecies(bestID, child)
	w.emit(Event{Type: EventSpeciation, Detail: bestID + " -> " + id})
	return id
}
