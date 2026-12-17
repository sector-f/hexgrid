package truchet

import (
	"cmp"
	"math/rand"
	"slices"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/geometry"
	"github.com/sector-f/hexgrid/internal/gridgeom"
	"github.com/sector-f/hexgrid/internal/latticepath"
)

const sqrt3 = 1.7320508075688772935

// A tile is the hexagon of positions within two steps of its center, and the
// centers of neighboring tiles are tileStep steps apart. The tile's ports are
// the six corners of that hexagon, at center+2*Direction(k). Each port lies
// halfway between two tile centers, so two neighboring tiles share it. Every
// other position belongs to exactly one tile:
//
//   - the center,
//   - the six positions of ring 1, at center+Direction(k), and
//   - the six edge positions of ring 2, at center+Direction(k)+Direction(k+1),
//     which lie halfway between ports k and k+1.
const tileStep = 4

// port returns the port of the tile at center on side k.
func port(center hexgrid.GridPosition, k int) hexgrid.GridPosition {
	d := latticepath.Direction(k)
	return center.Add(d).Add(d)
}

// Every route below starts at a port and ends at a port. It enters and leaves
// the tile along the line through the port and the tile's center, or at 60
// degrees to that line, and it turns at most 60 degrees at each position.

// innerArc returns the route from port k to port k+1 that curves around the
// tile's center through two positions of ring 1.
func innerArc(center hexgrid.GridPosition, k int) []hexgrid.GridPosition {
	return []hexgrid.GridPosition{
		port(center, k),
		center.Add(latticepath.Direction(k)),
		center.Add(latticepath.Direction(k + 1)),
		port(center, k+1),
	}
}

// outerArc returns the route from port k to port k+1 that follows the tile's
// edge as one straight line through the edge position between the two ports.
func outerArc(center hexgrid.GridPosition, k int) []hexgrid.GridPosition {
	return []hexgrid.GridPosition{
		port(center, k),
		center.Add(latticepath.Direction(k)).Add(latticepath.Direction(k + 1)),
		port(center, k+1),
	}
}

// straightRoute returns the straight route from port k through the tile's
// center to the opposite port k+3.
func straightRoute(center hexgrid.GridPosition, k int) []hexgrid.GridPosition {
	return []hexgrid.GridPosition{
		port(center, k),
		center.Add(latticepath.Direction(k)),
		center,
		center.Add(latticepath.Direction(k + 3)),
		port(center, k+3),
	}
}

// tiling holds the routes of every tile, joined at the shared ports.
type tiling struct {
	o Options
	// cells lists the positions on the canvas in a fixed order, so that every
	// loop over them is deterministic.
	cells []hexgrid.GridPosition
	// inDomain reports whether a position is in cells.
	inDomain map[hexgrid.GridPosition]bool
	// centers lists the centers of the tiles that overlap the canvas.
	centers []hexgrid.GridPosition
	// links maps each position on a route to its neighbors along the routes.
	// Every position has at most two neighbors, because each port belongs to
	// one route of each of its two tiles and every other position belongs to
	// at most one route.
	links map[hexgrid.GridPosition][]hexgrid.GridPosition
	// freeCenters lists the centers that no route passes through.
	freeCenters []hexgrid.GridPosition
}

// newTiling covers the canvas with tiles and chooses the routes of each tile.
// The canvas contains the positions whose centers are at least half a pitch
// from every edge.
func newTiling(o Options, rng *rand.Rand) tiling {
	t := tiling{
		o:        o,
		inDomain: make(map[hexgrid.GridPosition]bool),
		links:    make(map[hexgrid.GridPosition][]hexgrid.GridPosition),
	}
	for _, cell := range gridgeom.Cells(o.Width, o.Height, o.Pitch, o.Orientation, o.Pitch/2, geometry.Outline{}) {
		position := hexgrid.GridPosition{Q: cell.Q, R: cell.R}
		t.cells = append(t.cells, position)
		t.inDomain[position] = true
	}
	slices.SortFunc(t.cells, comparePositions)
	t.centers = t.findCenters()
	for _, center := range t.centers {
		t.chooseRoutes(center, rng)
	}
	return t
}

