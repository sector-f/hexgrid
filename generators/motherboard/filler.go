package motherboard

import (
	"context"
	"math"
	"slices"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/genutil"
	"github.com/sector-f/hexgrid/internal/latticepath"
)

const (
	// fillerMinLength and fillerMaxLength bound the number of cells of a
	// filler trace, including the vias at its ends.
	fillerMinLength = 3
	fillerMaxLength = 12
	// fillerMaxBends is the largest number of bends in a filler trace.
	fillerMaxBends = 3
	// fillerMinSegment is the shortest straight run of a filler trace between
	// two bends, so that no zigzags form. A run is planned to be up to
	// fillerSegmentRange-1 cells longer.
	fillerMinSegment   = 3
	fillerSegmentRange = 3
	// fillerMinFreeNeighbors is the smallest number of free neighbors of the
	// cell where a filler trace starts.
	fillerMinFreeNeighbors = 2
	// fillerCandidates is the number of free cells that the generator
	// compares when it chooses where a filler trace starts, and
	// fillerPicks is the number of random cells that it examines to find
	// them.
	fillerCandidates = 12
	fillerPicks      = 200
	// fillerFailures is the number of failed filler traces in a row after
	// which the generator stops adding filler.
	fillerFailures = 40
)

// filler holds the state of addFiller.
type filler struct {
	// used holds the cells of the filler traces.
	used map[position]bool
	// vias holds the cells of the vias at the ends of the filler traces.
	// addFiller adds them to the board only for the traces that it keeps.
	vias map[position]bool
	// axes counts the straight runs of the filler traces along each of the
	// three axes of the lattice.
	axes  [3]int
	paths [][]position
	lines []int
}

// addFiller adds filler traces to the empty space of the board. A filler
// trace connects no components: it runs from a via to a via, straight for 3
// to 5 cells at a time, with up to fillerMaxBends bends of 60 degrees.
//
// The generator first fills the board as far as the traces fit. It starts
// each trace at the most open of several random free cells, and it tries the
// lattice axis that the filler uses least first, so that the traces run in
// every direction. A filler trace may not run beside another filler trace,
// so that the filler does not form stripes. The generator then keeps the
// first Options.FillerDensity of the traces, which are the ones in the most
// open places. Changing the density therefore adds or removes traces without
// moving the others.
func (b *board) addFiller(ctx context.Context) error {
	o := b.o
	if o.FillerDensity == 0 {
		return nil
	}
	color := o.FillerColor
	if color == "" {
		color = o.BaseColor
	}
	b.fillerColor = rotateHue(color, o.FillerHueVariation*(2*b.rng.Float64()-1))

	f := filler{used: map[position]bool{}, vias: map[position]bool{}}
	for failures := 0; failures < fillerFailures; {
		if err := genutil.CheckContext(ctx); err != nil {
			return err
		}
		start, ok := b.fillerStart(&f)
		if !ok {
			failures++
			continue
		}
		path := b.growFiller(&f, start)
		// The number of lines comes from one random number for every trace,
		// so that Options.FillerMaxLines does not change the paths.
		share := b.rng.Float64()
		if path == nil {
			failures++
			continue
		}
		failures = 0
		lines := 1 + int(share*float64(o.FillerMaxLines))
		lines = min(lines, o.FillerMaxLines, b.fittingLines(o.FillerViaRadius*sqrt3/2, o.TraceStrokeWidth/2))
		f.add(path, lines)
	}

	keep := int(math.Round(o.FillerDensity * float64(len(f.paths))))
	for k, path := range f.paths[:keep] {
		for _, p := range path {
			b.wire[p] = true
		}
		for _, p := range []position{path[0], path[len(path)-1]} {
			b.vias = append(b.vias, p)
			b.radius[p] = o.FillerViaRadius
		}
		b.filler = append(b.filler, hexgrid.GridTrace{
			Start:        path[0],
			Path:         latticepath.CompressPath(path),
			Lines:        f.lines[k],
			HideTerminal: true,
		})
	}
	return nil
}

// add records a filler trace.
func (f *filler) add(path []position, lines int) {
	for i, p := range path {
		f.used[p] = true
		if i == 0 {
			continue
		}
		// Each straight run counts once toward its axis.
		if i == 1 || p.Sub(path[i-1]) != path[i-1].Sub(path[i-2]) {
			d, _ := latticepath.DirectionIndex(p.Sub(path[i-1]))
			f.axes[d%3]++
		}
	}
	f.vias[path[0]] = true
	f.vias[path[len(path)-1]] = true
	f.paths = append(f.paths, path)
	f.lines = append(f.lines, lines)
}

