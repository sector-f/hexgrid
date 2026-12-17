package dendrite

import (
	"cmp"
	"math"
	"math/rand"
	"slices"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/geometry"
	"github.com/sector-f/hexgrid/internal/gridgeom"
	"github.com/sector-f/hexgrid/internal/latticepath"
)

const sqrt3 = 1.7320508075688772935

const (
	// rootCandidates is the number of random cells that placeRoots compares
	// when it chooses each root.
	rootCandidates = 12
	// centerRadiusScale is the radius of the area around the canvas center
	// that holds the roots for RootPlacementCenter, as a fraction of the
	// diameter of the largest circle around the center that fits inside the
	// outline. For a rectangle, that diameter is the shorter canvas side.
	centerRadiusScale = 0.2
)

// lattice holds the growth cells of the canvas.
//
// The growth cells are the lattice positions whose coordinates are both
// multiples of o.GrowthStep. Two growth cells are neighbors if they are
// o.GrowthStep positions apart along a lattice line, so a branch between them
// is a straight run of o.GrowthStep steps. Branches can therefore turn or fork
// only at growth cells, and two branches never cross between growth cells.
//
// The generator refers to a growth cell by its index in cells.
type lattice struct {
	o Options
	// cells lists the growth cells on the canvas, ordered by R and then by Q,
	// so that every loop over them is deterministic.
	cells []hexgrid.GridPosition
	// index maps the position of each growth cell to its index in cells.
	index map[hexgrid.GridPosition]int
	// neighbors lists the neighbors of each cell that are on the canvas, in
	// the order of latticepath.Directions.
	neighbors [][]int
	// points holds the physical center of each cell, in inches.
	points []geometry.Point
}

// newLattice finds the growth cells of the canvas and their neighbors.
func newLattice(o Options) lattice {
	l := lattice{o: o, index: make(map[hexgrid.GridPosition]int)}
	// The margin of one pitch leaves room for the components at the roots,
	// whose radius is at most one pitch.
	for _, cell := range gridgeom.Cells(o.Width, o.Height, o.Pitch, o.Orientation, o.Pitch, o.Outline()) {
		if cell.Q%o.GrowthStep == 0 && cell.R%o.GrowthStep == 0 {
			l.cells = append(l.cells, hexgrid.GridPosition{Q: cell.Q, R: cell.R})
		}
	}
	slices.SortFunc(l.cells, func(a, b hexgrid.GridPosition) int {
		return cmp.Or(cmp.Compare(a.R, b.R), cmp.Compare(a.Q, b.Q))
	})
	for i, cell := range l.cells {
		l.index[cell] = i
		l.points = append(l.points, gridgeom.PositionToPoint(cell.Q, cell.R, o.Width, o.Height, o.Pitch, o.Orientation))
	}
	l.neighbors = make([][]int, len(l.cells))
	for i := range l.cells {
		for _, d := range latticepath.Directions {
			if neighbor, ok := l.offset(i, d, 1); ok {
				l.neighbors[i] = append(l.neighbors[i], neighbor)
			}
		}
	}
	return l
}

// offset returns the growth cell that is distance growth cells away from cell
// in the direction d, and it reports false if that cell is off the canvas.
func (l *lattice) offset(cell int, d hexgrid.GridPosition, distance int) (int, bool) {
	scale := distance * l.o.GrowthStep
	target, ok := l.index[l.cells[cell].Add(hexgrid.GridPosition{Q: d.Q * scale, R: d.R * scale})]
	return target, ok
}

// distance returns the number of growth cells between two cells along the
// lattice lines.
func (l *lattice) distance(a, b int) int {
	return l.cells[a].DistanceTo(l.cells[b]) / l.o.GrowthStep
}

// nearestEdge returns the edge of the outline that is closest to cell, as one
// of the RootPlacement constants for the edges. The left and right edges are
// the sides of the outline, which slant if the top and bottom widths differ.
func (l *lattice) nearestEdge(cell int) string {
	top, right, bottom, left := l.o.Outline().EdgeDistances(l.points[cell], l.o.Width, l.o.Height)
	edge, distance := RootPlacementLeft, left
	for _, candidate := range []struct {
		edge     string
		distance float64
	}{
		{RootPlacementRight, right},
		{RootPlacementTop, top},
		{RootPlacementBottom, bottom},
	} {
		if candidate.distance < distance {
			edge, distance = candidate.edge, candidate.distance
		}
	}
	return edge
}

