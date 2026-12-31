package void

import (
	"fmt"
	"math"
	"reflect"
	"slices"
	"testing"
)

// fromVoid sets the options of a picture whose traces start at the void.
func fromVoid(kind, shape, orientation string) func(*Options) {
	return func(o *Options) { o.From, o.Kind, o.Shape, o.Orientation = FromVoid, kind, shape, orientation }
}

// everyVoid calls check for each kind and shape of the void in both orientations.
func everyVoid(t *testing.T, check func(t *testing.T, seed int64, configure func(*Options))) {
	voids := [][2]string{{KindEclipse, ShapeAuto}, {KindRift, ShapeAuto}}
	for _, shape := range []string{ShapeRectangle, ShapeSquare, ShapeCircle, ShapeHexagon, ShapeTriangle} {
		voids = append(voids, [2]string{KindNothing, shape})
	}
	for i, void := range voids {
		for _, orientation := range []string{"pointy", "flat"} {
			t.Run(fmt.Sprintf("%s %s %s", void[0], void[1], orientation), func(t *testing.T) {
				t.Parallel()
				check(t, int64(i), fromVoid(void[0], void[1], orientation))
			})
		}
	}
}

// TestTracesStartAtTheVoid checks that every wire starts at a line of the thing in the void, or at the edge
// of an empty shape.
func TestTracesStartAtTheVoid(t *testing.T) {
	everyVoid(t, func(t *testing.T, seed int64, configure func(*Options)) {
		p := draw(t, seed, configure)
		for _, q := range breakUpAgain(t, p)[:len(p.wires)] {
			at := q.line[0]
			closest := math.Inf(1)
			for _, s := range p.thing.strands {
				closest = min(closest, toLine(at, s.points))
			}
			if p.thing.kind == KindNothing {
				closest = p.thing.distance(at)
			}
			// The rings consist of short straight pieces, so they are not exactly round.
			if closest > 0.01 {
				t.Errorf("a trace starts at %v, %.3f pitches from the thing", at, closest)
			}
		}
	})
}

// TestBranchesTouchOnlyTheirParents checks that a branch starts on another trace and keeps its distance
// from all others.
func TestBranchesTouchOnlyTheirParents(t *testing.T) {
	everyVoid(t, func(t *testing.T, seed int64, configure func(*Options)) {
		p := draw(t, seed, configure)
		if len(p.branches) == 0 {
			t.Fatal("there are no branches")
		}
		parts := breakUpAgain(t, p)
		for i, b := range p.branches {
			own := len(p.wires) + i
			if off := toLine(b.line[0], parts[b.parent].line); off > 1e-6 {
				t.Errorf("the branch at %v starts %g pitches from its parent", b.line[0], off)
			}
			rest := section(b.line, 0.35, lengthOf(b.line))
			for j, other := range parts[:own] {
				if !stayApart(rest, other.line, 0.25) {
					t.Errorf("the branch at %v touches the trace %d", b.line[0], j)
				}
			}
		}
	})
}

// TestFillOnlyAddsBranches checks that a fuller board contains the emptier one.
func TestFillOnlyAddsBranches(t *testing.T) {
	t.Parallel()
	var before *picture
	for _, fill := range []float64{0, 0.2, 0.7, 1} {
		p := draw(t, 3, func(o *Options) { o.From, o.Fill = FromVoid, fill })
		if fill == 0 && len(p.branches) > 0 {
			t.Errorf("a board without fill has %d branches", len(p.branches))
		}
		if before != nil {
			n := len(before.branches)
			if len(p.branches) <= n {
				t.Fatalf("the board has %d branches at %g and %d before", len(p.branches), fill, n)
			}
			if !reflect.DeepEqual(p.wires, before.wires) || n > 0 && !reflect.DeepEqual(p.branches[:n], before.branches) {
				t.Errorf("the fill %g changes the traces of a lower one", fill)
			}
		}
		before = p
	}
}

// TestBranchesLosePowerWithTheirParents checks that no branch has power if the trace has none where the
// branch starts.
func TestBranchesLosePowerWithTheirParents(t *testing.T) {
	t.Parallel()
	p := draw(t, 2, func(o *Options) { o.From, o.Drain = FromVoid, 12 })
	d := newDrain(p, stageRand(2, stageDrain))
	lines, err := p.layOut(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	var failures []failure
	for i, w := range p.wires {
		failures = append(failures, d.fail(lines[i][0], w))
	}
	dead := 0
	for _, b := range p.branches {
		parent := failures[b.parent]
		f := d.failBranch(b.line, parent)
		failures = append(failures, f)
		if distanceAlong(parent.line, b.line[0]) >= parent.at {
			dead++
			if f.at > 0 {
				t.Errorf("the branch at %v has power, but its parent has none", b.line[0])
			}
		}
	}
	if dead == 0 || dead == len(p.branches) {
		t.Errorf("%d of %d branches start without power, want some", dead, len(p.branches))
	}
}

// TestUnusualCanvasesFromVoid checks that no canvas makes the generator run forever or panic. A tiny one can
// have no room for a trace.
func TestUnusualCanvasesFromVoid(t *testing.T) {
	for _, size := range [][2]float64{{0.5, 0.5}, {1, 1}, {2, 2}, {20, 1}, {1.5, 9}} {
		for _, kind := range []string{KindEclipse, KindRift, KindNothing} {
			o := DefaultOptions()
			o.Width, o.Height, o.Kind, o.From, o.Seed = size[0], size[1], kind, FromVoid, new(int64(5))
			if _, err := Generate(o); err != nil {
				t.Errorf("%s, %v: %v", kind, size, err)
			}
		}
	}
}

// TestTraceFromEveryCorner checks that a trace starts exactly at each corner of an empty shape, and that it
// does not cross the shape.
func TestTraceFromEveryCorner(t *testing.T) {
	for shape, corners := range map[string]int{ShapeRectangle: 4, ShapeSquare: 4, ShapeHexagon: 6, ShapeTriangle: 3} {
		for _, orientation := range []string{"pointy", "flat"} {
			for name, configure := range map[string]func(*Options){
				"defaults":       func(*Options) {},
				"full board":     func(o *Options) { o.Fill = 1 },
				"cut":            func(o *Options) { o.Ending = EndingCut },
				"wide spacing":   func(o *Options) { o.TraceSpacing = 0.05 },
				"small void":     func(o *Options) { o.Size = 0.1 },
				"large void":     func(o *Options) { o.Size = 0.7 },
				"single traces":  func(o *Options) { o.MaxBundle = 1 },
				"few other pads": func(o *Options) { o.PadSpacing = 40 },
			} {
				t.Run(fmt.Sprintf("%s %s %s", shape, orientation, name), func(t *testing.T) {
					t.Parallel()
					for seed := range int64(3) {
						p := draw(t, seed, func(o *Options) {
							fromVoid(KindNothing, shape, orientation)(o)
							o.Fill = 0
							configure(o)
						})
						if len(p.thing.walls[0]) != corners {
							t.Fatalf("the shape has %d corners, want %d", len(p.thing.walls[0]), corners)
						}
						parts := breakUpAgain(t, p)
						for _, corner := range p.thing.walls[0] {
							if p.o.edgeDistance(corner) < 0 {
								continue
							}
							if !slices.ContainsFunc(parts, func(q part) bool {
								return apart(q.line[0], corner) < 1e-6 && p.reaches(q.line, q.wire) && (q.first.radius > 0) == p.thing.padded
							}) {
								t.Errorf("seed %d: no trace starts at the corner %v", seed, corner)
							}
						}
					}
				})
			}
		}
	}
}
