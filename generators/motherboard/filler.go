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
	fillerMinLength = 4
	fillerMaxLength = 14
	// fillerMaxBends is the largest number of bends in a filler trace.
	fillerMaxBends = 4
	// fillerMinRun is the smallest number of steps of a straight run of a
	// filler trace between two bends. A run is planned to be up to
	// fillerRunRange-1 steps longer.
	fillerMinRun   = 2
	fillerRunRange = 3
	// fillerMinFreeNeighbors is the smallest number of free neighbors of the
	// cell where a filler trace starts.
	fillerMinFreeNeighbors = 2
	// fillerCandidates is the number of free cells that the generator
	// compares when it chooses where a filler trace starts, and
	// fillerPicks is the number of random cells that it examines to find
	// them. It grows traces through the fillerStarts most open of them.
	fillerCandidates = 12
	fillerPicks      = 200
	fillerStarts     = 4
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
// trace connects no components: it runs from a via to a via, straight for 2
// to 4 steps at a time, with up to fillerMaxBends bends of 60 degrees.
//
// The generator first fills the board as far as the traces fit. For each
// trace, it picks the most open of several random free cells, grows two arms
// out of each of them, and keeps the trace whose length lies nearest to a
// random target. It tries the lattice axis that the filler uses least first,
// so that the traces run in every direction. A filler trace may not run
// beside another filler trace, so that the filler does not form stripes. The
// generator then keeps the first Options.FillerDensity of the traces, which
// are the ones in the most open places. Changing the density therefore adds
// or removes traces without moving the others.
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
		path := b.growFiller(&f, b.fillerStarts(&f))
		// The number of lines comes from one random number for every trace,
		// so that Options.FillerMaxLines does not change the paths.
		share := b.rng.Float64()
		if path == nil {
			failures++
			continue
		}
		failures = 0
		lines := 1 + int(share*float64(o.FillerMaxLines))
		lines = min(lines, o.FillerMaxLines, b.fittingLines(o.fillerViaRadius()*sqrt3/2, o.TraceStrokeWidth/2))
		f.add(path, lines)
	}

	keep := int(math.Round(o.FillerDensity * float64(len(f.paths))))
	for k, path := range f.paths[:keep] {
		for _, p := range path {
			b.wire[p] = true
		}
		for _, p := range []position{path[0], path[len(path)-1]} {
			b.vias = append(b.vias, p)
			b.radius[p] = o.fillerViaRadius()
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

// fillerStarts returns the fillerStarts cells with the most free neighbors
// among fillerCandidates random free cells. It leaves out the cells with
// fewer than fillerMinFreeNeighbors free neighbors.
func (b *board) fillerStarts(f *filler) []position {
	type candidate struct {
		p    position
		free int
	}
	var candidates []candidate
	for range fillerPicks {
		if len(candidates) == fillerCandidates {
			break
		}
		p := b.cells[b.rng.Intn(len(b.cells))]
		if !b.fillerCellFree(f, p) {
			continue
		}
		free := 0
		for _, d := range directions {
			if b.fillerCellFree(f, p.Add(d)) {
				free++
			}
		}
		if free >= fillerMinFreeNeighbors {
			candidates = append(candidates, candidate{p, free})
		}
	}
	slices.SortStableFunc(candidates, func(x, y candidate) int { return y.free - x.free })
	var starts []position
	for _, c := range candidates[:min(fillerStarts, len(candidates))] {
		starts = append(starts, c.p)
	}
	return starts
}

// fillerCellFree reports whether no component, contact, or trace uses p.
func (b *board) fillerCellFree(f *filler, p position) bool {
	_, taken := b.radius[p]
	return b.isCell[p] && !taken && !b.wire[p] && !f.used[p]
}

// viaFits reports whether a via at p keeps its distance from every
// component, contact, and other via.
func (b *board) viaFits(f *filler, p position) bool {
	r := b.o.fillerViaRadius()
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

// growFiller grows filler traces through each of the starts. It draws a
// target length, and for each start and each of the six directions, it grows
// a first arm from the start in that direction and a second arm from the
// start in one of the three directions that leave the first arm straight or
// at 60 degrees. It returns the trace whose length lies nearest to the target
// and, among those, the one with the most bends, or nil if no trace is long
// enough. The directions along the axis that the filler uses least come
// first, so that they win ties.
func (b *board) growFiller(f *filler, starts []position) []position {
	target := fillerMinLength + b.rng.Intn(fillerMaxLength-fillerMinLength+1)
	order := b.rng.Perm(6)
	slices.SortStableFunc(order, func(x, y int) int { return f.axes[x%3] - f.axes[y%3] })
	var best []position
	for _, start := range starts {
		for _, d := range order {
			first := b.growArm(f, []position{start}, d, target, fillerMaxBends)
			slices.Reverse(first)
			for _, turn := range []int{3, 2, 4} {
				path := b.growArm(f, slices.Clone(first), (d+turn)%6, target, fillerMaxBends-bends(first))
				path = b.trimFiller(f, path)
				if path == nil {
					continue
				}
				if best == nil || abs(len(path)-target) < abs(len(best)-target) ||
					abs(len(path)-target) == abs(len(best)-target) && bends(path) > bends(best) {
					best = path
				}
			}
		}
	}
	return best
}

// growArm extends path, which ends at the cell where the arm starts, by up to
// length cells in all, starting in direction d. The arm runs straight for a
// planned 2 to 4 steps and then turns by 60 degrees, as long as it has bends
// left. It turns to the same side as its previous turn if it can, so that its
// bends form arcs instead of zigzags. It also turns early if its way is
// blocked. The first step counts as a bend if it changes the direction of
// path.
func (b *board) growArm(f *filler, path []position, d, length, bendsLeft int) []position {
	if n := len(path); n > 1 && path[n-1].Sub(path[n-2]) != directions[d] {
		if bendsLeft == 0 {
			return path
		}
		bendsLeft--
	}
	run, side := 0, b.rng.Intn(2)
	planned := fillerMinRun + b.rng.Intn(fillerRunRange)
	turn := func() bool {
		if bendsLeft == 0 || run < fillerMinRun {
			return false
		}
		for _, s := range []int{side, 1 - side} {
			next := (d + []int{1, 5}[s]) % 6
			if b.fillerStepFree(f, path, next) {
				d, side = next, s
				bendsLeft--
				run = 0
				planned = fillerMinRun + b.rng.Intn(fillerRunRange)
				return true
			}
		}
		return false
	}
	for len(path) < length {
		if run >= planned && !turn() {
			planned = run + fillerMinRun
		}
		if !b.fillerStepFree(f, path, d) && !turn() {
			break
		}
		path = append(path, path[len(path)-1].Add(directions[d]))
		run++
	}
	return path
}

// trimFiller drops cells from both ends of path until a via fits at each end
// and, unless the path is straight, each end run is at least fillerMinRun
// steps long. It returns nil if fewer than fillerMinLength cells remain.
func (b *board) trimFiller(f *filler, path []position) []position {
	for range 2 {
		for len(path) >= fillerMinLength {
			run := lastRun(path)
			if b.viaFits(f, path[len(path)-1]) && (run >= fillerMinRun || run == len(path)-1) {
				break
			}
			path = path[:len(path)-1]
		}
		if len(path) < fillerMinLength {
			return nil
		}
		slices.Reverse(path)
	}
	return path
}

// lastRun returns the number of steps of the straight run at the end of path.
func lastRun(path []position) int {
	n := len(path) - 1
	run := 1
	for run < n && path[n-run].Sub(path[n-run-1]) == path[n].Sub(path[n-1]) {
		run++
	}
	return run
}

// bends returns the number of bends of path.
func bends(path []position) int {
	count := 0
	for i := 2; i < len(path); i++ {
		if path[i].Sub(path[i-1]) != path[i-1].Sub(path[i-2]) {
			count++
		}
	}
	return count
}

func abs(x int) int {
	return max(x, -x)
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
