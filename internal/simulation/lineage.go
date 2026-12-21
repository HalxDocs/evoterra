package simulation

// LineageNode is one organism in an ancestor chain. Dead organisms are not
// kept in World.Organisms, so the chain is reconstructed from the bounded
// event window: it is complete only while ancestors' born/died events have
// not been evicted (MaxEvents). Missing links end the chain early.
type LineageNode struct {
	ID       uint64 `json:"id"`
	ParentID uint64 `json:"parent_id"`
	BornTick uint64 `json:"born_tick"`
	DiedTick uint64 `json:"died_tick"` // 0 = not seen dead in the window
	Cause    string `json:"cause,omitempty"`
}

// MaxLineageDepth bounds the ancestor walk defensively.
const MaxLineageDepth = 512

// LineageOf returns the ancestor chain for organism id, nearest first.
// The first node is the organism itself when its birth is in the window.
func (w *World) LineageOf(id uint64) []LineageNode {
	born := make(map[uint64]Event, len(w.events))
	died := make(map[uint64]Event, len(w.events))
	for _, e := range w.events {
		switch e.Type {
		case EventBorn:
			born[e.EntityID] = e
		case EventDied:
			died[e.EntityID] = e
		}
	}
	chain := make([]LineageNode, 0, 8)
	seen := make(map[uint64]bool, 8)
	if w.OrganismByID(id) == nil {
		if _, okBorn := born[id]; !okBorn {
			if _, okDied := died[id]; !okDied {
				return chain // never existed in this world's visible history
			}
		}
	}
	for cur := id; cur != 0 && len(chain) < MaxLineageDepth; {
		if seen[cur] {
			break // defensive: never loop on corrupt history
		}
		seen[cur] = true
		node := LineageNode{ID: cur}
		if e, ok := born[cur]; ok {
			node.ParentID = e.ParentID
			node.BornTick = e.Tick
		}
		if e, ok := died[cur]; ok {
			node.DiedTick = e.Tick
			node.Cause = e.Cause
		}
		chain = append(chain, node)
		cur = node.ParentID
	}
	return chain
}
