package simulation

import "testing"

// recordingPlugin captures hook calls for assertions.
type recordingPlugin struct {
	name     string
	starts   int
	births   []uint64
	deaths   []string // "id:cause"
	ends     int
	ticksEnd []uint64
}

func (p *recordingPlugin) Name() string                      { return p.name }
func (p *recordingPlugin) OnTickStart(w *World)              { p.starts++ }
func (p *recordingPlugin) OnBirth(w *World, child *Organism) { p.births = append(p.births, child.ID) }
func (p *recordingPlugin) OnDeath(w *World, dead *Organism, cause string) {
	p.deaths = append(p.deaths, itoa(int(dead.ID))+":"+cause)
}
func (p *recordingPlugin) OnTickEnd(w *World) {
	p.ends++
	p.ticksEnd = append(p.ticksEnd, w.Tick)
}

func TestPluginHooksFireInOrder(t *testing.T) {
	cfg := DefaultWorldConfig()
	cfg.InitialOrganisms = 2
	cfg.FoodPatches = 1
	rec := &recordingPlugin{name: "recorder"}
	w, err := NewWorldWithPlugins(7, cfg, rec)
	if err != nil {
		t.Fatalf("world: %v", err)
	}
	if got := w.Plugins(); len(got) != 1 || got[0] != "recorder" {
		t.Fatalf("plugins = %v", got)
	}
	for i := 0; i < 5; i++ {
		w.TickOnce()
	}
	if rec.starts != 5 || rec.ends != 5 {
		t.Fatalf("tick hooks = %d starts / %d ends, want 5/5", rec.starts, rec.ends)
	}
	// OnTickEnd observes the post-increment tick.
	for i, tick := range rec.ticksEnd {
		if tick != uint64(i+1) {
			t.Fatalf("end hook tick %d at call %d, want %d", tick, i, i+1)
		}
	}
	births, deaths, _, _ := w.Totals()
	if uint64(len(rec.births)) != births {
		t.Fatalf("birth hooks = %d, world births = %d", len(rec.births), births)
	}
	if uint64(len(rec.deaths)) != deaths {
		t.Fatalf("death hooks = %d, world deaths = %d", len(rec.deaths), deaths)
	}
}

func TestPluginOrderIsRegistrationOrder(t *testing.T) {
	var order []string
	mk := func(name string) Plugin {
		return PluginFuncs{PluginName: name, TickStart: func(*World) { order = append(order, name) }}
	}
	w, _ := NewWorldWithPlugins(1, DefaultWorldConfig(), mk("first"), mk("second"), mk("third"))
	w.TickOnce()
	want := []string{"first", "second", "third"}
	if len(order) != len(want) {
		t.Fatalf("order = %v", order)
	}
	for i := range want {
		if order[i] != want[i] {
			t.Fatalf("order = %v, want %v", order, want)
		}
	}
}

func TestReadOnlyPluginDoesNotChangeDeterminism(t *testing.T) {
	cfg := DefaultWorldConfig()
	plain := mustWorld(t, 42, cfg)
	observed := &recordingPlugin{name: "observer"}
	withPlugin, err := NewWorldWithPlugins(42, cfg, observed)
	if err != nil {
		t.Fatalf("world: %v", err)
	}
	for i := 0; i < 100; i++ {
		plain.TickOnce()
		withPlugin.TickOnce()
	}
	if plain.Hash() != withPlugin.Hash() {
		t.Fatal("a read-only plugin must not change the simulation state")
	}
	if observed.ends != 100 {
		t.Fatalf("plugin saw %d ticks, want 100", observed.ends)
	}
}

func TestPluginFuncsNilFieldsAreNoOps(t *testing.T) {
	w := mustWorld(t, 1, DefaultWorldConfig())
	p := PluginFuncs{}
	if p.Name() != "anonymous" {
		t.Fatalf("default name = %q", p.Name())
	}
	p.OnTickStart(w) // must not panic
	p.OnBirth(w, w.Organisms[0])
	p.OnDeath(w, w.Organisms[0], CauseStarvation)
	p.OnTickEnd(w)
}
