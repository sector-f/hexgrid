package deco

import (
	"math"
	"math/rand"
	"slices"
)

// metalDesigns are the art deco designs of the panels that are not displays. All sizes in them are
// shares of the distance from the middle of a panel to its sides.
var metalDesigns = []func(m metal){
	// A core and a frame, with a fan of pins on each.
	func(m metal) {
		m.band(0, 0.2)
		m.fan(0.2, 0.42, pointed)
		m.ring(0.45)
		m.band(0.5, 0.6)
		m.fan(0.6, 0.79, pointed)
	},
	// Long pins that rise in steps from a small frame.
	func(m metal) {
		m.band(0, 0.16)
		m.band(0.33, 0.42)
		m.fan(0.42, 0.78, stepped)
	},
	// Frames at equal distances.
	func(m metal) {
		for a := 0.14; a < 0.75; a += 0.12 {
			m.band(a-0.045, a)
		}
	},
	// Pins between two frames.
	func(m metal) {
		m.band(0, 0.12)
		m.band(0.26, 0.34)
		m.fan(0.34, 0.59, pointed)
		m.band(0.62, 0.7)
	},
	// Rays from a core to the frame.
	func(m metal) {
		m.band(0, 0.2)
		m.rays(0.27, 0.72, 5)
		m.ring(0.77)
	},
	// Frames that rise from the lower corner, like a shell.
	func(m metal) {
		for a := 0.18; a < 0.76; a += 0.14 {
			low := m
			low.middle.Y += (0.76 - a) * m.p.wall.apothem * 0.5
			low.band(a-0.05, a)
		}
	},
}

// framesDesign and shellDesign are the indexes of two metal designs that look alike from afar.
const (
	framesDesign = 2
	shellDesign  = 5
)

// separateAlike changes the order of the designs of a wall so that the two that look alike do not
// follow each other when the wall repeats the designs.
func separateAlike(designs []int) {
	frames, shell := slices.Index(designs, framesDesign), slices.Index(designs, shellDesign)
	if frames < 0 || shell < 0 {
		return
	}
	opposite := (frames + len(designs)/2) % len(designs)
	designs[shell], designs[opposite] = designs[opposite], designs[shell]
}

// metalRing is the size of the line inside the frame of a panel that is not a display.
const metalRing = 0.82

// designsPerWall is the number of metal designs in one picture.
const designsPerWall = 4

// metal draws the metal of one panel.
type metal struct {
	pen
	look   look
	middle point
}

func (m metal) ring(a float64) { m.pen.ring(m.look, m.middle, a*m.p.wall.apothem) }

func (m metal) band(from, to float64) {
	m.pen.band(m.look, m.middle, from*m.p.wall.apothem, to*m.p.wall.apothem)
}

// pointed makes the pins in the middle of a fan the longest ones.
func pointed(pin, pins int) float64 {
	return 1 - 0.7*math.Abs(2*float64(pin)/float64(max(1, pins-1))-1)
}

// stepped makes the pins of a fan longer in groups of four.
func stepped(pin, _ int) float64 { return 0.35 + 0.65*float64(pin%4)/3 }

// fan draws pins on the upper sides of a hexagon. length returns the length of a pin as a share of
// the longest one.
func (m metal) fan(from, to float64, length func(pin, pins int) float64) {
	h, u := m.p.wall.apothem, m.p.wall.unit
	gap := max(0.058*u, 2*m.p.o.TraceSpacing)
	pins := int((from*h*toRadius-0.04*u)/gap) + 1
	for i := range 6 {
		n := direction(m.p.wall.turn + float64(i)*sixth)
		if n.Y > 1e-9 {
			continue
		}
		for pin := range pins {
			aside := mul(across(n), (float64(pin)-float64(pins-1)/2)*gap)
			end := from + (to-from)*length(pin, pins)
			m.pin(add(add(m.middle, mul(n, from*h)), aside), add(add(m.middle, mul(n, end*h)), aside))
		}
	}
}

// rays draws lines that point away from the middle, with the given number between two corners.
func (m metal) rays(from, to float64, count int) {
	h := m.p.wall.apothem
	for i := range 6 * count {
		angle := math.Mod(float64(i)/float64(count), 1)*sixth - sixth/2
		n := direction(m.p.wall.turn + float64(i/count)*sixth + angle)
		end := to
		if i%2 == 1 {
			end = from + 0.7*(to-from)
		}
		m.pin(add(m.middle, mul(n, from*h/math.Cos(angle))), add(m.middle, mul(n, end*h/math.Cos(angle))))
	}
}

// pin draws a line with a dot at its end if all of it is visible.
func (m metal) pin(from, to point) {
	size := 0.02 * m.p.wall.unit
	if m.shows(from, 0) && m.shows(to, size) {
		m.path(m.look, from, to)
		m.dot(m.look, to, size)
	}
}

// drawMetal draws a panel that is not a display.
func (p *picture) drawMetal(panel *panel, rng *rand.Rand) {
	m := metal{pen: p.pen(&p.metal, panel.slot, 1), look: p.metalLook(panel), middle: p.wall.center(panel.slot)}
	m.band(0.88, 1)
	m.ring(metalRing)
	metalDesigns[p.design(panel.slot, rng)](m)
}

// metalPatterns lists the patterns that MetalPatternAuto chooses from.
var metalPatterns = []string{
	MetalPatternRandom, MetalPatternUniform, MetalPatternRows, MetalPatternColumns, MetalPatternChevrons, MetalPatternRings,
}

// design returns the index of the metal design of a panel.
func (p *picture) design(s slot, rng *rand.Rand) int {
	count := len(p.designs)
	if p.pattern == MetalPatternRandom {
		return p.designs[rng.Intn(count)]
	}
	// The remainder of a negative number is negative.
	return p.designs[(p.wall.group(p.pattern, s)%count+count)%count]
}
