package vault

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
	// packingTrials is the number of sweep directions that packCenters tries
	// for each radius.
	packingTrials = 24
	// inflateRounds is the number of times that inflate moves and grows each
	// vault.
	inflateRounds = 3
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
	for _, cell := range gridgeom.Cells(o.Width, o.Height, o.Pitch, o.Orientation, o.Pitch, geometry.Outline{}) {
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

// placeVaults places up to o.VaultCount vaults and gives each vault its walls
// and gates. It packs vaults of one radius as large as possible with
// packCenters, and it then moves the vaults apart and lets each of them grow
// into the free space around it with inflate. If the canvas has no room for
// o.VaultCount vaults, placeVaults places fewer.
func placeVaults(l *lattice, rng *rand.Rand) []vault {
	var centers []hexgrid.GridPosition
	radius := 0
	for count := l.o.VaultCount; count > 0 && centers == nil; count-- {
		centers, radius = l.packCenters(count, rng)
	}
	if centers == nil {
		return nil
	}
	centers, radii := l.inflate(centers, radius, rng)

	vaults := make([]vault, len(centers))
	for i, center := range centers {
		count := min(l.o.Walls, radii[i]/2)
		v := vault{center: center}
		// Integer division spaces the walls evenly. Neighboring walls are at
		// least two steps apart, so that every band holds a ring of cells.
		for k := range count {
			v.walls = append(v.walls, (k+1)*radii[i]/count)
		}
		for _, wallRadius := range v.walls {
			v.gates = append(v.gates, chooseGates(l, rng, center, wallRadius))
		}
		vaults[i] = v
	}
	return vaults
}

// edgeRoom returns the largest radius, in corridor steps, of a vault at center
// that keeps edgeClearance steps from the canvas edge.
func (l *lattice) edgeRoom(center hexgrid.GridPosition) int {
	return l.edgeDistance[center] - edgeClearance
}

// packCenters finds a large radius at which count vaults of that radius fit on
// the canvas, and it returns their centers and the radius. Two vaults of radius
// r fit if their centers are at least 2r+vaultClearance steps apart. It
// prepares packingTrials random sweep orders, and it binary searches the
// radii from minVaultRadius to the largest radius that the canvas allows. At
// each radius, it tries every sweep order with sweepPack. At the radius it
// finds, it picks one of the packings that succeed at random. It returns nil if
// count vaults do not fit even at minVaultRadius.
//
// The binary search assumes that if no sweep order packs the vaults at one
// radius, none packs them at a larger radius. Greedy packings can break that
// rule, so the search can rarely settle one step below the largest radius at
// which a sweep order succeeds. inflate makes up for such a step.
func (l *lattice) packCenters(count int, rng *rand.Rand) ([]hexgrid.GridPosition, int) {
	largest := 0
	for _, cell := range l.cells {
		largest = max(largest, l.edgeRoom(cell))
	}
	orders := make([][]hexgrid.GridPosition, packingTrials)
	for i := range orders {
		orders[i] = l.sweepOrder(rng.Float64() * 2 * math.Pi)
	}

	var best [][]hexgrid.GridPosition
	bestRadius := 0
	low, high := minVaultRadius, largest
	for low <= high {
		radius := (low + high) / 2
		var packings [][]hexgrid.GridPosition
		for _, order := range orders {
			if centers := l.sweepPack(order, count, radius); centers != nil {
				packings = append(packings, centers)
			}
		}
		if len(packings) > 0 {
			best, bestRadius = packings, radius
			low = radius + 1
		} else {
			high = radius - 1
		}
	}
	if best == nil {
		return nil, 0
	}
	return best[rng.Intn(len(best))], bestRadius
}

// sweepOrder returns the corridor cells in the order in which a line that
// moves across the canvas in the direction of angle reaches them. The angle is
// measured in radians in the plane of the SVG.
func (l *lattice) sweepOrder(angle float64) []hexgrid.GridPosition {
	dx, dy := math.Cos(angle), math.Sin(angle)
	type swept struct {
		cell hexgrid.GridPosition
		key  float64
	}
	cells := make([]swept, len(l.cells))
	for i, cell := range l.cells {
		point := gridgeom.PositionToPoint(cell.Q, cell.R, l.o.Width, l.o.Height, l.o.Pitch, l.o.Orientation)
		cells[i] = swept{cell: cell, key: point.X*dx + point.Y*dy}
	}
	slices.SortStableFunc(cells, func(a, b swept) int { return cmp.Compare(a.key, b.key) })
	order := make([]hexgrid.GridPosition, len(cells))
	for i, c := range cells {
		order[i] = c.cell
	}
	return order
}

// sweepPack places count vaults of the given radius greedily. It visits the
// cells in order, and it places a vault at each cell that leaves room for the
// vault and lies far enough from the vaults placed before. If order is a sweep
// order, the sweep packs the vaults against one side of the canvas and against
// each other, which leaves the rest of the canvas free for more vaults.
// sweepPack returns nil if fewer than count vaults fit.
func (l *lattice) sweepPack(order []hexgrid.GridPosition, count, radius int) []hexgrid.GridPosition {
	var centers []hexgrid.GridPosition
	for _, cell := range order {
		if l.edgeRoom(cell) < radius {
			continue
		}
		farEnough := !slices.ContainsFunc(centers, func(center hexgrid.GridPosition) bool {
			return l.distance(center, cell) < 2*radius+vaultClearance
		})
		if farEnough {
			centers = append(centers, cell)
			if len(centers) == count {
				return centers
			}
		}
	}
	return nil
}

// inflate returns new centers and radii for vaults that packCenters packed at
// radius. In each of inflateRounds rounds, it visits the vaults in a random
// order. It moves each vault to the cell where the vault can be largest, given
// the current centers and radii of the other vaults, and makes the vault that
// large. If several cells allow the same radius, inflate picks the one nearest
// the middle of those cells, so the vault sits in the middle of the free space.
// A vault never shrinks, because its current cell always allows its current
// radius.
func (l *lattice) inflate(packed []hexgrid.GridPosition, radius int, rng *rand.Rand) ([]hexgrid.GridPosition, []int) {
	centers := slices.Clone(packed)
	radii := make([]int, len(centers))
	for i := range radii {
		radii[i] = radius
	}
	for range inflateRounds {
		for _, i := range rng.Perm(len(centers)) {
			largest := radii[i]
			var best []hexgrid.GridPosition
			for _, cell := range l.cells {
				room := l.edgeRoom(cell)
				for j, other := range centers {
					if j != i {
						room = min(room, l.distance(cell, other)-vaultClearance-radii[j])
					}
				}
				if room > largest {
					largest, best = room, nil
				}
				if room == largest {
					best = append(best, cell)
				}
			}
			centers[i] = middle(best)
			radii[i] = largest
		}
	}
	return centers, radii
}

// middle returns the cell of cells that lies nearest the mean of their
// positions. If several cells are equally near, it returns the first of them.
func middle(cells []hexgrid.GridPosition) hexgrid.GridPosition {
	var sumQ, sumR float64
	for _, cell := range cells {
		sumQ += float64(cell.Q)
		sumR += float64(cell.R)
	}
	meanQ, meanR := sumQ/float64(len(cells)), sumR/float64(len(cells))
	// squaredDistance measures the distance from cell to the mean in the
	// plane, where the axial axes meet at 60 degrees.
	squaredDistance := func(cell hexgrid.GridPosition) float64 {
		dq, dr := float64(cell.Q)-meanQ, float64(cell.R)-meanR
		return dq*dq + dq*dr + dr*dr
	}
	return slices.MinFunc(cells, func(a, b hexgrid.GridPosition) int {
		return cmp.Compare(squaredDistance(a), squaredDistance(b))
	})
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
