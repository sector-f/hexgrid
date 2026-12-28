package void

import (
	"math"
	"reflect"
	"testing"
)

// TestDrainChangesOnlyColors checks that the drain moves no trace and no pad.
func TestDrainChangesOnlyColors(t *testing.T) {
	for _, kind := range []string{KindEclipse, KindRift, KindNothing} {
		plain := draw(t, 4, func(o *Options) { o.Kind = kind })
		drained := draw(t, 4, func(o *Options) { o.Kind, o.Drain = kind, 15 })
		if !reflect.DeepEqual(plain.object, drained.object) {
			t.Errorf("%s: the drain changes the thing in the void", kind)
		}
		if reflect.DeepEqual(plain.circuits, drained.circuits) {
			t.Errorf("%s: the drain changes nothing", kind)
		}
		for _, p := range []*picture{plain, drained} {
			for i := range p.circuits.FreeTraces {
				p.circuits.FreeTraces[i].Color, p.circuits.FreeTraces[i].Stops = "", nil
			}
			for i := range p.circuits.FreeComponents {
				p.circuits.FreeComponents[i].Color = ""
			}
		}
		if !reflect.DeepEqual(plain.circuits, drained.circuits) {
			t.Errorf("%s: the drain changes more than the colors", kind)
		}
	}
}

// TestDrainSparesBreaches checks that the wires that end beside the eclipse have lost their power,
// except for those in the bundles of a breach.
func TestDrainSparesBreaches(t *testing.T) {
	t.Parallel()

	const reach = 30
	dead, spared := 0, 0
	for seed := range int64(6) {
		p := draw(t, seed, func(o *Options) { o.Breaches, o.Drain = 4, reach })
		d := &drain{p: p}
		for _, w := range p.wires {
			end := p.o.position(w.end())
			// Even the traces that hold out the longest fail farther from the void than this.
			if w.breach >= 0 || d.away(end) > 0.3*0.85*0.45*reach-1 {
				continue
			}
			for _, pad := range p.circuits.FreeComponents {
				if apart(pad.Center, end) > 0.5 {
					continue
				}
				if p.breached[w.bundle] {
					spared++
					if want := p.wireColor(pad.Center, w, 1.6); pad.Color != want {
						t.Errorf("a pad of a breach has the color %s, want %s", pad.Color, want)
					}
				} else if pad.Color == p.inks.faded(p.inks.dead, 1.6*deadStrength) {
					dead++
				}
			}
		}
	}
	if dead == 0 || spared == 0 {
		t.Errorf("beside the eclipse, %d pads are dead and %d belong to a breach, want some of both", dead, spared)
	}
}

// TestDrainFromEdge checks that the traces close to their edge have power and that the ones far from
// it have none, even if there is no void.
func TestDrainFromEdge(t *testing.T) {
	t.Parallel()

	for _, from := range []string{FromTop, FromRight, FromBottomLeft} {
		p := draw(t, 2, func(o *Options) {
			o.Kind, o.From, o.Drain, o.DrainFrom, o.DeadColor = KindFull, from, 25, DrainFromEdge, "#00ff00"
		})
		dead := p.inks.faded(p.inks.dead, 1.6*deadStrength)
		near, far := 0, 0
		for _, pad := range p.circuits.FreeComponents {
			switch depth := p.board.flow.depth(pad.Center); {
			case depth < 5 && p.board.flow.toSource(pad.Center) < 5:
				near++
				if pad.Color == dead {
					t.Errorf("%s: a pad close to the edge has no power", from)
				}
			case depth > 60:
				far++
				if pad.Color != dead && p.board.flow.toSource(pad.Center) > 60 {
					// A dead trace can flicker, but it has no more than this.
					if pad.Color == p.inks.blend(1.6, 0) {
						t.Errorf("%s: a pad far from the edge has its full power", from)
					}
				}
			}
		}
		if near == 0 || far == 0 {
			t.Errorf("%s: %d pads are near and %d are far, want some of both", from, near, far)
		}
	}
}

