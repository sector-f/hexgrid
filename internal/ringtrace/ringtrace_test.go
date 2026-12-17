package ringtrace

import (
	"math"
	"testing"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/geometry"
	"github.com/sector-f/hexgrid/internal/gridgeom"
	"github.com/sector-f/hexgrid/internal/latticepath"
)

// disk returns the cells within radius steps of center, ordered by R and then
// by Q.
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

// setOf returns the cells as a set.
func setOf(cells []hexgrid.GridPosition) map[hexgrid.GridPosition]bool {
	set := make(map[hexgrid.GridPosition]bool, len(cells))
	for _, p := range cells {
		set[p] = true
	}
	return set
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

// TestPathsTraceTheEdge checks that the loop around a disk runs through the
// cells of its outer ring in order.
func TestPathsTraceTheEdge(t *testing.T) {
	cells := disk(hexgrid.GridPosition{}, 3)
	loops := Paths(cells, setOf(cells), nil, nil)
	if len(loops) != 1 || !loops[0].Closed {
		t.Fatalf("got %d paths, want 1 closed loop", len(loops))
	}
	if len(loops[0].Cells) != 18 {
		t.Errorf("the loop has %d cells, want the 18 cells of the outer ring", len(loops[0].Cells))
	}
	for _, p := range loops[0].Cells {
		if p.DistanceTo(hexgrid.GridPosition{}) != 3 {
			t.Errorf("the loop passes through %v, which is not on the outer ring", p)
		}
	}
	checkClosedWalk(t, loops[0].Cells)
}

// TestPathsSplitAtNarrowPassages checks that two disks joined by a passage
// one cell wide get one loop each, and that no loop passes through the
// passage.
func TestPathsSplitAtNarrowPassages(t *testing.T) {
	left, right := hexgrid.GridPosition{Q: -6}, hexgrid.GridPosition{Q: 6}
	cells := append(disk(left, 2), disk(right, 2)...)
	for q := -3; q <= 3; q++ {
		cells = append(cells, hexgrid.GridPosition{Q: q})
	}
	loops := Paths(cells, setOf(cells), nil, nil)
	if len(loops) != 2 {
		t.Fatalf("got %d paths, want 2", len(loops))
	}
	seen := make(map[hexgrid.GridPosition]bool)
	for _, loop := range loops {
		if !loop.Closed {
			t.Error("a path is open, want a closed loop")
		}
		checkClosedWalk(t, loop.Cells)
		for _, p := range loop.Cells {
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

// TestPathsOpenAtOpenPositions checks that a ring whose edge passes beyond an
// open edge becomes an open path that stops at that edge. The region is a
// disk, and the positions just past its left side are open.
func TestPathsOpenAtOpenPositions(t *testing.T) {
	cells := disk(hexgrid.GridPosition{}, 3)
	region := setOf(cells)
	open := make(map[hexgrid.GridPosition]bool)
	for _, p := range cells {
		for _, d := range latticepath.Directions {
			next := p.Add(d)
			if !region[next] && next.Q < -1 {
				open[next] = true
			}
		}
	}
	paths := Paths(cells, region, open, nil)
	if len(paths) != 1 || paths[0].Closed {
		t.Fatalf("got %d paths, want 1 open path", len(paths))
	}
	path := paths[0]
	for _, p := range path.Cells {
		if p.Q < -1 && p.DistanceTo(hexgrid.GridPosition{}) == 3 {
			t.Errorf("the path runs along the open edge through %v", p)
		}
	}
	if !open[path.Before] || !open[path.After] {
		t.Errorf("the path runs from %v to %v, want two open positions", path.Before, path.After)
	}
}

// TestPathsStopAtUndrawableCells checks that a loop that passes through an
// undrawable cell becomes an open path that starts and ends beside that cell.
func TestPathsStopAtUndrawableCells(t *testing.T) {
	cells := disk(hexgrid.GridPosition{}, 3)
	stop := hexgrid.GridPosition{Q: 3}
	paths := Paths(cells, setOf(cells), nil, map[hexgrid.GridPosition]bool{stop: true})
	if len(paths) != 1 || paths[0].Closed {
		t.Fatalf("got %d paths, want 1 open path", len(paths))
	}
	path := paths[0]
	if len(path.Cells) != 17 {
		t.Errorf("the path has %d cells, want the 17 other cells of the outer ring", len(path.Cells))
	}
	if path.Before != stop || path.After != stop {
		t.Errorf("the path runs from %v to %v, want it to start and end beside %v", path.Before, path.After, stop)
	}
}

// TestExtensionLeavesTheCanvas checks that an extension keeps the path's
// direction if it can, turns toward beyond if it cannot, and gives up if
// neither direction leaves the canvas.
func TestExtensionLeavesTheCanvas(t *testing.T) {
	east, southeast := hexgrid.GridPosition{Q: 1}, hexgrid.GridPosition{R: 1}
	end := hexgrid.GridPosition{}
	previous := end.Sub(east)
	beyond := end.Add(southeast)
	offCanvas := func(p hexgrid.GridPosition) bool { return p.Q >= 3 || p.R >= 3 }

	all := func(hexgrid.GridPosition) bool { return true }
	if got := Extension(end, previous, beyond, all, offCanvas); len(got) != 3 || got[2] != (hexgrid.GridPosition{Q: 3}) {
		t.Errorf("extension = %v, want three steps east", got)
	}
	noEast := func(p hexgrid.GridPosition) bool { return p.Q == 0 }
	if got := Extension(end, previous, beyond, noEast, offCanvas); len(got) != 3 || got[2] != (hexgrid.GridPosition{R: 3}) {
		t.Errorf("extension = %v, want three steps southeast", got)
	}
	none := func(hexgrid.GridPosition) bool { return false }
	if got := Extension(end, previous, beyond, none, offCanvas); got != nil {
		t.Errorf("extension = %v, want nil when no position is passable", got)
	}
}

func TestBeyondCanvasFollowsTheOutline(t *testing.T) {
	const width, height, pitch = 10.0, 8.0, 0.5
	// nearest returns the lattice position whose center is closest to (x, y).
	nearest := func(x, y float64) hexgrid.GridPosition {
		best, bestDistance := hexgrid.GridPosition{}, math.Inf(1)
		for q := -40; q <= 40; q++ {
			for r := -40; r <= 40; r++ {
				c := gridgeom.PositionToPoint(q, r, width, height, pitch, "pointy")
				if d := math.Hypot(c.X-x, c.Y-y); d < bestDistance {
					best, bestDistance = hexgrid.GridPosition{Q: q, R: r}, d
				}
			}
		}
		return best
	}
	// The left side of the trapezoid runs from (0, 0) to (3, 8), so the bottom
	// left corner of the canvas lies more than two inches outside it.
	trapezoid := geometry.Outline{BottomWidth: 4}
	corner := nearest(0.5, 7.5)
	center := nearest(width/2, height/2)
	if !BeyondCanvas(corner, width, height, pitch, "pointy", trapezoid) {
		t.Error("a position in a cut corner of the trapezoid is not beyond the canvas")
	}
	if BeyondCanvas(corner, width, height, pitch, "pointy", geometry.Outline{}) {
		t.Error("a position in a corner of the canvas is beyond the canvas without an outline")
	}
	if BeyondCanvas(center, width, height, pitch, "pointy", trapezoid) {
		t.Error("the center of the canvas is beyond the canvas")
	}
}
