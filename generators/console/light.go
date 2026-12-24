package console

import (
	"math/rand"
)

// lightStream selects the random numbers for the light of the panels. It lies far
// beyond the numbers that the panels use, so that the light does not affect the
// design.
const lightStream = 1 << 20

// These constants are how bright the parts of a panel are, relative to the panel.
const (
	lampLight  = 1.0
	plugLight  = 0.85
	lineLight  = 0.7
	frameLight = 0.6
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

// lightPanels sets how bright each panel is, from 0 to 1. The main display is the
// brightest. The others vary, but a panel is as bright as the one that mirrors it.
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

// partLight returns how bright a component of the instrument of p is. The filled
// components are the lamps.
func (p *panel) partLight(m mark, rng *rand.Rand) float64 {
	if m.style != filled {
		return lineLight * p.light
	}
	// Two lamps are never equally bright.
	light := lampLight - 0.2*rng.Float64()
	if rng.Float64() < wornShare {
		light = wornLight
	}
	return light * p.light
}
