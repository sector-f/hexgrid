package hive

import (
	"cmp"
	"context"
	"math"
	"slices"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/geometry"
	"github.com/sector-f/hexgrid/internal/genutil"
	"github.com/sector-f/hexgrid/internal/gridgeom"
	"github.com/sector-f/hexgrid/internal/latticepath"
)

const (
	// bundleFitScale is the largest fraction of a cell's apothem that half of
	// a trace's lines may take up where the trace ends at the cell.
	bundleFitScale = 0.8
	// minRibbonTraces is the smallest number of traces in a ribbon.
	minRibbonTraces = 2
	// maxRibbonCandidates is the greatest number of pairs of rows, nearest
	// first, that addRibbon tries for one pair of clusters and one width.
	maxRibbonCandidates = 400
	// minLeg is the length, in lattice steps, of the shortest leg that a
	// ribbon may have, and goodLeg is the length at which a leg is long
	// enough to look deliberate.
	minLeg  = 2
	goodLeg = 3
)

// fits reports whether a trace with the given number of lines can end inside
// the hexagon of the cluster cell p, whose size can be smaller than a full
// cell.
func (h *hive) fits(p hexgrid.GridPosition, lines int) bool {
	return bundleHalfWidth(h.o, lines) < bundleFitScale*cellApothem(h.o)*h.cell[p].RadiusScale
}

// row is a straight line of neighboring rim cells of one cluster, where a
// ribbon can end. The cells are start, start+step, start+2*step,
// and so on.
type row struct {
	start, step hexgrid.GridPosition
	length      int
}

// cell returns the cell with the given index in the row.
func (r row) cell(i int) hexgrid.GridPosition {
	return r.start.Add(hexgrid.GridPosition{Q: r.step.Q * i, R: r.step.R * i})
}

// rows returns the rows of the given length in the cluster with the given
// index. Every cell of a row is a rim cell that no trace uses yet and that
// holds a trace with the given number of lines.
func (h *hive) rows(index, length, lines int) []row {
	endpoint := func(p hexgrid.GridPosition) bool {
		return h.inCluster(index, p) && !h.used[p] && h.isRim(p) && h.fits(p, lines)
	}
	var result []row
	for _, p := range h.clusters[index].cells {
		for _, step := range latticepath.Directions {
			r := row{start: p, step: step, length: length}
			ok := true
			for i := range length {
				if !endpoint(r.cell(i)) {
					ok = false
					break
				}
			}
			if ok {
				result = append(result, r)
			}
		}
	}
	return result
}

// axis returns the lattice axis of a direction: 0, 1, or 2. A direction and
// its opposite share an axis.
func axis(d hexgrid.GridPosition) int {
	i, _ := latticepath.DirectionIndex(d)
	return i % 3
}

// neighborPairs returns the pairs of neighboring clusters, nearest first. Two
// clusters are neighbors if no other cluster's center lies inside the circle
// whose diameter joins their centers. These pairs form the Gabriel graph of the
// cluster centers, which links every cluster to its nearest neighbors but
// never links two clusters across a third.
func (h *hive) neighborPairs() [][2]int {
	o := h.o
	centers := make([]geometry.Point, len(h.clusters))
	for i := range h.clusters {
		c := h.center(i)
		centers[i] = gridgeom.PositionToPoint(c.Q, c.R, o.Width, o.Height, o.Pitch, o.Orientation)
	}
	distance := func(a, b geometry.Point) float64 { return math.Hypot(a.X-b.X, a.Y-b.Y) }

	type pair struct {
		a, b     int
		distance float64
	}
	var pairs []pair
	for a := range h.clusters {
		for b := a + 1; b < len(h.clusters); b++ {
			middle := geometry.Point{X: (centers[a].X + centers[b].X) / 2, Y: (centers[a].Y + centers[b].Y) / 2}
			radius := distance(centers[a], centers[b]) / 2
			neighbors := true
			for c := range h.clusters {
				if c != a && c != b && distance(centers[c], middle) < radius {
					neighbors = false
					break
				}
			}
			if neighbors {
				pairs = append(pairs, pair{a, b, 2 * radius})
			}
		}
	}
	slices.SortStableFunc(pairs, func(x, y pair) int { return cmp.Compare(x.distance, y.distance) })
	result := make([][2]int, len(pairs))
	for i, p := range pairs {
		result[i] = [2]int{p.a, p.b}
	}
	return result
}

// addRibbons connects each pair of neighboring clusters with a ribbon, if one
// fits. It tries the nearest pairs first.
func (h *hive) addRibbons(ctx context.Context) error {
	for _, pair := range h.neighborPairs() {
		if err := genutil.CheckContext(ctx); err != nil {
			return err
		}
		if h.addRibbon(pair[0], pair[1]) {
			h.ribbons = append(h.ribbons, pair)
		}
	}
	return nil
}

