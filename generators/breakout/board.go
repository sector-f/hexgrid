package breakout

import (
	"cmp"
	"math/rand"
	"slices"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/geometry"
	"github.com/sector-f/hexgrid/internal/gridgeom"
	"github.com/sector-f/hexgrid/internal/latticepath"
)

type pos = hexgrid.GridPosition

// cell is the index of a lattice position in the slices of a board.
type cell int32

// chip is a large component from whose sides the branches start.
type chip struct {
	center pos
	// size is the distance from the center to the sides, in lattice steps.
	size int
}

// padKind is what stands at the end of a branch.
type padKind uint8

const (
	noPad padKind = iota
	// dot is a small filled hexagon.
	dot
	// part is a larger component.
	part
	// pin belongs to a connector.
	pin
)

// connector is a group of pins with a bracket around them.
type connector struct {
	// bracket holds the positions of the line around the pins.
	bracket []pos
	pins    []pos
}

// board holds the layout and the routes. Slices with one entry for each cell also
// have entries for the positions around the board, so that every neighbor of a
// cell on the board has an index.
type board struct {
	o Options
	// cells lists the positions on the board in a fixed order.
	cells []gridgeom.Cell

	minQ, minR, rows int
	// step holds what to add to a cell to reach its neighbor in each direction.
	step [6]cell

	// cost is the cost of a trace through each cell, or 0 if none may pass.
	cost       []float32
	pads       []padKind
	chips      []chip
	connectors []connector
	// order lists the cells of the pads in the order in which the router connects
	// them.
	order []cell
	// anchors holds the first trace of each branch of a board with short branches,
	// from the first cell of the branch to a pad.
	anchors [][]pos

	tree
	// lit reports for each branch that starts at a chip whether it has the accent
	// color.
	lit []bool
}

func (b *board) index(p pos) cell { return cell((p.Q-b.minQ)*b.rows + p.R - b.minR) }

func (b *board) position(c cell) pos {
	return pos{Q: int(c)/b.rows + b.minQ, R: int(c)%b.rows + b.minR}
}

// contains reports whether p is on the board or next to it.
func (b *board) contains(p pos) bool {
	r := p.R - b.minR
	return r >= 0 && r < b.rows && p.Q >= b.minQ && int(b.index(p)) < len(b.cost)
}

// free reports whether p is on the board and nothing covers it.
func (b *board) free(p pos) bool {
	return b.contains(p) && b.cost[b.index(p)] > 0 && b.pads[b.index(p)] == noPad
}

// newBoard returns an empty board that fills the canvas of o. It returns nil if the
// canvas has no room for one cell.
func newBoard(o Options, rng *rand.Rand) *board {
	// The margin keeps the pads, the traces, and most of their glow on the canvas.
	margin := 1.6 * o.Pitch
	b := &board{o: o, cells: gridgeom.Cells(o.Width, o.Height, o.Pitch, o.Orientation, margin, o.Outline())}
	if len(b.cells) == 0 {
		return nil
	}
	slices.SortFunc(b.cells, func(x, y gridgeom.Cell) int { return cmp.Or(cmp.Compare(x.R, y.R), cmp.Compare(x.Q, y.Q)) })
	first := b.cells[0]
	minQ, maxQ, minR, maxR := first.Q, first.Q, first.R, first.R
	for _, c := range b.cells {
		minQ, maxQ, minR, maxR = min(minQ, c.Q), max(maxQ, c.Q), min(minR, c.R), max(maxR, c.R)
	}
	b.minQ, b.minR, b.rows = minQ-1, minR-1, maxR-minR+3
	for i, d := range latticepath.Directions {
		b.step[i] = cell(d.Q*b.rows + d.R)
	}
	n := (maxQ - minQ + 3) * b.rows
	b.cost = make([]float32, n)
	b.pads = make([]padKind, n)
	b.tree = newTree(n)
	for _, c := range b.cells {
		// The uneven ground makes the traces wander.
		b.cost[b.index(pos{Q: c.Q, R: c.R})] = float32(leastStep + 2*o.Wander*rng.ExpFloat64())
	}
	return b
}

