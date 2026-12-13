package vault

import (
	"cmp"
	"math/rand"
	"slices"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/gridgeom"
	"github.com/sector-f/hexgrid/internal/latticepath"
)

const sqrt3 = 1.7320508075688772935

const (
	// placementTrials is the number of layouts of several vaults that
	// placeVaults compares.
	placementTrials = 8
	// placementCandidates is the number of random cells that placeCenters
	// compares when it chooses the center of each vault.
	placementCandidates = 12
	// minVaultRadius is the smallest radius of a vault's outer wall, in
	// corridor steps. A vault of this radius has one wall around a core band
	// of one ring.
	minVaultRadius = 2
	// edgeClearance is the smallest number of corridor steps between a
	// vault's outer wall and the canvas edge. The rings in between leave room
	// for the paths outside the vaults.
	edgeClearance = 2
	// vaultClearance is the smallest number of corridor steps between the
	// outer walls of two vaults.
	vaultClearance = 3
	// minGateGap is the smallest number of corridor steps between two gates
	// in the same wall.
	minGateGap = 2
)

// lattice holds the corridor cells, which are the lattice positions whose
// coordinates are both multiples of o.CorridorStep. Two corridor cells are
// neighbors if they are o.CorridorStep positions apart along a lattice line.
// Three corridor cells that are neighbors of each other form a triangle, which
// is a cell of the maze. The walls and the trunk lines run along the edges
// between corridor cells, so they can turn or branch only at corridor cells.
type lattice struct {
	o Options
	// cells lists the corridor cells on the canvas in a fixed order, so that
	// every loop over them is deterministic.
	cells []hexgrid.GridPosition
	// inDomain reports whether a position is in cells.
	inDomain map[hexgrid.GridPosition]bool
	// edgeDistance maps each cell to the number of corridor steps to the
	// nearest edge cell. An edge cell has a neighbor off the canvas.
	edgeDistance map[hexgrid.GridPosition]int
}

// newLattice finds the corridor cells. The canvas margin of one pitch leaves
// room for the components at the canvas edge.
func newLattice(o Options) lattice {
	l := lattice{
		o:            o,
		inDomain:     make(map[hexgrid.GridPosition]bool),
		edgeDistance: make(map[hexgrid.GridPosition]int),
	}
	for _, cell := range gridgeom.Cells(o.Width, o.Height, o.Pitch, o.Orientation, o.Pitch) {
		if cell.Q%o.CorridorStep != 0 || cell.R%o.CorridorStep != 0 {
			continue
		}
		position := hexgrid.GridPosition{Q: cell.Q, R: cell.R}
		l.cells = append(l.cells, position)
		l.inDomain[position] = true
	}
	slices.SortFunc(l.cells, comparePositions)

	// A breadth-first search from all edge cells at once measures the
	// distance of every cell to the edge.
	var queue []hexgrid.GridPosition
	for _, cell := range l.cells {
		if l.isEdge(cell) {
			l.edgeDistance[cell] = 0
			queue = append(queue, cell)
		}
	}
	for len(queue) > 0 {
		cell := queue[0]
		queue = queue[1:]
		for _, neighbor := range l.neighbors(cell) {
			if _, seen := l.edgeDistance[neighbor]; !seen {
				l.edgeDistance[neighbor] = l.edgeDistance[cell] + 1
				queue = append(queue, neighbor)
			}
		}
	}
	return l
}

// comparePositions orders positions by R and then by Q.
func comparePositions(a, b hexgrid.GridPosition) int {
	return cmp.Or(cmp.Compare(a.R, b.R), cmp.Compare(a.Q, b.Q))
}

// scaled returns latticepath.Direction(d) scaled by steps.
func scaled(d, steps int) hexgrid.GridPosition {
	unit := latticepath.Direction(d)
	return hexgrid.GridPosition{Q: unit.Q * steps, R: unit.R * steps}
}

