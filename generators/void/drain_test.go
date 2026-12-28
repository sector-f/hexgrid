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
	const reach = 30
	p := draw(t, 1, func(o *Options) { o.Breaches, o.Drain = 2, reach })
	d := &drain{p: p}
	dead, spared := 0, 0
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
			} else if pad.Color == p.inks.blend(1.6*deadStrength, 0) {
				dead++
			}
		}
	}
	if dead == 0 || spared == 0 {
		t.Errorf("beside the eclipse, %d pads are dead and %d belong to a breach, want some of both", dead, spared)
	}
}

func TestDistanceAlong(t *testing.T) {
	line := []Point{{X: 0}, {X: 4}, {X: 4, Y: 3}, {X: 9, Y: 3}}
	for _, want := range []float64{0, 1.5, 4, 5.5, 7, 11, 12} {
		if got := distanceAlong(line, placeAt(line, want)); math.Abs(got-want) > 1e-9 {
			t.Errorf("the distance is %g, want %g", got, want)
		}
	}
}
