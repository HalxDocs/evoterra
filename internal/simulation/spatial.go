package simulation

import "math"

// spatialIndex buckets items by cell so nearby queries only inspect
// neighbouring cells. Cell size >= the largest query radius keeps queries
// cheap; correctness never depends on the grid (true distances are checked).
// Insertion order is preserved inside a cell, so equal-distance ties resolve
// deterministically to the first inserted item.
type spatialIndex[T any] struct {
	cell   float64
	cols   int
	rows   int
	byCell map[int][]T
	pos    func(T) (x, y float64)
}

func newSpatialIndex[T any](width, height, cell float64, pos func(T) (float64, float64)) *spatialIndex[T] {
	if cell <= 0 {
		cell = 16
	}
	return &spatialIndex[T]{
		cell:   cell,
		cols:   int(math.Ceil(width / cell)),
		rows:   int(math.Ceil(height / cell)),
		byCell: make(map[int][]T),
		pos:    pos,
	}
}

func (g *spatialIndex[T]) index(x, y float64) int {
	cx := int(x / g.cell)
	cy := int(y / g.cell)
	if cx < 0 {
		cx = 0
	}
	if cy < 0 {
		cy = 0
	}
	if cx >= g.cols {
		cx = g.cols - 1
	}
	if cy >= g.rows {
		cy = g.rows - 1
	}
	return cy*g.cols + cx
}

func (g *spatialIndex[T]) add(item T) {
	x, y := g.pos(item)
	k := g.index(x, y)
	g.byCell[k] = append(g.byCell[k], item)
}

// nearestWithin returns the closest accepted item within radius.
func (g *spatialIndex[T]) nearestWithin(x, y, radius float64, accept func(T) bool) (T, bool) {
	var zero T
	var best T
	found := false
	bestDist := math.Inf(1)
	minCX := int((x - radius) / g.cell)
	maxCX := int((x + radius) / g.cell)
	minCY := int((y - radius) / g.cell)
	maxCY := int((y + radius) / g.cell)
	if minCX < 0 {
		minCX = 0
	}
	if minCY < 0 {
		minCY = 0
	}
	if maxCX >= g.cols {
		maxCX = g.cols - 1
	}
	if maxCY >= g.rows {
		maxCY = g.rows - 1
	}
	for cy := minCY; cy <= maxCY; cy++ {
		for cx := minCX; cx <= maxCX; cx++ {
			for _, item := range g.byCell[cy*g.cols+cx] {
				if !accept(item) {
					continue
				}
				ix, iy := g.pos(item)
				d := dist(x, y, ix, iy)
				if d <= radius && d < bestDist {
					best, bestDist, found = item, d, true
				}
			}
		}
	}
	if !found {
		return zero, false
	}
	return best, true
}

// foodGrid indexes regenerating food patches.
type foodGrid struct {
	*spatialIndex[*FoodPatch]
}

func buildSpatialGrid(w *World) *foodGrid {
	g := &foodGrid{newSpatialIndex[*FoodPatch](w.Config.Width, w.Config.Height, VisionMax,
		func(f *FoodPatch) (float64, float64) { return f.X, f.Y })}
	for _, f := range w.Food {
		g.add(f)
	}
	return g
}

// nearestFoodWithin returns the closest patch with food left within radius.
func (g *foodGrid) nearestFoodWithin(x, y, radius float64) *FoodPatch {
	f, ok := g.nearestWithin(x, y, radius, func(f *FoodPatch) bool { return f.Amount > 0 })
	if !ok {
		return nil
	}
	return f
}

// preyGrid indexes living herbivores for carnivores to hunt.
type preyGrid struct {
	*spatialIndex[*Organism]
}

func buildPreyGrid(w *World) *preyGrid {
	g := &preyGrid{newSpatialIndex[*Organism](w.Config.Width, w.Config.Height, VisionMax,
		func(o *Organism) (float64, float64) { return o.X, o.Y })}
	for _, o := range w.Organisms {
		if o.Alive && o.Diet != DietCarnivore {
			g.add(o)
		}
	}
	return g
}

// nearestPreyWithin returns the closest living prey within radius.
func (g *preyGrid) nearestPreyWithin(x, y, radius float64) *Organism {
	o, ok := g.nearestWithin(x, y, radius, func(p *Organism) bool { return p.Alive })
	if !ok {
		return nil
	}
	return o
}

func dist(x1, y1, x2, y2 float64) float64 {
	dx, dy := x2-x1, y2-y1
	return math.Sqrt(dx*dx + dy*dy)
}
