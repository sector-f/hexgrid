package hive

import (
	"slices"
	"testing"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/latticepath"
)

// disk returns the cells within radius steps of center, ordered by R and then
// by Q like hive.cells.
func disk(center hexgrid.GridPosition, radius int) []hexgrid.GridPosition {
	var cells []hexgrid.GridPosition
	for r := -radius; r <= radius; r++ {
		for q := -radius; q <= radius; q++ {
			p := center.Add(hexgrid.GridPosition{Q: q, R: r})
			if p.DistanceTo(center) <= radius {
				cells = append(cells, p)
			}
		}
	}
	return cells
}

// checkClosedWalk reports an error if consecutive cells of walk, including the
// last and the first, are not neighbors.
func checkClosedWalk(t *testing.T, walk []hexgrid.GridPosition) {
	t.Helper()
	for i, p := range walk {
		next := walk[(i+1)%len(walk)]
		if _, ok := latticepath.DirectionIndex(next.Sub(p)); !ok {
			t.Errorf("cells %v and %v of the loop are not neighbors", p, next)
		}
	}
}

// TestRingLoopsTraceTheEdge checks that the loop around a disk runs through
// the cells of its outer ring in order.
func TestRingLoopsTraceTheEdge(t *testing.T) {
	cells := disk(hexgrid.GridPosition{}, 3)
	region := make(map[hexgrid.GridPosition]bool)
	for _, p := range cells {
		region[p] = true
	}
	loops := ringLoops(cells, region)
	if len(loops) != 1 {
		t.Fatalf("got %d loops, want 1", len(loops))
	}
	if len(loops[0]) != 18 {
		t.Errorf("the loop has %d cells, want the 18 cells of the outer ring", len(loops[0]))
	}
	for _, p := range loops[0] {
		if p.DistanceTo(hexgrid.GridPosition{}) != 3 {
			t.Errorf("the loop passes through %v, which is not on the outer ring", p)
		}
	}
	checkClosedWalk(t, loops[0])
}

// TestRingLoopsSplitAtNarrowPassages checks that two disks joined by a passage
// one cell wide get one loop each, and that no loop passes through the
// passage.
func TestRingLoopsSplitAtNarrowPassages(t *testing.T) {
	left, right := hexgrid.GridPosition{Q: -6}, hexgrid.GridPosition{Q: 6}
	cells := append(disk(left, 2), disk(right, 2)...)
	for q := -3; q <= 3; q++ {
		cells = append(cells, hexgrid.GridPosition{Q: q})
	}
	region := make(map[hexgrid.GridPosition]bool)
	for _, p := range cells {
		region[p] = true
	}
	loops := ringLoops(cells, region)
	if len(loops) != 2 {
		t.Fatalf("got %d loops, want 2", len(loops))
	}
	seen := make(map[hexgrid.GridPosition]bool)
	for _, walk := range loops {
		checkClosedWalk(t, walk)
		for _, p := range walk {
			if seen[p] {
				t.Errorf("the loops pass through %v twice", p)
			}
			seen[p] = true
			if p.DistanceTo(left) > 2 && p.DistanceTo(right) > 2 {
				t.Errorf("a loop passes through %v in the passage", p)
			}
		}
	}
}

// TestLoopsFillTheSpaces checks that the loops are closed traces that start and
// end at pads, that no two traces share a cell, that no loop enters a cluster,
// and that more fill draws more loops without changing the rest of the hive.
func TestLoopsFillTheSpaces(t *testing.T) {
	plain := buildTestHive(t, DefaultOptions(), 1)
	counts := make(map[float64]int)
	for _, fill := range []float64{0.01, 0.5, 1} {
		opts := DefaultOptions()
		opts.LoopFill = fill
		h := buildTestHive(t, opts, 1)
		ribbons := len(plain.traces)
		if !slices.EqualFunc(h.traces[:ribbons], plain.traces, func(a, b hexgrid.GridTrace) bool {
			return a.Start == b.Start && slices.Equal(a.Path, b.Path)
		}) {
			t.Fatalf("fill %g changed the ribbons", fill)
		}
		loops := h.traces[ribbons:]
		counts[fill] = len(loops)
		if len(h.pads) != len(loops) {
			t.Errorf("fill %g: %d pads for %d loops", fill, len(h.pads), len(loops))
		}

		seen := make(map[hexgrid.GridPosition]int)
		for i, trace := range h.traces {
			path := tracePath(trace)
			if i >= ribbons {
				pad := h.pads[i-ribbons].Position
				if trace.Lines != opts.LoopLines || path[0] != pad || path[len(path)-1] != pad {
					t.Errorf("fill %g: loop %d has %d lines and runs from %v to %v, want %d lines from the pad %v back to it", fill, i, trace.Lines, path[0], path[len(path)-1], opts.LoopLines, pad)
				}
				// The last cell of a loop is its first cell again.
				path = path[:len(path)-1]
				for _, p := range path {
					if _, owned := h.owner[p]; owned {
						t.Errorf("fill %g: loop %d passes through the cluster cell %v", fill, i, p)
					}
				}
			}
			for _, p := range path {
				if other, taken := seen[p]; taken {
					t.Errorf("fill %g: traces %d and %d share the cell %v", fill, other, i, p)
				}
				seen[p] = i
			}
		}

		if _, err := hexgrid.BuildGeometry(h.scene("")); err != nil {
			t.Fatalf("fill %g: %v", fill, err)
		}
	}
	if !(0 < counts[0.01] && counts[0.01] < counts[0.5] && counts[0.5] < counts[1]) {
		t.Errorf("loop counts for fills 0.01, 0.5, and 1 are %d, %d, and %d, want them to increase", counts[0.01], counts[0.5], counts[1])
	}
}
