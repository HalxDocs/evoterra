package simulation

// Plugin is a Go extension point for the engine (the "plugin/modding API").
// Hooks run at fixed points of the tick, in registration order.
//
// Rules for plugins (enforced by review, documented here because determinism
// is a product guarantee):
//   - Be deterministic: no wall clock, no global randomness, no goroutines.
//   - Treat the world and its organisms as read-only. Do not mutate state,
//     call ticking methods or append to slices you were handed.
//   - If you need randomness, use the world's RNG and accept that consuming
//     draws changes the run (it is then part of the ruleset, not an observer).
//
// Plugins are code, not state: snapshots do not persist them, and a world
// restored from a snapshot has none attached.
type Plugin interface {
	Name() string
	// OnTickStart runs before any phase of the tick.
	OnTickStart(w *World)
	// OnBirth runs for each newborn, before it is appended to the world.
	OnBirth(w *World, child *Organism)
	// OnDeath runs for each organism removed by the death sweep, with the
	// recorded cause (starvation, old_age or predation).
	OnDeath(w *World, dead *Organism, cause string)
	// OnTickEnd runs after the tick counter advanced and metrics sampled.
	OnTickEnd(w *World)
}

// PluginFuncs adapts plain functions into a Plugin (handy for tests and
// small mods). Nil fields are no-ops.
type PluginFuncs struct {
	PluginName string
	TickStart  func(w *World)
	Birth      func(w *World, child *Organism)
	Death      func(w *World, dead *Organism, cause string)
	TickEnd    func(w *World)
}

func (p PluginFuncs) Name() string {
	if p.PluginName == "" {
		return "anonymous"
	}
	return p.PluginName
}
func (p PluginFuncs) OnTickStart(w *World) {
	if p.TickStart != nil {
		p.TickStart(w)
	}
}
func (p PluginFuncs) OnBirth(w *World, child *Organism) {
	if p.Birth != nil {
		p.Birth(w, child)
	}
}
func (p PluginFuncs) OnDeath(w *World, dead *Organism, cause string) {
	if p.Death != nil {
		p.Death(w, dead, cause)
	}
}
func (p PluginFuncs) OnTickEnd(w *World) {
	if p.TickEnd != nil {
		p.TickEnd(w)
	}
}

// Plugins returns the names of the attached plugins in order.
func (w *World) Plugins() []string {
	out := make([]string, len(w.plugins))
	for i, p := range w.plugins {
		out[i] = p.Name()
	}
	return out
}