// placeConnectors puts connectors along the edges of the board that lattice lines
// follow.
func (b *board) placeConnectors(rng *rand.Rand) {
	along := 0
	if b.o.Orientation == "flat" {
		along = 1
	}
	across := func(c gridgeom.Cell) float64 {
		if along == 0 {
			return c.Center.Y
		}
		return -c.Center.X
	}
	// Order the cells from one edge to the other.
	cells := slices.Clone(b.cells)
	slices.SortStableFunc(cells, func(x, y gridgeom.Cell) int { return cmp.Compare(across(x), across(y)) })
	length := 0
	for first := 0; first < len(cells); {
		last := first
		for last < len(cells) && across(cells[last])-across(cells[first]) < b.o.Pitch/2 {
			last++
		}
		length = max(length, last-first)
		first = last
	}

	side := rng.Intn(2)
	for range b.o.ConnectorCount {
		side = 1 - side
		// The two directions that lead away from the edge.
		forward, backward := (along+1)%6, (along+2)%6
		if side == 1 {
			forward, backward = (along+5)%6, (along+4)%6
		}
		pitch, depth := 2, 1
		if rng.Intn(2) == 0 {
			pitch, depth = 3, 2
		}
		for count := (length/5 + rng.Intn(length/4+1)) / pitch; count >= 4; count-- {
			if c := b.findConnector(cells, side == 1, along, forward, backward, pitch, depth, count, rng); c != nil {
				b.connectors = append(b.connectors, *c)
				for _, p := range c.bracket {
					b.cost[b.index(p)] = 0
				}
				for _, p := range c.pins {
					b.pads[b.index(p)] = pin
				}
				break
			}
		}
	}
}

// findConnector returns a connector with count pins in each of its rows, as near to
// the edge as possible. It returns nil if there is no room.
func (b *board) findConnector(cells []gridgeom.Cell, fromEnd bool, along, forward, backward, pitch, rows, count int, rng *rand.Rand) *connector {
	length := pitch*(count-1) + 3
	d := latticepath.Direction
	build := func(corner pos) *connector {
		c := &connector{}
		deep := 2*rows + 1
		for i := deep; i > 0; i-- {
			c.bracket = append(c.bracket, corner.Add(times(d(backward), i)))
		}
		for i := range length + 1 {
			c.bracket = append(c.bracket, corner.Add(times(d(along), i)))
		}
		end := corner.Add(times(d(along), length))
		for i := range deep {
			c.bracket = append(c.bracket, end.Add(times(d(forward), i+1)))
		}
		for row := range rows {
			// Two steps across the rows lead straight away from the edge.
			first := corner.Add(d(forward)).Add(d(along)).Add(times(d(forward).Add(d(backward)), row))
			for i := range count {
				c.pins = append(c.pins, first.Add(times(d(along), i*pitch)))
			}
		}
		for _, p := range slices.Concat(c.bracket, c.pins) {
			if !b.free(p) {
				return nil
			}
			// Another connector must not be too close.
			for i := range 6 {
				if q := p.Add(times(d(i), 3)); b.contains(q) && b.pads[b.index(q)] == pin {
					return nil
				}
			}
		}
		return c
	}
	// Only the rows close to the edge count.
	const deepest = 4
	at := func(i int) gridgeom.Cell {
		if fromEnd {
			return cells[len(cells)-1-i]
		}
		return cells[i]
	}
	row := func(c gridgeom.Cell) int {
		if along == 0 {
			return c.R
		}
		return c.Q
	}
	edge := row(at(0))
	for first := 0; first < len(cells); {
		here := row(at(first))
		if max(here-edge, edge-here) > deepest {
			return nil
		}
		last := first
		for last < len(cells) && row(at(last)) == here {
			last++
		}
		for range 40 {
			c := at(first + rng.Intn(last-first))
			if found := build(pos{Q: c.Q, R: c.R}); found != nil {
				return found
			}
		}
		first = last
	}
	return nil
}

func times(p pos, n int) pos { return pos{Q: p.Q * n, R: p.R * n} }