// TestDrainReachesCutOffTraces checks that the parts of a breached bundle that the eclipse has cut off
// lose their power. In this picture, such a bundle comes from the side, so the parts are dead.
func TestDrainReachesCutOffTraces(t *testing.T) {
	t.Parallel()

	p := draw(t, 1, func(o *Options) {
		o.Width, o.Height, o.Orientation, o.Pitch, o.TraceSpacing = 12, 18, "flat", 0.08, 0.016
		o.From, o.Breaches, o.Wander, o.Drain, o.DrainFrom = FromTop, 2, 0.25, 110, DrainFromEdge
		o.Spill = 0
	})
	cutOff := 0
	for _, part := range breakUpAgain(t, p) {
		if !p.breached[part.wire.bundle] || !part.brokenFirst {
			continue
		}
		cutOff++
		if got, want := part.color(part.line[0], 1), p.inks.faded(p.inks.dead, deadStrength); got != want {
			t.Errorf("a part that the eclipse has cut off has the color %s, want %s", got, want)
		}
	}
	if cutOff == 0 {
		t.Error("the eclipse cuts no trace of a breached bundle in two")
	}
}

// TestTracesFromTheSidesFailNearTheVoid checks that these traces have power far from the void and lose
// it near the void if the drain starts there.
func TestTracesFromTheSidesFailNearTheVoid(t *testing.T) {
	t.Parallel()

	p := draw(t, 1, func(o *Options) { o.Kind, o.From, o.Orientation, o.Drain = KindNothing, FromTop, "flat", 12 })
	full, dead := p.inks.blend(1, 0), p.inks.faded(p.inks.dead, deadStrength)
	powered, failed := 0, 0
	for _, part := range breakUpAgain(t, p) {
		if p.board.flow.toSource(p.o.position(part.wire.Start)) <= 0 {
			continue
		}
		if p.thing.distance(part.line[0]) > 30 {
			if got := part.color(part.line[0], 1); got != full {
				t.Errorf("a trace far from the void has the color %s, want %s", got, full)
			}
			powered++
		}
		if part.brokenLast && part.color(part.line[len(part.line)-1], 1) == dead {
			failed++
		}
	}
	if powered == 0 || failed == 0 {
		t.Errorf("%d traces from the sides have power and %d have lost it, want some of both", powered, failed)
	}
}

// TestVoidColorsDeadTraces checks that the light of the void falls on the traces without power around
// it if they have failed on the way from the edge.
func TestVoidColorsDeadTraces(t *testing.T) {
	t.Parallel()

	p := draw(t, 1, func(o *Options) {
		o.Kind, o.From, o.Orientation = KindNothing, FromTop, "flat"
		o.Drain, o.DrainFrom, o.Spill = 1, DrainFromEdge, 7
	})
	dead := p.inks.faded(p.inks.dead, deadStrength)
	broken := 0
	for _, part := range breakUpAgain(t, p) {
		if part.brokenLast {
			broken++
			if part.color(part.line[len(part.line)-1], 1) == dead {
				t.Errorf("the trace that ends at the void at %v is dark", part.line[len(part.line)-1])
			}
		}
	}
	if broken == 0 {
		t.Error("the void breaks no trace")
	}
}

// breakUpAgain returns the parts of the traces of a finished picture.
func breakUpAgain(t *testing.T, p *picture) []part {
	t.Helper()
	lines, err := p.layOut(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	return p.breakUp(lines, stageRand(*p.o.Seed, stageMarks))
}

func TestDistanceAlong(t *testing.T) {
	line := []Point{{X: 0}, {X: 4}, {X: 4, Y: 3}, {X: 9, Y: 3}}
	for _, want := range []float64{0, 1.5, 4, 5.5, 7, 11, 12} {
		if got := distanceAlong(line, placeAt(line, want)); math.Abs(got-want) > 1e-9 {
			t.Errorf("the distance is %g, want %g", got, want)
		}
	}
}
