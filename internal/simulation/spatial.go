package simulation

import "math"

// spatialGrid buckets food patches by cell so perception only inspects
// nearby patches. Cell size >= max vision keeps queries cheap; correctness
// never depends on the grid (we verify true distance for candidates).
type spatialGrid struct {
	cell   float64
	cols   int
	rows   int
	byCell map[int][]*FoodPatch
}

func newSpatialGrid(width, height, cell float64) *spatialGrid {
	if cell <= 0 {
		cell = 16
	}
	return &spatialGrid{
		cell:   cell,
		cols:   int(math.Ceil(width / cell)),
		rows:   int(math.Ceil(height / cell)),
		byCell: make(map[int][]*FoodPatch),
	}
}

func (g *spatialGrid) index(x, y float64) int {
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

func (g *spatialGrid) add(f *FoodPatch) {
	k := g.index(f.X, f.Y)
	g.byCell[k] = append(g.byCell[k], f)
}

// buildSpatialGrid indexes all food patches for this tick.
func buildSpatialGrid(w *World) *spatialGrid {
	maxVision := VisionMax
	g := newSpatialGrid(w.Config.Width, w.Config.Height, maxVision)
	for _, f := range w.Food {
		g.add(f)
	}
	return g
}

// nearestFoodWithin returns the closest patch with Amount>0 within radius
// of (x,y), scanning only cells overlapped by the search circle.
// Ties (equal distance) break by lower patch ID for determinism: patches
// are appended in ID order and we only replace on strictly smaller distance.
func (g *spatialGrid) nearestFoodWithin(x, y, radius float64) *FoodPatch {
	var best *FoodPatch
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
			for _, f := range g.byCell[cy*g.cols+cx] {
				if f.Amount <= 0 {
					continue
				}
				d := dist(x, y, f.X, f.Y)
				if d <= radius && d < bestDist {
					best, bestDist = f, d
				}
			}
		}
	}
	return best
}

func dist(x1, y1, x2, y2 float64) float64 {
	dx, dy := x2-x1, y2-y1
	return math.Sqrt(dx*dx + dy*dy)
}