// fillerStart returns the free cell with the most free neighbors among
// fillerCandidates random free cells. It reports false if it finds no free
// cell with at least fillerMinFreeNeighbors free neighbors.
func (b *board) fillerStart(f *filler) (position, bool) {
	best, bestFree, found := position{}, 0, 0
	for range fillerPicks {
		if found == fillerCandidates {
			break
		}
		p := b.cells[b.rng.Intn(len(b.cells))]
		if !b.fillerCellFree(f, p) || !b.viaFits(f, p) {
			continue
		}
		free := 0
		for _, d := range directions {
			if b.fillerCellFree(f, p.Add(d)) {
				free++
			}
		}
		if free < fillerMinFreeNeighbors {
			continue
		}
		found++
		if free > bestFree {
			best, bestFree = p, free
		}
	}
	return best, found > 0
}

// fillerCellFree reports whether no component, contact, or trace uses p.
func (b *board) fillerCellFree(f *filler, p position) bool {
	_, taken := b.radius[p]
	return b.isCell[p] && !taken && !b.wire[p] && !f.used[p]
}

// viaFits reports whether a via at p keeps its distance from every
// component, contact, and other via.
func (b *board) viaFits(f *filler, p position) bool {
	r := b.o.FillerViaRadius
	for q, rq := range b.radius {
		if hexagonSeparation(b.point(p), b.point(q)) < (r+rq)*sqrt3/2+b.outlineGap() {
			return false
		}
	}
	for q := range f.vias {
		if hexagonSeparation(b.point(p), b.point(q)) < 2*r*sqrt3/2+b.outlineGap() {
			return false
		}
	}
	return true
}

// growFiller grows a filler trace from start. It tries the directions along
// the axis that the filler uses least first, and it returns the first path
// that is long enough, or nil.
func (b *board) growFiller(f *filler, start position) []position {
	order := b.rng.Perm(6)
	slices.SortStableFunc(order, func(x, y int) int { return f.axes[x%3] - f.axes[y%3] })
	for _, d := range order {
		if path := b.growFillerFrom(f, start, d); path != nil {
			return path
		}
	}
	return nil
}

// growFillerFrom grows a filler trace from start in direction d. The trace
// runs straight for a planned 3 to 5 cells and then turns by 60 degrees to
// either side, as long as it may still bend. It also turns early if its way
// is blocked. It returns nil if the trace ends up shorter than
// fillerMinLength, if its last run is a short stub after a bend, or if no
// via fits at its end.
func (b *board) growFillerFrom(f *filler, start position, d int) []position {
	length := fillerMinLength + b.rng.Intn(fillerMaxLength-fillerMinLength+1)
	path := []position{start}
	bends, run := 0, 0
	planned := fillerMinSegment + b.rng.Intn(fillerSegmentRange)
	turn := func(at position) bool {
		for _, side := range b.rng.Perm(2) {
			next := (d + []int{1, 5}[side]) % 6
			if b.fillerStepFree(f, path, next) {
				d = next
				bends++
				run = 0
				planned = fillerMinSegment + b.rng.Intn(fillerSegmentRange)
				return true
			}
		}
		return false
	}
	for len(path) < length {
		at := path[len(path)-1]
		if run >= planned && bends < fillerMaxBends && !turn(at) {
			planned = run + fillerMinSegment
		}
		if !b.fillerStepFree(f, path, d) {
			if run < fillerMinSegment || bends >= fillerMaxBends || !turn(at) {
				break
			}
		}
		path = append(path, at.Add(directions[d]))
		run++
	}
	if bends > 0 && run < 2 || len(path) < fillerMinLength || !b.viaFits(f, path[len(path)-1]) {
		return nil
	}
	return path
}

// fillerStepFree reports whether a filler trace that has followed path may
// take its next step in direction d. The step must lead to a free cell, it
// must not touch a component or contact, and it must not run beside another
// filler trace. A filler trace may end or turn beside another filler trace,
// which touches only one neighbor of the new cell.
func (b *board) fillerStepFree(f *filler, path []position, d int) bool {
	at := path[len(path)-1]
	next := at.Add(directions[d])
	if !b.fillerCellFree(f, next) || slices.Contains(path, next) {
		return false
	}
	if !b.clearStep(edge{at, d}, path[0], next, false) {
		return false
	}
	touching := 0
	for _, nd := range directions {
		if f.used[next.Add(nd)] {
			touching++
		}
	}
	return touching < 2
}