// addRibbon connects the clusters with the indices a and b with a ribbon, and
// it reports false if no ribbon fits. It tries the widest ribbons first, and
// for each width, the nearest pairs of rows first.
//
// Each trace of a ribbon follows the same path, shifted by one step along the
// rows at its ends. The path uses the two lattice axes that the rows do not
// use, so the shifted copies run side by side and never meet.
func (h *hive) addRibbon(a, b int) bool {
	for width := h.o.RibbonTraces; width >= minRibbonTraces; width-- {
		type ends struct {
			from, to row
			distance int
		}
		var candidates []ends
		rowsB := h.rows(b, width, h.o.RibbonLines)
		for _, from := range h.rows(a, width, h.o.RibbonLines) {
			for _, to := range rowsB {
				if to.step == from.step {
					candidates = append(candidates, ends{from, to, from.start.DistanceTo(to.start)})
				}
			}
		}
		slices.SortStableFunc(candidates, func(x, y ends) int { return cmp.Compare(x.distance, y.distance) })
		for _, c := range candidates[:min(maxRibbonCandidates, len(candidates))] {
			shapes := ribbonShapes(c.from.start, c.to.start, c.from.step)
			// A very short leg looks like a glitch. The search skips the
			// shapes with a leg shorter than minLeg steps, and it tries the
			// shapes whose shortest leg is at least goodLeg steps long first,
			// in random order.
			h.rng.Shuffle(len(shapes), func(i, j int) { shapes[i], shapes[j] = shapes[j], shapes[i] })
			slices.SortStableFunc(shapes, func(x, y []leg) int {
				return cmp.Compare(min(shortestLeg(y), goodLeg), min(shortestLeg(x), goodLeg))
			})
			for _, shape := range shapes {
				if shortestLeg(shape) < minLeg {
					continue
				}
				copies := shifted(walk(c.from.start, shape), c.from.step, width)
				if !h.allClear(copies) {
					continue
				}
				for _, p := range copies {
					h.addTrace(p, h.o.RibbonLines)
				}
				for i := range width {
					h.clusters[a].entries = append(h.clusters[a].entries, c.from.cell(i))
					h.clusters[b].entries = append(h.clusters[b].entries, c.to.cell(i))
				}
				return true
			}
		}
	}
	return false
}

// ribbonShapes returns the legs of the paths from a to b that use only the two
// lattice axes other than the axis of step, and that turn at most twice. It
// returns nil if the line from a to b needs the axis of step.
func ribbonShapes(a, b, step hexgrid.GridPosition) [][]leg {
	diff := b.Sub(a)
	for i := range latticepath.Directions {
		d1, d2 := latticepath.Direction(i), latticepath.Direction(i+1)
		// Solve x*d1 + y*d2 = diff. The determinant of two neighboring
		// directions is 1 or -1, so the solution is a pair of integers.
		det := d1.Q*d2.R - d2.Q*d1.R
		x := (diff.Q*d2.R - d2.Q*diff.R) / det
		y := (d1.Q*diff.R - diff.Q*d1.R) / det
		if x < 0 || y < 0 {
			continue
		}
		if (x > 0 && axis(d1) == axis(step)) || (y > 0 && axis(d2) == axis(step)) {
			return nil
		}
		// A path takes x steps along d1 and y steps along d2. It can split
		// either count around the other, which gives up to two bends.
		var shapes [][]leg
		for x1 := 0; x1 <= x; x1++ {
			shapes = append(shapes, []leg{{d1, x1}, {d2, y}, {d1, x - x1}})
		}
		for y1 := 1; y1 < y; y1++ {
			shapes = append(shapes, []leg{{d2, y1}, {d1, x}, {d2, y - y1}})
		}
		return shapes
	}
	return nil
}

// leg is a straight part of a path: steps steps in the direction d.
type leg struct {
	d     hexgrid.GridPosition
	steps int
}

// shortestLeg returns the number of steps in the shortest leg of shape that has
// any steps.
func shortestLeg(shape []leg) int {
	shortest := math.MaxInt
	for _, l := range shape {
		if l.steps > 0 {
			shortest = min(shortest, l.steps)
		}
	}
	return shortest
}

// walk returns the cells of the path that starts at start and follows legs.
func walk(start hexgrid.GridPosition, legs []leg) []hexgrid.GridPosition {
	path := []hexgrid.GridPosition{start}
	for _, l := range legs {
		for range l.steps {
			path = append(path, path[len(path)-1].Add(l.d))
		}
	}
	return path
}

// shifted returns count copies of path. Copy i is shifted by i steps in the
// direction step.
func shifted(path []hexgrid.GridPosition, step hexgrid.GridPosition, count int) [][]hexgrid.GridPosition {
	copies := make([][]hexgrid.GridPosition, count)
	for i := range count {
		shift := hexgrid.GridPosition{Q: step.Q * i, R: step.R * i}
		for _, p := range path {
			copies[i] = append(copies[i], p.Add(shift))
		}
	}
	return copies
}

// allClear reports whether every cell of every path between its two ends is
// free.
func (h *hive) allClear(paths [][]hexgrid.GridPosition) bool {
	for _, path := range paths {
		if len(path) < 3 {
			return false
		}
		for _, p := range path[1 : len(path)-1] {
			if !h.free(p) {
				return false
			}
		}
	}
	return true
}

// addTrace adds a trace along path and marks its cells as used. The trace
// ends flush at the cluster cell at the end of the path.
func (h *hive) addTrace(path []hexgrid.GridPosition, lines int) {
	h.traces = append(h.traces, hexgrid.GridTrace{
		Start:        path[0],
		Path:         latticepath.CompressPath(path),
		Lines:        lines,
		HideTerminal: true,
	})
	for _, p := range path {
		h.used[p] = true
	}
}