// neighbor returns the corridor cell next to cell in direction d. The result
// may be off the canvas.
func (l *lattice) neighbor(cell hexgrid.GridPosition, d int) hexgrid.GridPosition {
	return cell.Add(scaled(d, l.o.CorridorStep))
}

// neighbors returns the neighbors of cell that are on the canvas, in the order
// of latticepath.Directions.
func (l *lattice) neighbors(cell hexgrid.GridPosition) []hexgrid.GridPosition {
	var result []hexgrid.GridPosition
	for d := range 6 {
		if next := l.neighbor(cell, d); l.inDomain[next] {
			result = append(result, next)
		}
	}
	return result
}

// isEdge reports whether a neighbor of cell is off the canvas.
func (l *lattice) isEdge(cell hexgrid.GridPosition) bool {
	return len(l.neighbors(cell)) < 6
}

// distance returns the number of corridor steps between two corridor cells.
func (l *lattice) distance(a, b hexgrid.GridPosition) int {
	return a.DistanceTo(b) / l.o.CorridorStep
}

// ringCells returns the corridor cells at distance radius from center, in
// order around the ring. The ring starts at the corner center+radius*Direction(0),
// and the cells at indexes that are multiples of radius are the six corners.
func (l *lattice) ringCells(center hexgrid.GridPosition, radius int) []hexgrid.GridPosition {
	return ring(center, radius, l.o.CorridorStep)
}

// ring returns the positions at distance radius*step from center that are
// multiples of step along the ring, in order around the ring. The first
// position is the corner center+radius*step*Direction(0).
func ring(center hexgrid.GridPosition, radius, step int) []hexgrid.GridPosition {
	var cells []hexgrid.GridPosition
	for k := range 6 {
		corner := center.Add(scaled(k, radius*step))
		for j := range radius {
			cells = append(cells, corner.Add(scaled(k+2, j*step)))
		}
	}
	return cells
}

// vault is one core with its walls and gates.
type vault struct {
	center hexgrid.GridPosition
	// walls lists the radii of the walls in corridor steps, from the
	// innermost wall to the outer wall.
	walls []int
	// gates lists the gates of each wall, in the order of walls.
	gates [][]gate
}

// gate is an opening in a wall. The wall leaves out the ring edge between the
// corridor cells a and b, so that the triangle inside the edge and the triangle
// outside the edge are connected.
type gate struct {
	a, b hexgrid.GridPosition
	// inner and outer are the corners opposite the edge of the triangles
	// inside and outside the wall.
	inner, outer hexgrid.GridPosition
}

// radius returns the radius of the vault's outer wall in corridor steps.
func (v vault) radius() int {
	return v.walls[len(v.walls)-1]
}

// band returns the index of the band that holds the triangle t. Band 0 is
// the core band inside the innermost wall, and band k lies between walls k-1
// and k. band returns -1 for a triangle outside the vault.
func (v vault) band(l *lattice, t tri) int {
	nearest, farthest := l.distance(v.center, t[0]), l.distance(v.center, t[0])
	for _, corner := range t[1:] {
		d := l.distance(v.center, corner)
		nearest, farthest = min(nearest, d), max(farthest, d)
	}
	if farthest > v.radius() {
		return -1
	}
	for k, radius := range v.walls {
		if nearest < radius {
			return k
		}
	}
	return -1
}

