package void

import (
	"fmt"
	"math"
	"reflect"
	"slices"
	"testing"
)

var directions = []string{FromTop, FromBottom, FromLeft, FromRight, FromTopLeft, FromTopRight, FromBottomLeft, FromBottomRight}

// TestTracesFollowTheirDirection checks that most of the length of the traces leads away from the
// edge or the corner where they come from.
func TestTracesFollowTheirDirection(t *testing.T) {
	t.Parallel()

	headings := []Point{{Y: 1}, {Y: -1}, {X: 1}, {X: -1}, {X: 1, Y: 1}, {X: -1, Y: 1}, {X: 1, Y: -1}, {X: -1, Y: -1}}
	for i, from := range directions {
		for _, orientation := range []string{"pointy", "flat"} {
			p := draw(t, 3, func(o *Options) { o.Kind, o.From, o.Orientation, o.Sides = KindFull, from, orientation, false })
			along, total := 0.0, 0.0
			for _, w := range p.wires {
				start, end := p.o.position(w.Start), p.o.position(w.end())
				along += dot(sub(end, start), headings[i]) / math.Hypot(headings[i].X, headings[i].Y)
				total += apart(start, end)
			}
			if along < 0.8*total {
				t.Errorf("%s, %s: the traces go only %.0f%% of their way in their direction", from, orientation, 100*along/total)
			}
		}
	}
}

// TestSidesFillTheFarPart checks that the traces from the sides start far from the edge where the
// other traces come from.
func TestSidesFillTheFarPart(t *testing.T) {
	t.Parallel()

	for _, sides := range []bool{true, false} {
		p := draw(t, 1, func(o *Options) { o.Kind, o.From, o.Orientation, o.Sides = KindFull, FromTop, "flat", sides })
		count := 0
		for _, w := range p.wires {
			start := p.o.position(w.Start)
			if p.board.flow.toSource(start) <= 0 {
				continue
			}
			count++
			if p.board.flow.depth(start) < sidesFrom*p.board.flow.length-2 {
				t.Errorf("a trace starts beside the canvas at %v", start)
			}
		}
		if sides != (count > 0) {
			t.Errorf("sides %v: %d traces come from the sides", sides, count)
		}
	}
}

// TestTheVoidBreaksTheTraces checks that the void does not change the traces with a direction, except
// that it breaks the ones in its way, and that the broken ones end at pads.
func TestTheVoidBreaksTheTraces(t *testing.T) {
	for _, kind := range []string{KindNothing, KindEclipse, KindRift} {
		for i, from := range directions {
			for _, ending := range []string{EndingStop, EndingCut} {
				if kind != KindNothing && ending == EndingCut {
					continue
				}
				t.Run(fmt.Sprintf("%s %s %s", kind, from, ending), func(t *testing.T) {
					t.Parallel()
					configure := func(kind string) *picture {
						return draw(t, int64(i), func(o *Options) { o.Kind, o.From, o.Ending, o.Shape = kind, from, ending, ShapeAuto })
					}
					p, full := configure(kind), configure(KindFull)
					if !slices.EqualFunc(p.wires, full.wires, func(a, b wire) bool { return slices.Equal(a.Path, b.Path) }) {
						t.Error("the void changes the ways of the traces")
					}
					lines, err := p.layOut(t.Context())
					if err != nil {
						t.Fatal(err)
					}
					parts := p.breakUp(lines, stageRand(int64(i), stageMarks))
					if p.thing.padded {
						p.sizePads(parts)
					}
					broken := 0
					type end struct {
						at  Point
						pad pad
					}
					var pads []end
					for _, part := range parts {
						line := part.line
						if part.brokenFirst || part.brokenLast {
							broken++
						}
						for _, q := range line {
							if p.thing.distance(q) < p.thing.gap()-0.05 || p.thing.covers(q) && p.thing.distance(q) > 0.05 {
								t.Fatalf("a trace comes too close to the void at %v", q)
							}
						}
						if ending == EndingCut {
							continue
						}
						ends := []end{{line[len(line)-1], part.last}}
						if part.brokenFirst {
							ends = append(ends, end{line[0], part.first})
						}
						for _, e := range ends {
							if e.pad.radius <= 0 {
								t.Errorf("the trace that ends at %v has no pad", e.at)
							}
						}
						pads = append(pads, ends...)
					}
					if broken < 5 {
						t.Errorf("the void breaks only %d traces", broken)
					}
					for i, pad := range pads {
						for _, other := range pads[:i] {
							if apart(pad.at, other.at) < pad.pad.radius+other.pad.radius {
								t.Errorf("the pads at %v and %v touch", pad.at, other.at)
							}
						}
					}
				})
			}
		}
	}
}

// TestPadsDoNotMoveTheEnds checks that the traces end at the same places with and without pads at the
// void, and that the other pads stay the same.
func TestPadsDoNotMoveTheEnds(t *testing.T) {
	t.Parallel()
	for _, shape := range []string{ShapeRectangle, ShapeCircle} {
		traces, pads := map[string][][]Point{}, map[string][]pad{}
		for _, ending := range []string{EndingStop, EndingCut} {
			p := draw(t, 2, func(o *Options) { o.Kind, o.Shape, o.From, o.Ending, o.Moat = KindNothing, shape, FromTop, ending, 6 })
			parts := breakUpAgain(t, p)
			if p.thing.padded {
				p.sizePads(parts)
			}
			for _, part := range parts {
				traces[ending] = append(traces[ending], part.line)
				if !part.brokenLast {
					pads[ending] = append(pads[ending], part.last)
				}
			}
		}
		if !reflect.DeepEqual(traces[EndingStop], traces[EndingCut]) {
			t.Errorf("%s: the pads change where the traces end", shape)
		}
		if !reflect.DeepEqual(pads[EndingStop], pads[EndingCut]) {
			t.Errorf("%s: the ending changes the pads away from the void", shape)
		}
	}
}

// TestBreachesFollowTheDirection checks that an eclipse can have breaches in every direction.
func TestBreachesFollowTheDirection(t *testing.T) {
	t.Parallel()

	for _, from := range directions {
		for _, orientation := range []string{"pointy", "flat"} {
			breached := false
			for seed := int64(0); seed < 4 && !breached; seed++ {
				p := draw(t, seed, func(o *Options) { o.From, o.Breaches, o.Orientation = from, 1, orientation })
				breached = len(p.breached) > 0
			}
			if !breached {
				t.Errorf("%s, %s: no eclipse has a breach", from, orientation)
			}
		}
	}
}

// TestTracesFromAllEdgesAreMostlyDiagonal checks that horizontal traces do not dominate a tall canvas.
func TestTracesFromAllEdgesAreMostlyDiagonal(t *testing.T) {
	t.Parallel()
	horizontal, total := 0.0, 0.0
	for seed := range int64(4) {
		p := draw(t, seed, func(o *Options) { o.Kind, o.Width, o.Height = KindFull, 8, 12 })
		lines, err := p.layOut(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		for _, wire := range lines {
			for _, line := range wire {
				for i := 1; i < len(line); i++ {
					length := apart(line[i-1], line[i])
					total += length
					if math.Abs(line[i].Y-line[i-1].Y) < 1e-6 {
						horizontal += length
					}
				}
			}
		}
	}
	if share := horizontal / total; share > 0.36 {
		t.Errorf("%.0f%% of the length of the traces is horizontal", 100*share)
	}
}
