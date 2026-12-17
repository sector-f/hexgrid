package pulse

import (
	"context"
	"math"
	"slices"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/geometry"
	"github.com/sector-f/hexgrid/internal/genutil"
	"github.com/sector-f/hexgrid/internal/gridgeom"
	"github.com/sector-f/hexgrid/internal/latticepath"
	"github.com/sector-f/hexgrid/internal/ringtrace"
)

// blockRadius is the distance from an emitter within which the rings of the
// other emitters stop, so that they stay clear of the emitter component.
const blockRadius = 2

// emitter is the center of one set of concentric rings.
type emitter struct {
	position hexgrid.GridPosition
	accent   bool
	rings    int
}

// ring is one hexagonal wavefront. cells lists its cells in order around the
// ring, and at maps each cell to its index in cells. removed marks the cells,
// by their index, that the ring does not draw.
type ring struct {
	emitter int
	// index is the ring's number, counted outward from its emitter, starting
	// at 1. Two rings meet in phase if their indices are both even or both
	// odd.
	index   int
	accent  bool
	lines   int
	cells   []hexgrid.GridPosition
	at      map[hexgrid.GridPosition]int
	removed []bool
}

// inPhase reports whether the rings a and b meet in phase.
func inPhase(a, b *ring) bool {
	return a.index%2 == b.index%2
}

// stronger reports whether ring a wins over ring b where they meet out of
// phase. An accent ring always wins over a base ring. Otherwise the ring that
// is closer to its emitter wins, and of two rings with the same index, the
// ring of the earlier emitter wins.
func stronger(a, b *ring) bool {
	if a.accent != b.accent {
		return a.accent
	}
	if a.index != b.index {
		return a.index < b.index
	}
	return a.emitter < b.emitter
}

// wavefronts holds the rings of every emitter after they have interfered.
type wavefronts struct {
	o        Options
	emitters []emitter
	rings    []*ring
	// junctions holds the cells where rings meet in phase and need a
	// junction component, and junctionOrder lists them in a fixed order.
	junctions     map[hexgrid.GridPosition]bool
	junctionOrder []hexgrid.GridPosition
}

// onCanvas reports whether a terminal pad at p would show on the canvas.
func (w *wavefronts) onCanvas(p hexgrid.GridPosition) bool {
	return !ringtrace.BeyondCanvas(p, w.o.Width, w.o.Height, w.o.Pitch, w.o.Orientation, geometry.Outline{})
}

// interfere builds the rings of the emitters and lets them interfere. Where
// rings meet, it breaks the weaker rings that are out of phase or that do not
// fit into a junction. Where the rings that remain meet, it places junctions.
func interfere(ctx context.Context, o Options, emitters []emitter) (*wavefronts, error) {
	w := &wavefronts{o: o, emitters: emitters}
	if err := w.buildRings(ctx); err != nil {
		return nil, err
	}
	w.breakRings()
	if err := genutil.CheckContext(ctx); err != nil {
		return nil, err
	}
	w.findJunctions()
	return w, nil
}

// domain returns the cells that a ring may draw. The domain reaches one and a
// half pitches past the edges of the canvas, so that a ring that leaves the
// canvas ends at a terminal pad that lies wholly outside the image.
func domain(o Options) map[hexgrid.GridPosition]bool {
	result := make(map[hexgrid.GridPosition]bool)
	for _, c := range gridgeom.Cells(o.Width, o.Height, o.Pitch, o.Orientation, -1.5*o.Pitch, geometry.Outline{}) {
		result[hexgrid.GridPosition{Q: c.Q, R: c.R}] = true
	}
	return result
}

// ringCells returns the cells at the given distance from center, in order
// around the ring. The first cell is a corner of the ring.
func ringCells(center hexgrid.GridPosition, radius int) []hexgrid.GridPosition {
	d := latticepath.Direction(4)
	p := center.Add(hexgrid.GridPosition{Q: d.Q * radius, R: d.R * radius})
	cells := make([]hexgrid.GridPosition, 0, 6*radius)
	for i := range 6 {
		for range radius {
			cells = append(cells, p)
			p = p.Add(latticepath.Direction(i))
		}
	}
	return cells
}