// comparePositions orders positions by R and then by Q.
func comparePositions(a, b hexgrid.GridPosition) int {
	return cmp.Or(cmp.Compare(a.R, b.R), cmp.Compare(a.Q, b.Q))
}

// findCenters returns, in a fixed order, the centers of the tiles that have at
// least one position on the canvas. The tile centers are the positions whose
// coordinates are both multiples of tileStep.
func (t *tiling) findCenters() []hexgrid.GridPosition {
	seen := make(map[hexgrid.GridPosition]bool)
	var centers []hexgrid.GridPosition
	for _, cell := range t.cells {
		// A tile reaches two steps from its center, so a center within two
		// steps of a canvas position has a tile that overlaps the canvas.
		nearest := hexgrid.GridPosition{Q: roundToStep(cell.Q), R: roundToStep(cell.R)}
		for dq := -tileStep; dq <= tileStep; dq += tileStep {
			for dr := -tileStep; dr <= tileStep; dr += tileStep {
				center := nearest.Add(hexgrid.GridPosition{Q: dq, R: dr})
				if !seen[center] && center.DistanceTo(cell) <= 2 {
					seen[center] = true
					centers = append(centers, center)
				}
			}
		}
	}
	slices.SortFunc(centers, comparePositions)
	return centers
}

// roundToStep returns the multiple of tileStep that is nearest to value.
func roundToStep(value int) int {
	remainder := ((value % tileStep) + tileStep) % tileStep
	if remainder*2 < tileStep {
		return value - remainder
	}
	return value - remainder + tileStep
}

// chooseRoutes picks a random set of routes for the tile at center and adds
// them to the tiling.
func (t *tiling) chooseRoutes(center hexgrid.GridPosition, rng *rand.Rand) {
	if rng.Float64() < t.o.EmptyTileProbability {
		t.freeCenters = append(t.freeCenters, center)
		return
	}
	// Each arc joins port k to port k+1.
	var arcs []int
	if rng.Float64() < t.o.StraightProbability {
		axis := rng.Intn(3)
		t.addRoute(straightRoute(center, axis))
		arcs = []int{axis + 1, axis + 4}
	} else {
		first := rng.Intn(2)
		arcs = []int{first, first + 2, first + 4}
		t.freeCenters = append(t.freeCenters, center)
	}
	for _, k := range arcs {
		route := innerArc(center, k)
		// The random number is drawn for every arc, so that the rest of the
		// pattern does not depend on whether the outer arc fits.
		if rng.Float64() < t.o.OuterArcProbability {
			if outer := outerArc(center, k); t.joinsGently(outer) {
				route = outer
			}
		}
		t.addRoute(route)
	}
}

// joinsGently reports whether route, which runs from one port to another,
// turns at most 60 degrees where it meets the routes that neighboring tiles
// already have at its ports.
func (t *tiling) joinsGently(route []hexgrid.GridPosition) bool {
	ends := []struct{ inner, port hexgrid.GridPosition }{
		{route[1], route[0]},
		{route[len(route)-2], route[len(route)-1]},
	}
	for _, end := range ends {
		for _, next := range t.links[end.port] {
			if !isGentleTurn(end.inner, end.port, next) {
				return false
			}
		}
	}
	return true
}

// isGentleTurn reports whether the path from a through b to c, where a and c
// are neighbors of b, continues straight or turns by 60 degrees.
func isGentleTurn(a, b, c hexgrid.GridPosition) bool {
	in, _ := latticepath.DirectionIndex(b.Sub(a))
	out, _ := latticepath.DirectionIndex(c.Sub(b))
	turn := (out - in + 6) % 6
	return turn == 0 || turn == 1 || turn == 5
}

// addRoute links the neighboring positions of route.
func (t *tiling) addRoute(route []hexgrid.GridPosition) {
	for i := 1; i < len(route); i++ {
		a, b := route[i-1], route[i]
		t.links[a] = append(t.links[a], b)
		t.links[b] = append(t.links[b], a)
	}
}
