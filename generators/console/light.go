package console

import (
	"fmt"
	"math/rand"
)

// lightStream selects the random numbers for the light of the panels. It lies far
// beyond the numbers that the panels use, so that the light does not affect the
// design.
const lightStream = 1 << 20

// Light holds how bright the parts of a console are. Each value is from 0, for a
// part that gives off no light, to 1, for a part that is fully lit. The panels
// themselves also differ in brightness, which the seed chooses.
type Light struct {
	// Lamps is the brightness of the solid hexagons of the instruments and of the
	// labels, and of the text of the labels. The lamps also differ in brightness,
	// which the seed chooses.
	Lamps float64
	// Connectors is the brightness of the solid hexagons where the ribbons between
	// the panels meet their edges.
	Connectors float64
	// Panels is the brightness of the tiles behind the instruments. It has an
	// effect only if BackgroundTiles is BackgroundTilesShield or
	// BackgroundTilesHolo, because the other tiles give off no light.
	Panels float64
	// Edges is the brightness of the edges of the panels.
	Edges float64
	// Lines is the brightness of the lines of the instruments, of the lamps that
	// are off, and of the ribbons.
	Lines float64
	// Unpowered is the brightness of every part of the panels without power. These
	// parts have a dim color, so even at 1 they are darker than the others.
	Unpowered float64
}

// DefaultLight returns the default brightness of the parts of a console.
func DefaultLight() Light {
	return Light{Lamps: 1, Connectors: 1, Panels: 0.6, Edges: 1, Lines: 0.85, Unpowered: 0.4}
}

// normalize checks l, and it replaces the default light with the zero Light.
func (l Light) normalize() (Light, error) {
	for _, item := range []struct {
		name  string
		value float64
	}{
		{"lamp", l.Lamps},
		{"connector", l.Connectors},
		{"panel", l.Panels},
		{"edge", l.Edges},
		{"line", l.Lines},
		{"unpowered", l.Unpowered},
	} {
		// The negated comparison also rejects NaN.
		if !(0 <= item.value && item.value <= 1) {
			return l, fmt.Errorf("%s light must be between 0 and 1", item.name)
		}
	}
	if l == DefaultLight() {
		return Light{}, nil
	}
	return l, nil
}

// orDefault returns l, or the default light if l is the zero Light.
func (l Light) orDefault() Light {
	if l == (Light{}) {
		return DefaultLight()
	}
	return l
}

// of returns how bright a part of p is. part is its brightness in a panel that is
// fully lit.
func (l Light) of(p *panel, part float64) float64 {
	if p.unpowered {
		return l.Unpowered
	}
	return part * p.light
}

const (
	// wornLight is the brightness of a lamp that is about to fail.
	wornLight = 0.35
	// wornShare is the share of the lamps that are about to fail.
	wornShare = 0.05
)

const (
	// panelsPerFailure is the number of panels with power for each panel that is
	// failing.
	panelsPerFailure = 8
	// minHealthyLight is the brightness of the darkest panel that is not failing.
	minHealthyLight = 0.6
)

// lightPanels sets how bright the lamps of each panel are, from 0 to 1. The main
// display is the brightest. The others vary, but a panel is as bright as the one
// that mirrors it.
// A few panels are failing, far from each other. None of them is in a corner of
// the console, where a dark panel would look like a fault of the picture instead.
func lightPanels(panels []*panel, rng *rand.Rand) {
	top, bottom := panels[0].top, panels[0].bottom
	for _, p := range panels {
		top, bottom = min(top, p.top), max(bottom, p.bottom)
	}
	var candidates []*panel
	powered := 0
	for _, p := range panels {
		// Every panel uses a number, so that a change to the power of one panel
		// does not change the others.
		p.light = minHealthyLight + (1-minHealthyLight)*rng.Float64()
		if p.unpowered {
			continue
		}
		powered++
		inCorner := (p.top == top || p.bottom == bottom) && (p.left.rim != 0 || p.right.rim != 0)
		if !p.main && !inCorner {
			candidates = append(candidates, p)
		}
	}
	for _, p := range panels {
		switch {
		case p.unpowered:
			p.light = 0
		case p.main:
			p.light = 1
		case p.twin != nil:
			p.light = p.twin.light
		}
	}

	var failing []*panel
	for len(failing) < powered/panelsPerFailure && len(failing) < len(candidates) {
		next := candidates[rng.Intn(len(candidates))]
		if len(failing) > 0 {
			// distance is the number of steps to the closest failing panel.
			distance := func(p *panel) int {
				closest := p.middle().DistanceTo(failing[0].middle())
				for _, q := range failing[1:] {
					closest = min(closest, p.middle().DistanceTo(q.middle()))
				}
				return closest
			}
			for _, p := range candidates {
				if distance(p) > distance(next) {
					next = p
				}
			}
		}
		next.light = 0.3 + 0.12*rng.Float64()
		failing = append(failing, next)
	}
}

// mark returns how bright a component of the instrument of p is. The filled
// components are the lamps.
func (l Light) mark(p *panel, m mark, rng *rand.Rand) float64 {
	if m.style != filled {
		return l.of(p, l.Lines)
	}
	// Two lamps are never equally bright.
	light := 1 - 0.2*rng.Float64()
	if rng.Float64() < wornShare {
		light = wornLight
	}
	return l.of(p, l.Lamps*light)
}