// placeChips puts up to count chips on the board.
func (b *board) placeChips(count int, rng *rand.Rand) {
	const (
		// apart is the smallest distance between two chips.
		apart = 10
		// clear is the smallest distance from a chip to a connector.
		clear = 5
		tries = 400
		// closest is the distance to the edge that a chip needs for its branches.
		closest = 3
	)
	// edge is the smallest distance from a chip to the edge of the board.
	edge := 6
	var taken []pos
	for _, c := range b.connectors {
		taken = append(taken, c.bracket...)
		taken = append(taken, c.pins...)
	}
	// center is the lattice position 0, 0.
	center := gridgeom.Cell{Center: geometry.Point{X: b.o.Width / 2, Y: b.o.Height / 2}}
	outline := b.o.Outline()
	fits := func(c gridgeom.Cell, size int) bool {
		p := pos{Q: c.Q, R: c.R}
		if !outline.Contains(c.Center, b.o.Width, b.o.Height, float64(size+edge)*b.o.Pitch) {
			return false
		}
		for _, other := range b.chips {
			if other.center.DistanceTo(p) <= other.size+size+apart {
				return false
			}
		}
		return !slices.ContainsFunc(taken, func(q pos) bool { return q.DistanceTo(p) <= size+clear })
	}
	place := func(count int) {
		for i := range count {
			size := b.o.MinChipSize + rng.Intn(b.o.MaxChipSize-b.o.MinChipSize+1)
			if i == 0 {
				// The first chip is one of the larger ones.
				size = max(size, (b.o.MinChipSize+b.o.MaxChipSize+1)/2)
				if b.o.CenterChip && count > 1 {
					size = b.o.MaxChipSize
				}
			}
		search:
			for ; size >= b.o.MinChipSize; size-- {
				centered := b.o.CenterChip && len(b.chips) == 0
				if centered && !fits(center, size) {
					continue
				}
				// A centered chip uses the random numbers of its other place as well, so
				// that it has the same branches there.
				if b.o.Reach > 0 {
					c, ok := b.spread(rng, func(c gridgeom.Cell) bool { return fits(c, size) })
					if centered {
						c, ok = center, true
					}
					if ok {
						b.chips = append(b.chips, chip{pos{Q: c.Q, R: c.R}, size})
						break
					}
					continue
				}
				for try := range tries {
					c := b.cells[rng.Intn(len(b.cells))]
					if fits(c, size) || centered && try == tries-1 {
						if centered {
							c = center
						}
						b.chips = append(b.chips, chip{pos{Q: c.Q, R: c.R}, size})
						break search
					}
				}
			}
		}
	}
	place(count)
	if len(b.chips) == 0 && b.o.Reach == 0 {
		// A small board has room for a chip only near the edge. The first traces of
		// short branches would not fit there.
		edge = closest
		place(1)
	}
	for i, c := range b.chips {
		for q := -c.size; q <= c.size; q++ {
			for r := max(-c.size, -q-c.size); r <= min(c.size, -q+c.size); r++ {
				b.cost[b.index(c.center.Add(pos{Q: q, R: r}))] = 0
			}
		}
		b.plant(i, rng)
	}
}

// placePads divides the board into parts and fills each of them with rows of pads.
func (b *board) placePads(rng *rand.Rand) {
	// zone is a part of the board, which consists of the cells that are closer to
	// its center than to the others.
	type zone struct {
		center  pos
		spacing int
		shift   pos
	}
	const cellsPerZone = 450
	zones := make([]zone, 2+len(b.cells)/cellsPerZone)
	for i := range zones {
		c := b.cells[rng.Intn(len(b.cells))]
		spacing := b.o.MinPadSpacing + rng.Intn(b.o.MaxPadSpacing-b.o.MinPadSpacing+1)
		zones[i] = zone{pos{Q: c.Q, R: c.R}, spacing, pos{Q: rng.Intn(spacing), R: rng.Intn(spacing)}}
	}
	type candidate struct {
		at       cell
		priority float64
	}
	near := b.limbs(rng)
	if near != nil {
		b.anchor(near, rng)
	}
	var found []candidate
	for _, c := range b.cells {
		p := pos{Q: c.Q, R: c.R}
		at := b.index(p)
		kind := b.pads[at]
		if kind == noPad {
			nearest, best := zones[0], p.DistanceTo(zones[0].center)
			for _, z := range zones[1:] {
				if d := p.DistanceTo(z.center); d < best {
					nearest, best = z, d
				}
			}
			moved := p.Add(nearest.shift)
			const missing = 0.05
			if moved.Q%nearest.spacing != 0 || moved.R%nearest.spacing != 0 || rng.Float64() < missing || near != nil && !near[p] || !b.roomy(p) {
				continue
			}
			kind = dot
			if rng.Float64() < b.o.PartShare {
				kind = part
			}
			b.pads[at] = kind
		}
		distance := p.DistanceTo(b.chips[0].center)
		for _, c := range b.chips[1:] {
			distance = min(distance, p.DistanceTo(c.center))
		}
		found = append(found, candidate{at, float64(distance) * (0.45 + rng.Float64())})
	}
	// Distant pads mostly come first, so that their traces become the trunks that
	// the others join.
	slices.SortStableFunc(found, func(x, y candidate) int { return cmp.Compare(y.priority, x.priority) })
	for _, c := range found {
		b.order = append(b.order, c.at)
	}
}

// roomy reports whether a pad at p keeps its distance from everything else.
func (b *board) roomy(p pos) bool {
	const apart = 2
	for _, c := range b.chips {
		if c.center.DistanceTo(p) <= c.size+apart+1 {
			return false
		}
	}
	for q := -apart; q <= apart; q++ {
		for r := max(-apart, -q-apart); r <= min(apart, -q+apart); r++ {
			near := p.Add(pos{Q: q, R: r})
			if !b.contains(near) {
				continue
			}
			i := b.index(near)
			if b.pads[i] != noPad {
				return false
			}
		}
	}
	for i := range 6 {
		// A connector's bracket is the only obstacle that has no pad.
		if near := p.Add(latticepath.Direction(i)); b.onBracket(near) {
			return false
		}
	}
	return !b.onBracket(p)
}

func (b *board) onBracket(p pos) bool {
	return slices.ContainsFunc(b.connectors, func(c connector) bool { return slices.Contains(c.bracket, p) })
}