// buildRings builds the rings of every emitter. Each ring leaves out the cells
// outside the domain and the cells within blockRadius steps of another
// emitter. buildRings skips the rings that have no cells left.
func (w *wavefronts) buildRings(ctx context.Context) error {
	o := w.o
	inDomain := domain(o)
	for ei, e := range w.emitters {
		if err := genutil.CheckContext(ctx); err != nil {
			return err
		}
		lines := o.BaseLines
		if e.accent {
			lines = o.AccentLines
		}
		for index := 1; index <= e.rings; index++ {
			r := &ring{emitter: ei, index: index, accent: e.accent, lines: lines, cells: ringCells(e.position, index*o.RingSpacing)}
			r.at = make(map[hexgrid.GridPosition]int, len(r.cells))
			r.removed = make([]bool, len(r.cells))
			visible := false
			for i, p := range r.cells {
				r.at[p] = i
				r.removed[i] = !inDomain[p] || w.nearOtherEmitter(p, ei)
				visible = visible || !r.removed[i]
			}
			if visible {
				w.rings = append(w.rings, r)
			}
		}
	}
	return nil
}

// nearOtherEmitter reports whether p lies within blockRadius steps of an
// emitter other than the emitter with index self.
func (w *wavefronts) nearOtherEmitter(p hexgrid.GridPosition, self int) bool {
	for i, e := range w.emitters {
		if i != self && p.DistanceTo(e.position) <= blockRadius {
			return true
		}
	}
	return false
}

// claims returns, for each cell, the indices of the rings that draw it, in
// ascending order.
func (w *wavefronts) claims() map[hexgrid.GridPosition][]int {
	result := make(map[hexgrid.GridPosition][]int)
	for ri, r := range w.rings {
		for i, p := range r.cells {
			if !r.removed[i] {
				result[p] = append(result[p], ri)
			}
		}
	}
	return result
}

// maxJunctionLines is more lines than all the rings of the most emitters that
// Validate allows can bring to one cell. junctionLines returns no more than
// this number, so that a huge junction does not overflow an int.
const maxJunctionLines = 1 << 20

// junctionLines returns the greatest number of lines that a junction
// component can hold at one of its sides. The renderer requires a bundle of n
// lines to satisfy (n-1)*TraceSpacing/2 + TraceStrokeWidth/2 < apothem, so n-1
// is the greatest integer below room, which is ceil(room)-1.
func junctionLines(o Options) int {
	apothem := o.JunctionScale * o.Pitch * sqrt3 / 2
	room := (apothem - o.TraceStrokeWidth/2) / (o.TraceSpacing / 2)
	if room <= 0 {
		return 0
	}
	return int(math.Ceil(min(room, maxJunctionLines)))
}

// breakRings breaks the rings that lose a cell to a stronger ring. At each
// cell that several rings draw, the strongest ring wins. Every ring that is
// out of phase with the winner gives up the cell and GapMargin cells on each
// side of it. The rings that are in phase with the winner keep the cell,
// strongest first, as long as their lines fit inside a junction component
// together with the lines of the stronger rings. The weaker rings break in the
// same way as the rings that are out of phase, because the renderer requires
// every bundle at a side of a junction to fit inside the junction.
func (w *wavefronts) breakRings() {
	type cut struct {
		ring *ring
		at   int
	}
	var cuts []cut
	capacity := junctionLines(w.o)
	claims := w.claims()
	for _, r := range w.rings {
		for _, p := range r.cells {
			c := claims[p]
			// Visit each shared cell once, from the first ring that draws it.
			if len(c) < 2 || w.rings[c[0]] != r {
				continue
			}
			rings := make([]*ring, len(c))
			for i, ri := range c {
				rings[i] = w.rings[ri]
			}
			slices.SortStableFunc(rings, func(a, b *ring) int {
				switch {
				case stronger(a, b):
					return -1
				case stronger(b, a):
					return 1
				}
				return 0
			})
			winner, lines := rings[0], 0
			for _, other := range rings {
				if inPhase(other, winner) && lines+other.lines <= capacity {
					lines += other.lines
					continue
				}
				cuts = append(cuts, cut{other, other.at[p]})
			}
		}
	}
	// The cuts take effect after every shared cell has been visited, so that
	// a gap does not change the outcome at another cell.
	for _, c := range cuts {
		n := len(c.ring.cells)
		for d := -w.o.GapMargin; d <= w.o.GapMargin; d++ {
			c.ring.removed[mod(c.at+d, n)] = true
		}
	}
}

