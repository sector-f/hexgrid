package hive

import (
	"context"
	"math"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/genutil"
	"github.com/sector-f/hexgrid/internal/latticepath"
)

// minLoopCells is the number of cells in the shortest loop that the generator
// draws. A shorter loop would be a tiny knot of sharp turns.
const minLoopCells = 6

// loop is a closed path of neighboring cells. The path runs from cells[0]
// through the other cells and returns to cells[0].
type loop struct {
	cells []hexgrid.GridPosition
	// space is the index of the empty space that holds the loop.
	space int
	// ring is 1 for a loop that runs along the edge of its space, 2 for a
	// loop that runs along the inside of a ring-1 loop, and so on.
	ring int
}

// addLoops fills the empty spaces between the clusters and the ribbons with
// concentric loops. A space is a connected set of free cells. The first ring
// of loops runs along the edge of each space, one step from the clusters, the
// ribbons, and the edge of the canvas. Each later ring runs one step inside
// the ring before it, until the space has no room for another loop. The
// generator then keeps the outer o.LoopFill of the rings of each space.
func (h *hive) addLoops(ctx context.Context) error {
	if h.o.LoopFill == 0 {
		return nil
	}
	region := make(map[hexgrid.GridPosition]bool)
	var free []hexgrid.GridPosition
	for _, p := range h.cells {
		if h.free(p) {
			region[p] = true
			free = append(free, p)
		}
	}
	space := make(map[hexgrid.GridPosition]int)
	for index, component := range components(free, region) {
		for _, p := range component {
			space[p] = index
		}
	}

	var loops []loop
	rings := make(map[int]int)
	for ring := 1; len(region) > 0; ring++ {
		if err := genutil.CheckContext(ctx); err != nil {
			return err
		}
		onLoop := make(map[hexgrid.GridPosition]bool)
		for _, cells := range ringLoops(h.cells, region) {
			l := loop{cells: cells, space: space[cells[0]], ring: ring}
			loops = append(loops, l)
			rings[l.space] = max(rings[l.space], ring)
			for _, p := range cells {
				onLoop[p] = true
			}
		}
		// The next ring runs through the cells that are one step inside this
		// ring, which are the cells whose neighbors all lie in the region.
		inner := make(map[hexgrid.GridPosition]bool)
		for p := range region {
			if !onLoop[p] && surrounded(p, region) {
				inner[p] = true
			}
		}
		region = inner
	}

	for _, l := range loops {
		// The small tolerance keeps a product such as 0.3 * 10 from rounding
		// up to the next whole ring.
		if l.ring <= int(math.Ceil(h.o.LoopFill*float64(rings[l.space])-1e-9)) {
			h.addLoop(l.cells)
		}
	}
	return nil
}

// surrounded reports whether every neighbor of p lies in region.
func surrounded(p hexgrid.GridPosition, region map[hexgrid.GridPosition]bool) bool {
	for _, d := range latticepath.Directions {
		if !region[p.Add(d)] {
			return false
		}
	}
	return true
}

// components returns the connected components of the cells in region. order
// lists the cells in the order in which components visits them, so that the
// result is deterministic, and the cells of order that are not in region are
// ignored.
func components(order []hexgrid.GridPosition, region map[hexgrid.GridPosition]bool) [][]hexgrid.GridPosition {
	seen := make(map[hexgrid.GridPosition]bool)
	var result [][]hexgrid.GridPosition
	for _, start := range order {
		if !region[start] || seen[start] {
			continue
		}
		seen[start] = true
		component := []hexgrid.GridPosition{start}
		for i := 0; i < len(component); i++ {
			for _, d := range latticepath.Directions {
				next := component[i].Add(d)
				if region[next] && !seen[next] {
					seen[next] = true
					component = append(component, next)
				}
			}
		}
		result = append(result, component)
	}
	return result
}

