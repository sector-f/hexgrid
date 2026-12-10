package district

import (
	"cmp"
	"slices"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/geometry"
	"github.com/sector-f/hexgrid/internal/gridgeom"
)

const sqrt3 = 1.7320508075688772935

// directions lists the six neighbor offsets in axial coordinates. Each
// direction is 60 degrees from the directions beside it in the list, so
// directions[(i+3)%6] is the opposite of directions[i].
var directions = [6]hexgrid.GridPosition{
	{Q: 1, R: 0},
	{Q: 0, R: 1},
	{Q: -1, R: 1},
	{Q: -1, R: 0},
	{Q: 0, R: -1},
	{Q: 1, R: -1},
}

// direction returns directions[i], and it accepts any integer i.
func direction(i int) hexgrid.GridPosition {
	return directions[((i%6)+6)%6]
}

// lattice holds the lattice positions that the map may use, and their physical
// locations on the canvas.
type lattice struct {
	o Options
	// cells lists the usable positions in a fixed order, so that every loop
	// over them is deterministic.
	cells []hexgrid.GridPosition
	// inDomain reports whether a position is in cells.
	inDomain map[hexgrid.GridPosition]bool
}

// newLattice returns the positions whose centers are at least half a pitch
// from every canvas edge.
func newLattice(o Options) lattice {
	l := lattice{o: o, inDomain: make(map[hexgrid.GridPosition]bool)}
	for _, cell := range gridgeom.Cells(o.Width, o.Height, o.Pitch, o.Orientation, o.Pitch/2) {
		position := hexgrid.GridPosition{Q: cell.Q, R: cell.R}
		l.cells = append(l.cells, position)
		l.inDomain[position] = true
	}
	slices.SortFunc(l.cells, comparePositions)
	return l
}

// point returns the physical center of a position, in inches.
func (l lattice) point(p hexgrid.GridPosition) geometry.Point {
	return gridgeom.PositionToPoint(p.Q, p.R, l.o.Width, l.o.Height, l.o.Pitch, l.o.Orientation)
}

// comparePositions orders positions by R and then by Q.
func comparePositions(a, b hexgrid.GridPosition) int {
	return cmp.Or(cmp.Compare(a.R, b.R), cmp.Compare(a.Q, b.Q))
}

// A face is one triangle of the lattice. Its three corners are mutually
// neighboring positions. Two faces lie on either side of every line between
// neighboring positions, so a partition of the faces into districts puts every
// district border on lattice lines, where traces can follow it.
//
// A face is identified by faceKey, the sum of the axial coordinates of its
// corners. That sum is three times the face's centroid, so it is unique.
type faceKey hexgrid.GridPosition

func newFaceKey(a, b, c hexgrid.GridPosition) faceKey {
	return faceKey{Q: a.Q + b.Q + c.Q, R: a.R + b.R + c.R}
}

// facesBesideEdge returns the two faces on either side of the line from a to
// a+direction(i). The third corner of each face is the common neighbor of a and
// a+direction(i) in the direction beside i.
func facesBesideEdge(a hexgrid.GridPosition, i int) (faceKey, faceKey) {
	b := a.Add(direction(i))
	return newFaceKey(a, b, a.Add(direction(i-1))), newFaceKey(a, b, a.Add(direction(i+1)))
}

// facesAround returns the six faces that have p as a corner.
func facesAround(p hexgrid.GridPosition) [6]faceKey {
	var faces [6]faceKey
	for i := range faces {
		faces[i] = newFaceKey(p, p.Add(direction(i)), p.Add(direction(i+1)))
	}
	return faces
}

// compressPath returns the waypoints of a path of neighboring positions for a
// hexgrid.GridTrace. The result omits the first position, which is the trace's
// start, and keeps only the positions where the path turns and its last position.
func compressPath(path []hexgrid.GridPosition) []hexgrid.GridPosition {
	var waypoints []hexgrid.GridPosition
	for i := 1; i < len(path); i++ {
		last := i == len(path)-1
		if last || path[i].Sub(path[i-1]) != path[i+1].Sub(path[i]) {
			waypoints = append(waypoints, path[i])
		}
	}
	return waypoints
}
