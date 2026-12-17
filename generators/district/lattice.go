package district

import (
	"cmp"
	"slices"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/geometry"
	"github.com/sector-f/hexgrid/internal/gridgeom"
	"github.com/sector-f/hexgrid/internal/latticepath"
)

const sqrt3 = 1.7320508075688772935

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
	for _, cell := range gridgeom.Cells(o.Width, o.Height, o.Pitch, o.Orientation, o.Pitch/2, geometry.Outline{}) {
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
// a+latticepath.Direction(i). The third corner of each face is the common
// neighbor of a and a+latticepath.Direction(i) in the direction beside i.
func facesBesideEdge(a hexgrid.GridPosition, i int) (faceKey, faceKey) {
	b := a.Add(latticepath.Direction(i))
	return newFaceKey(a, b, a.Add(latticepath.Direction(i-1))), newFaceKey(a, b, a.Add(latticepath.Direction(i+1)))
}

// facesAround returns the six faces that have p as a corner.
func facesAround(p hexgrid.GridPosition) [6]faceKey {
	var faces [6]faceKey
	for i := range faces {
		faces[i] = newFaceKey(p, p.Add(latticepath.Direction(i)), p.Add(latticepath.Direction(i+1)))
	}
	return faces
}