// placeVaults chooses up to o.VaultCount vault centers and gives each vault its
// walls and gates. A single vault sits at the center of the canvas. For several
// vaults, the function tries placementTrials layouts and keeps the one whose
// vaults cover the most area.
func placeVaults(l *lattice, rng *rand.Rand) []vault {
	var centers []hexgrid.GridPosition
	origin := hexgrid.GridPosition{}
	if l.o.VaultCount == 1 && l.inDomain[origin] && l.room(origin, nil) >= minVaultRadius {
		centers = append(centers, origin)
	}
	if l.o.VaultCount > 1 {
		bestArea := -1
		for range placementTrials {
			trial := l.placeCenters(rng)
			area := 0
			for _, center := range trial {
				radius := l.room(center, trial)
				area += radius * radius
			}
			if area > bestArea {
				centers, bestArea = trial, area
			}
		}
	}

	vaults := make([]vault, len(centers))
	for i, center := range centers {
		radius := l.room(center, centers)
		count := min(l.o.Walls, radius/2)
		v := vault{center: center}
		// Integer division spaces the walls evenly. Neighboring walls are at
		// least two steps apart, so that every band holds a ring of cells.
		for k := range count {
			v.walls = append(v.walls, (k+1)*radius/count)
		}
		for _, wallRadius := range v.walls {
			v.gates = append(v.gates, chooseGates(l, rng, center, wallRadius))
		}
		vaults[i] = v
	}
	return vaults
}

// room returns the largest radius, in corridor steps, of a vault at center
// that keeps edgeClearance steps from the canvas edge and vaultClearance steps
// from the vaults at the other centers.
func (l *lattice) room(center hexgrid.GridPosition, centers []hexgrid.GridPosition) int {
	radius := l.edgeDistance[center] - edgeClearance
	for _, other := range centers {
		if other != center {
			radius = min(radius, (l.distance(center, other)-vaultClearance)/2)
		}
	}
	return radius
}

// placeCenters chooses up to o.VaultCount vault centers with Mitchell's
// best-candidate algorithm. For each vault, it draws placementCandidates random
// cells and keeps the one that leaves room for the largest vault, given the
// centers chosen so far. It stops early if no candidate leaves room for a
// vault.
func (l *lattice) placeCenters(rng *rand.Rand) []hexgrid.GridPosition {
	var centers []hexgrid.GridPosition
	for len(centers) < l.o.VaultCount {
		var best hexgrid.GridPosition
		bestRoom := minVaultRadius - 1
		for range placementCandidates {
			candidate := l.cells[rng.Intn(len(l.cells))]
			if slices.Contains(centers, candidate) {
				continue
			}
			if r := l.room(candidate, centers); r > bestRoom {
				best, bestRoom = candidate, r
			}
		}
		if bestRoom < minVaultRadius {
			break
		}
		centers = append(centers, best)
	}
	return centers
}

// chooseGates picks up to o.GatesPerWall openings in the wall of the given
// radius around center. Each opening is one edge of the wall's ring. If the
// wall is long enough, an opening does not touch a corner. Two openings are at
// least minGateGap steps apart.
func chooseGates(l *lattice, rng *rand.Rand, center hexgrid.GridPosition, radius int) []gate {
	cells := l.ringCells(center, radius)
	n := len(cells)
	var gates []gate
	for _, i := range rng.Perm(n) {
		if len(gates) == l.o.GatesPerWall {
			break
		}
		if radius > 2 && (i%radius == 0 || (i+1)%radius == 0) {
			continue
		}
		a, b := cells[i], cells[(i+1)%n]
		tooClose := slices.ContainsFunc(gates, func(g gate) bool {
			return min(l.distance(g.a, a), l.distance(g.a, b), l.distance(g.b, a), l.distance(g.b, b)) < minGateGap
		})
		if tooClose {
			continue
		}
		g := gate{a: a, b: b}
		for _, apex := range l.apexes(a, b) {
			if l.distance(center, apex) < radius {
				g.inner = apex
			} else {
				g.outer = apex
			}
		}
		gates = append(gates, g)
	}
	return gates
}

// apexes returns the corners opposite the edge between the neighboring
// corridor cells a and b of the two triangles that share the edge.
func (l *lattice) apexes(a, b hexgrid.GridPosition) [2]hexgrid.GridPosition {
	d := b.Sub(a)
	k, _ := latticepath.DirectionIndex(hexgrid.GridPosition{Q: d.Q / l.o.CorridorStep, R: d.R / l.o.CorridorStep})
	return [2]hexgrid.GridPosition{a.Add(scaled(k+1, l.o.CorridorStep)), a.Add(scaled(k-1, l.o.CorridorStep))}
}