// ringLoops returns the loops that run along the edges of the components of
// region. A component with holes has one loop along its outside and one loop
// around each hole.
//
// A loop must not pass through a cell twice, and two loops must not share a
// cell. Both happen where a component narrows to one cell, so ringLoops
// removes those cells and traces the edges of the rest again. It skips the
// loops that are shorter than minLoopCells. order lists the cells in the order
// in which ringLoops visits them, as in components.
func ringLoops(order []hexgrid.GridPosition, region map[hexgrid.GridPosition]bool) [][]hexgrid.GridPosition {
	var result [][]hexgrid.GridPosition
	pending := components(order, region)
	for len(pending) > 0 {
		component := pending[0]
		pending = pending[1:]
		inside := make(map[hexgrid.GridPosition]bool, len(component))
		for _, p := range component {
			inside[p] = true
		}
		edges := edgeLoops(component, inside)

		visits := make(map[hexgrid.GridPosition]int)
		for _, edge := range edges {
			for _, p := range edge {
				visits[p]++
			}
		}
		var rest []hexgrid.GridPosition
		for _, p := range component {
			if visits[p] < 2 {
				rest = append(rest, p)
			}
		}
		if len(rest) < len(component) {
			remaining := make(map[hexgrid.GridPosition]bool, len(rest))
			for _, p := range rest {
				remaining[p] = true
			}
			pending = append(pending, components(rest, remaining)...)
			continue
		}
		for _, edge := range edges {
			if len(edge) >= minLoopCells {
				result = append(result, edge)
			}
		}
	}
	return result
}

// edgeLoops traces the edges of the connected set of cells inside, whose cells
// component lists. It returns one closed walk for the outer edge and one for
// the edge of each hole. Each walk lists the cells of the set that touch the
// edge, in order along the edge.
//
// The trace keeps the outside of the set on one side. It stands on a cell
// with an outside neighbor in direction out, and it turns through the other
// directions, starting after out, until it finds a neighbor inside the set.
// It moves to that neighbor, from which the last outside neighbor that it
// passed lies two directions back. A walk ends when it returns to the cell
// and direction where it started.
func edgeLoops(component []hexgrid.GridPosition, inside map[hexgrid.GridPosition]bool) [][]hexgrid.GridPosition {
	type state struct {
		p   hexgrid.GridPosition
		out int
	}
	visited := make(map[state]bool)
	var result [][]hexgrid.GridPosition
	for _, p := range component {
		for out := range latticepath.Directions {
			// Every state of a walk has an outside neighbor in direction out
			// and an inside neighbor in the direction before it. Starting at
			// such a state makes the walk return to it.
			if inside[p.Add(latticepath.Direction(out))] || !inside[p.Add(latticepath.Direction(out-1))] {
				continue
			}
			var walk []hexgrid.GridPosition
			for s := (state{p, out}); !visited[s]; {
				visited[s] = true
				walk = append(walk, s.p)
				turn := s.out + 1
				for !inside[s.p.Add(latticepath.Direction(turn))] {
					turn++
				}
				s = state{s.p.Add(latticepath.Direction(turn)), (turn + 4) % 6}
			}
			if len(walk) > 0 {
				result = append(result, walk)
			}
		}
	}
	return result
}

// addLoop adds a trace that runs once around cells and a pad where the trace
// starts and ends. The pad is a cell outline of full size. addLoop prefers a
// pad where the loop runs straight and that has no pad or cluster cell beside
// it, and it chooses at random among the cells that qualify.
func (h *hive) addLoop(cells []hexgrid.GridPosition) {
	n := len(cells)
	var straight, clear []int
	for i, p := range cells {
		before, after := cells[(i+n-1)%n], cells[(i+1)%n]
		if p.Sub(before) != after.Sub(p) {
			continue
		}
		straight = append(straight, i)
		if h.padHasRoom(p) {
			clear = append(clear, i)
		}
	}
	candidates := clear
	if len(candidates) == 0 {
		candidates = straight
	}
	start := 0
	if len(candidates) > 0 {
		start = candidates[h.rng.Intn(len(candidates))]
	}

	path := make([]hexgrid.GridPosition, 0, n+1)
	path = append(path, cells[start:]...)
	path = append(path, cells[:start]...)
	path = append(path, cells[start])

	pad := hexgrid.GridComponent{Position: cells[start], Style: hexgrid.ComponentStyleSingle, RadiusScale: 1}
	h.pads = append(h.pads, pad)
	h.isPad[pad.Position] = true
	h.traces = append(h.traces, hexgrid.GridTrace{
		Start:        pad.Position,
		Path:         latticepath.CompressPath(path),
		Lines:        h.o.LoopLines,
		HideTerminal: true,
	})
	for _, p := range cells {
		h.used[p] = true
	}
}

// padHasRoom reports whether no pad and no cluster cell lies beside p.
func (h *hive) padHasRoom(p hexgrid.GridPosition) bool {
	for _, d := range latticepath.Directions {
		next := p.Add(d)
		if _, owned := h.owner[next]; owned || h.isPad[next] {
			return false
		}
	}
	return true
}
