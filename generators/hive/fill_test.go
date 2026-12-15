package hive

import (
	"slices"
	"testing"

	"github.com/sector-f/hexgrid"
)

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