// findJunctions finds the cells that several rings draw and that need a
// junction component. Such a cell needs no junction if every ring that draws
// it continues on both sides into cells that exactly the same rings draw,
// because the rings then run through the cell together as one bundle. A
// stretch of cells that several rings share therefore has a junction at each
// end, and the traces of those rings form one bundle between the junctions.
func (w *wavefronts) findJunctions() {
	w.junctions = make(map[hexgrid.GridPosition]bool)
	claims := w.claims()
	for _, r := range w.rings {
		for i, p := range r.cells {
			c := claims[p]
			if r.removed[i] || len(c) < 2 || w.junctions[p] {
				continue
			}
			if !w.sharedRun(p, c, claims) {
				w.junctions[p] = true
				w.junctionOrder = append(w.junctionOrder, p)
			}
		}
	}
}

// sharedRun reports whether every ring in c, which lists the rings that draw
// p, draws both of its neighbors of p, and whether exactly the rings in c
// draw those neighbors.
func (w *wavefronts) sharedRun(p hexgrid.GridPosition, c []int, claims map[hexgrid.GridPosition][]int) bool {
	for _, ri := range c {
		r := w.rings[ri]
		i, n := r.at[p], len(r.cells)
		for _, j := range []int{mod(i-1, n), mod(i+1, n)} {
			if r.removed[j] || !slices.Equal(claims[r.cells[j]], c) {
				return false
			}
		}
	}
	return true
}

// traces returns the traces that draw the ring. A ring without gaps or
// junctions is one closed loop. Otherwise the ring splits into arcs at its
// gaps and at its junctions. An arc ends flush at a junction component, and
// it ends in a terminal pad at a gap. traces leaves out the arcs that lie
// wholly outside the canvas, for which onCanvas reports false at every cell.
func (r *ring) traces(junctions map[hexgrid.GridPosition]bool, onCanvas func(hexgrid.GridPosition) bool) []hexgrid.GridTrace {
	cut := -1
	for i, p := range r.cells {
		if r.removed[i] || junctions[p] {
			cut = i
			break
		}
	}
	if cut < 0 {
		// The loop starts at a corner of the ring, so that its last segment
		// does not point in the direction opposite to its first segment.
		path := append(slices.Clone(r.cells), r.cells[0])
		return []hexgrid.GridTrace{{Start: r.cells[0], Path: latticepath.CompressPath(path), Lines: r.lines, HideTerminal: true}}
	}

	var result []hexgrid.GridTrace
	var arc []hexgrid.GridPosition
	finish := func() {
		if len(arc) >= 2 && slices.ContainsFunc(arc, onCanvas) {
			result = append(result, hexgrid.GridTrace{
				Start:        arc[0],
				Path:         latticepath.CompressPath(arc),
				Lines:        r.lines,
				HideTerminal: junctions[arc[len(arc)-1]],
			})
		}
		arc = nil
	}
	// The walk starts at a gap or a junction and goes once around the ring,
	// back to the same cell, so that no arc wraps past the end of the walk.
	n := len(r.cells)
	for k := 0; k <= n; k++ {
		i := (cut + k) % n
		if r.removed[i] {
			finish()
			continue
		}
		p := r.cells[i]
		arc = append(arc, p)
		if junctions[p] && len(arc) >= 2 {
			finish()
			arc = []hexgrid.GridPosition{p}
		}
	}
	finish()
	return result
}
