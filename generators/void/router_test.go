package void

import (
	"math"
	"testing"
)

// touching returns the number of places where the lines of two wires are closer together than the
// lines of one bundle.
func touching(p *picture, lines [][][]Point) int {
	type segment struct {
		a, b Point
		wire int
	}
	type square struct{ x, y int }
	squareOf := func(q Point) square { return square{int(math.Floor(q.X)), int(math.Floor(q.Y))} }
	segments := map[square][]segment{}
	closest := 0.89 * p.o.TraceSpacing / p.o.Pitch
	touching := 0
	for i, wire := range lines {
		var own []segment
		for _, line := range wire {
			for j := 1; j < len(line); j++ {
				s := segment{line[j-1], line[j], i}
				own = append(own, s)
				for d := 0.0; d < apart(s.a, s.b); d += 0.5 {
					q := between(s.a, s.b, d/apart(s.a, s.b))
					at := squareOf(q)
					found := false
					for x := at.x - 1; x <= at.x+1; x++ {
						for y := at.y - 1; y <= at.y+1; y++ {
							for _, other := range segments[square{x, y}] {
								found = found || toSegment(q, other.a, other.b) < closest
							}
						}
					}
					if found {
						touching++
					}
				}
			}
		}
		for _, s := range own {
			steps := math.Ceil(4 * apart(s.a, s.b))
			last := square{math.MinInt, 0}
			for k := 0.0; k <= steps; k++ {
				if at := squareOf(between(s.a, s.b, k/max(1, steps))); at != last {
					segments[at] = append(segments[at], s)
					last = at
				}
			}
		}
	}
	return touching
}

func TestTracesDoNotTouch(t *testing.T) {
	t.Parallel()

	for seed := range int64(6) {
		for _, configure := range []func(*Options){
			func(o *Options) { o.Breaches = 3 },
			func(o *Options) { o.Kind, o.Shape = KindNothing, ShapeAuto },
			func(o *Options) { o.Kind, o.Ending, o.Orientation = KindNothing, EndingCut, "flat" },
			func(o *Options) { o.Kind, o.From, o.Orientation = KindFull, FromTop, "flat" },
			func(o *Options) { o.Kind, o.From = KindFull, FromBottomLeft },
			func(o *Options) { o.Kind, o.MaxBundle = KindRift, 6 },
		} {
			p := draw(t, seed, configure)
			lines, err := p.layOut(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			if n := touching(p, lines); n > 0 {
				t.Errorf("seed %d, %s: the traces touch at %d places, with %d wires", seed, p.thing.kind, n, len(p.wires))
			}
		}
	}
}
