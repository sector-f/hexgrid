// Package hexgrid provides a grid-coordinate scene API for hexagonal artwork.
// It owns axial positions, grid composition types, and the high-level renderer.
// Physical geometry and SVG primitives are implemented by the geometry subpackage.
package hexgrid

// GridPosition identifies a cell in the hexagonal lattice using axial coordinates.
// For pointy-top layouts, positive Q points east and positive R points southeast.
// The origin (0, 0) is at the center of the canvas.
type GridPosition struct {
	Q, R int
}

// Add returns the position that is offset from p by o.
func (p GridPosition) Add(o GridPosition) GridPosition {
	return GridPosition{Q: p.Q + o.Q, R: p.R + o.R}
}

// Sub returns the offset from o to p, so that o.Add(p.Sub(o)) equals p.
func (p GridPosition) Sub(o GridPosition) GridPosition {
	return GridPosition{Q: p.Q - o.Q, R: p.R - o.R}
}

// DistanceTo returns the axial hex distance between p and o, which is the smallest
// number of moves between neighboring cells that leads from one to the other.
func (p GridPosition) DistanceTo(o GridPosition) int {
	d := p.Sub(o)
	return max(abs(d.Q), abs(d.R), abs(d.Q+d.R))
}

func abs(value int) int {
	if value < 0 {
		return -value
	}
	return value
}

// hexSideCount is the number of sides on each cell in the grid.
const hexSideCount = 6

// ComponentStyle selects how many concentric hexagon outlines make up a component.
type ComponentStyle uint8

const (
	ComponentStyleSingle ComponentStyle = iota + 1
	ComponentStyleDouble
	ComponentStyleTriple
)