// rootCandidates returns the cells that o.RootPlacement allows as roots. A cell
// is on the canvas edge if one of its six neighbors is off the canvas.
func (l *lattice) rootCandidates() []int {
	var candidates []int
	switch l.o.RootPlacement {
	case RootPlacementScattered:
		for cell := range l.cells {
			candidates = append(candidates, cell)
		}
	case RootPlacementCenter:
		// The cell nearest the center comes first, so that a single root is
		// at the center. It is also a candidate on a canvas so small that no
		// cell is within the radius.
		center := geometry.Point{X: l.o.Width / 2, Y: l.o.Height / 2}
		distanceToCenter := func(cell int) float64 {
			return math.Hypot(l.points[cell].X-center.X, l.points[cell].Y-center.Y)
		}
		nearest := 0
		for cell := range l.cells {
			if distanceToCenter(cell) < distanceToCenter(nearest) {
				nearest = cell
			}
		}
		candidates = append(candidates, nearest)
		radius := centerRadiusScale * 2 * l.o.Outline().CenterRadius(l.o.Width, l.o.Height)
		for cell := range l.cells {
			if cell != nearest && distanceToCenter(cell) <= radius {
				candidates = append(candidates, cell)
			}
		}
	default:
		for cell := range l.cells {
			if len(l.neighbors[cell]) == 6 {
				continue
			}
			if l.o.RootPlacement == RootPlacementEdge || l.nearestEdge(cell) == l.o.RootPlacement {
				candidates = append(candidates, cell)
			}
		}
	}
	return candidates
}

// placeRoots chooses up to o.RootCount well-separated roots among the cells
// that o.RootPlacement allows. The method uses Mitchell's best-candidate
// algorithm: for each root, it draws rootCandidates random cells and keeps the
// one that is farthest from the roots chosen so far. With RootPlacementCenter,
// the first root is the cell nearest the canvas center.
func (l *lattice) placeRoots(rng *rand.Rand) []int {
	candidates := l.rootCandidates()
	count := min(l.o.RootCount, len(candidates))
	var roots []int
	if l.o.RootPlacement == RootPlacementCenter {
		roots = append(roots, candidates[0])
	}
	for len(roots) < count {
		best, bestDistance := 0, -1
		for range rootCandidates {
			candidate := candidates[rng.Intn(len(candidates))]
			if slices.Contains(roots, candidate) {
				continue
			}
			distance := math.MaxInt
			for _, root := range roots {
				distance = min(distance, l.distance(candidate, root))
			}
			if distance > bestDistance {
				best, bestDistance = candidate, distance
			}
		}
		// Every candidate was already a root, which can happen only if there
		// are few candidates. The next round draws new candidates.
		if bestDistance < 0 {
			continue
		}
		roots = append(roots, best)
	}
	return roots
}

// tree holds the trees that grow on a lattice. Each growth cell belongs to at
// most one tree, and each cell in a tree, except a root, has one parent, which
// is one of its neighbors.
type tree struct {
	// parent maps each cell to its parent, or to -1 if the cell is a root or
	// is not in a tree.
	parent []int
	// inTree reports whether each cell is in a tree.
	inTree []bool
	// order lists the cells of the trees in the order in which they joined.
	// Every cell comes after its parent.
	order []int
	// roots lists the roots, one for each tree.
	roots []int
}

// newTree returns trees that consist only of the given roots.
func newTree(cellCount int, roots []int) tree {
	t := tree{parent: make([]int, cellCount), inTree: make([]bool, cellCount)}
	for i := range t.parent {
		t.parent[i] = -1
	}
	for _, root := range roots {
		t.add(root, -1)
	}
	t.roots = slices.Clone(roots)
	return t
}

// add adds cell to the trees as a child of parent. A parent of -1 makes the
// cell a root.
func (t *tree) add(cell, parent int) {
	t.parent[cell] = parent
	t.inTree[cell] = true
	t.order = append(t.order, cell)
}
