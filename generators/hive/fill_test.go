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
	loops := ringPaths(cells, region, nil, nil)
	if len(loops) != 1 || !loops[0].closed {
		t.Fatalf("got %d paths, want 1 closed loop", len(loops))
	}
	if len(loops[0].cells) != 18 {
		t.Errorf("the loop has %d cells, want the 18 cells of the outer ring", len(loops[0].cells))
	}
	for _, p := range loops[0].cells {
		if p.DistanceTo(hexgrid.GridPosition{}) != 3 {
			t.Errorf("the loop passes through %v, which is not on the outer ring", p)
		}
	}
	checkClosedWalk(t, loops[0].cells)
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
	loops := ringPaths(cells, region, nil, nil)
	if len(loops) != 2 {
		t.Fatalf("got %d paths, want 2", len(loops))
	}
	seen := make(map[hexgrid.GridPosition]bool)
	for _, loop := range loops {
		if !loop.closed {
			t.Error("a path is open, want a closed loop")
		}
		checkClosedWalk(t, loop.cells)
		for _, p := range loop.cells {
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

// TestRingPathsOpenAtOpenPositions checks that a ring whose edge passes beyond
// an open edge becomes an open path that stops at that edge. The region is a
// disk, and the positions just past its left side are open.
func TestRingPathsOpenAtOpenPositions(t *testing.T) {
	cells := disk(hexgrid.GridPosition{}, 3)
	region := make(map[hexgrid.GridPosition]bool)
	for _, p := range cells {
		region[p] = true
	}
	open := make(map[hexgrid.GridPosition]bool)
	for _, p := range cells {
		for _, d := range latticepath.Directions {
			next := p.Add(d)
			if !region[next] && next.Q < -1 {
				open[next] = true
			}
		}
	}
	paths := ringPaths(cells, region, open, nil)
	if len(paths) != 1 || paths[0].closed {
		t.Fatalf("got %d paths, want 1 open path", len(paths))
	}
	path := paths[0]
	for _, p := range path.cells {
		if p.Q < -1 && p.DistanceTo(hexgrid.GridPosition{}) == 3 {
			t.Errorf("the path runs along the open edge through %v", p)
		}
	}
	if !open[path.before] || !open[path.after] {
		t.Errorf("the path runs from %v to %v, want two open positions", path.before, path.after)
	}
}

// TestLoopsFillTheSpaces checks that the loops are closed traces that end where
// they start and add no components, that the open paths start and end beyond the canvas, that no two
// traces share a cell, that no loop enters a cluster, that no trace runs along
// an open edge of the canvas, and that more fill draws more loops without
// changing the rest of the hive.
func TestLoopsFillTheSpaces(t *testing.T) {
	for _, orientation := range []string{"pointy", "flat"} {
		t.Run(orientation, func(t *testing.T) { testLoopsFillTheSpaces(t, orientation) })
	}
}

func testLoopsFillTheSpaces(t *testing.T, orientation string) {
	plainOptions := DefaultOptions()
	plainOptions.Orientation = orientation
	plain := buildTestHive(t, plainOptions, 1)
	counts := make(map[float64]int)
	for _, fill := range []float64{0.01, 0.5, 1} {
		opts := plainOptions
		opts.LoopFill = fill
		h := buildTestHive(t, opts, 1)
		ribbons := len(plain.traces)
		if !slices.EqualFunc(h.traces[:ribbons], plain.traces, func(a, b hexgrid.GridTrace) bool {
			return a.Start == b.Start && slices.Equal(a.Path, b.Path)
		}) {
			t.Fatalf("fill %g changed the ribbons", fill)
		}
		counts[fill] = len(h.traces) - ribbons
		edge := h.edgeCells(h.openCells())
		seen := make(map[hexgrid.GridPosition]int)
		for i, trace := range h.traces {
			path := tracePath(trace)
			if i >= ribbons {
				start, end := path[0], path[len(path)-1]
				if trace.HideTerminal {
					if start != end {
						t.Errorf("fill %g: loop %d runs from %v to %v, want it to end where it starts", fill, i, start, end)
					}
					// The last cell of a loop is its first cell again.
					path = path[:len(path)-1]
				} else if h.onCanvas[start] || h.onCanvas[end] {
					t.Errorf("fill %g: open path %d runs from %v to %v, want two positions beyond the canvas", fill, i, start, end)
				}
				if trace.Lines != opts.LoopLines {
					t.Errorf("fill %g: loop %d has %d lines, want %d", fill, i, trace.Lines, opts.LoopLines)
				}
				for j, p := range path {
					if _, owned := h.owner[p]; owned {
						t.Errorf("fill %g: loop %d passes through the cluster cell %v", fill, i, p)
					}
					// A loop never passes beside an open edge. An open path
					// passes beside one only where it runs straight off the
					// canvas.
					if edge[p] && (trace.HideTerminal || !straight(path[:j+1]) && !straight(path[j:])) {
						t.Errorf("fill %g: loop %d runs along an open edge at %v", fill, i, p)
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

		scene := h.scene("")
		if _, err := hexgrid.BuildGeometry(scene); err != nil {
			t.Fatalf("fill %g: %v", fill, err)
		}
		// Every component of the base layer draws a cluster cell, so the
		// loops add no components.
		if got, want := len(scene.Layers[0].Components), len(h.owner); got != want {
			t.Errorf("fill %g: base layer has %d components, want %d for the cluster cells", fill, got, want)
		}
	}
	if !(0 < counts[0.01] && counts[0.01] < counts[0.5] && counts[0.5] < counts[1]) {
		t.Errorf("loop counts for fills 0.01, 0.5, and 1 are %d, %d, and %d, want them to increase", counts[0.01], counts[0.5], counts[1])
	}
}

// straight reports whether every step of path goes in the same direction.
func straight(path []hexgrid.GridPosition) bool {
	for i := 2; i < len(path); i++ {
		if path[i].Sub(path[i-1]) != path[1].Sub(path[0]) {
			return false
		}
	}
	return true
}
