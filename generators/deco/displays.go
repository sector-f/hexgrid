package deco

import (
	"math"
	"math/rand"
	"slices"
)

// display draws what one lit panel shows. The coordinates of its methods are measured from the
// middle of the visible part of the panel, in units of the wall.
type display struct {
	pen
	rng    *rand.Rand
	color  string
	middle point
	unit   float64
}

// displayKinds are the displays that a lit panel can have.
var displayKinds = []func(d display){
	display.text, display.memory, display.characters, display.spectrum,
	display.network, display.radar, display.waves, display.meters,
}

// bright, dim, and faint are the looks of the parts of a display.
func (d display) bright() look { return look{color: d.color, light: 0.9} }
func (d display) dim() look    { return look{color: d.p.shade(d.color, 0.7), light: 0.45} }
func (d display) faint() look  { return look{color: d.p.shade(d.color, 0.55), light: 0.3} }

func (d display) place(x, y float64) point { return add(d.middle, mul(point{X: x, Y: y}, d.unit)) }

func (d display) line(k look, x1, y1, x2, y2 float64) {
	d.path(k, d.place(x1, y1), d.place(x2, y2))
}

// text shows lines of words.
func (d display) text() {
	for row := -8; row <= 8; row++ {
		y := 0.1 * float64(row)
		for x := -1.6; x < 1.5; {
			width := 0.05 + 0.28*d.rng.Float64()
			k := d.bright()
			if d.rng.Float64() < 0.35 {
				k = d.dim()
			}
			if d.rng.Float64() < 0.8 && d.shows(d.place(x, y), 0.05*d.unit) && d.shows(d.place(x+width, y), 0.05*d.unit) {
				d.line(k.wide(0.03*d.unit), x, y, x+width, y)
			}
			x += width + 0.075
		}
	}
}

// memory shows cells, some of which are in use.
func (d display) memory() {
	used := 0.25 + 0.3*d.rng.Float64()
	for row := -14; row <= 14; row++ {
		for column := -14; column <= 14; column++ {
			k := d.dim()
			if d.rng.Float64() < used {
				k = d.bright()
			}
			d.dot(k, d.place(0.105*(float64(column)+0.5*float64(row&1)), 0.091*float64(row)), 0.036*d.unit)
		}
	}
}

// characters shows unreadable characters that consist of dots.
func (d display) characters() {
	for row := -3; row <= 3; row++ {
		for column := -5; column <= 5; column++ {
			x, y := 0.28*float64(column), 0.36*float64(row)
			dots := glyph(d.rng)
			fits := true
			for _, at := range dots {
				fits = fits && d.shows(d.place(x+0.068*at.X, y+0.068*at.Y), 0.03*d.unit)
			}
			if fits {
				for _, at := range dots {
					d.dot(d.bright(), d.place(x+0.068*at.X, y+0.068*at.Y), 0.03*d.unit)
				}
			}
		}
	}
}

// glyph returns the dots of a character, which has three columns and four rows. The distance between
// two dots is 1.
func glyph(rng *rand.Rand) []point {
	var dots []point
	for column := range 3 {
		for row := range 4 {
			if rng.Float64() < 0.62 {
				dots = append(dots, point{X: float64(column) - 1, Y: float64(row) - 1.5})
			}
		}
	}
	return dots
}

// spectrum shows bars that grow from a line in the middle.
func (d display) spectrum() {
	phase, spread := 6*d.rng.Float64(), 10+5*d.rng.Float64()
	for bar := -26; bar <= 26; bar++ {
		wave := 0.5 + 0.5*math.Abs(math.Sin(0.4*float64(bar)+phase))
		height := 0.06 + 0.5*d.rng.Float64()*wave*math.Exp(-math.Pow(float64(bar)/spread, 2))
		x := 0.052 * float64(bar)
		d.line(d.bright().wide(0.022*d.unit), x, -height, x, height)
	}
}

// network shows hexagons that are connected by double traces.
func (d display) network() {
	const gap, size = 0.36, 0.085 // the distance between two hexagons, and that to their sides
	var nodes []point
	for row := -2; row <= 2; row++ {
		for column := -4; column <= 4; column++ {
			at := d.place(gap*(float64(column)+0.5*float64(row&1)), gap*0.866*float64(row))
			if d.shows(at, 0.13*d.unit) && d.rng.Float64() < 0.85 {
				nodes = append(nodes, at)
			}
		}
	}
	connected := make([]bool, len(nodes))
	for i, a := range nodes {
		for j, b := range nodes[:i] {
			if dist(a, b) > 1.05*gap*d.unit || d.rng.Float64() > 0.62 {
				continue
			}
			connected[i], connected[j] = true, true
			along := mul(sub(b, a), 1/dist(a, b))
			for _, aside := range []float64{-0.022, 0.022} {
				shift := mul(across(along), aside*d.unit)
				d.path(d.dim(), add(add(a, mul(along, size*d.unit)), shift), add(sub(b, mul(along, size*d.unit)), shift))
			}
		}
	}
	for i, at := range nodes {
		if !connected[i] {
			continue
		}
		d.ring(d.bright(), at, size*d.unit)
		if d.rng.Float64() < 0.5 {
			d.dot(look{color: d.p.hot(d.color, 0.5), light: 1}, at, 0.05*d.unit)
		}
	}
}

// radar shows rings, a beam, and the things that the beam has found.
func (d display) radar() {
	for a := 0.18; a < 1.5; a += 0.18 {
		d.ring(d.dim(), d.middle, a*d.unit)
	}
	for i := range 6 {
		n := direction(d.p.wall.turn + float64(i)*sixth)
		d.line(d.dim(), 0, 0, 2*n.X, 2*n.Y)
	}
	beam := 2 * math.Pi * d.rng.Float64()
	const lines = 14
	for i := range lines {
		n, fade := direction(beam+0.045*float64(i)), float64(i)/lines
		d.line(look{color: d.p.shade(d.color, 1-0.7*fade), light: 0.92 - 0.8*fade}, 0, 0, 2*n.X, 2*n.Y)
	}
	var found []point
	for range 5 + d.rng.Intn(4) {
		n, far := direction(2*math.Pi*d.rng.Float64()), 0.25+0.7*d.rng.Float64()
		at := d.place(far*n.X, 0.6*far*n.Y)
		if !slices.ContainsFunc(found, func(other point) bool { return dist(at, other) < 0.13*d.unit }) {
			found = append(found, at)
			d.dot(look{color: d.p.hot(d.color, 0.85), light: 1}, at, 0.045*d.unit)
		}
	}
}

// waves shows three curves on a grid.
func (d display) waves() {
	for i := -6; i <= 6; i++ {
		d.line(d.faint(), -2, 0.17*float64(i), 2, 0.17*float64(i))
	}
	for i := -9; i <= 9; i++ {
		d.line(d.faint(), 0.17*float64(i), -2, 0.17*float64(i), 2)
	}
	phase, speed := 2*math.Pi*d.rng.Float64(), 3.4+2*d.rng.Float64()
	for wave := 2; wave >= 0; wave-- {
		k := d.dim()
		if wave == 0 {
			k = d.bright()
		}
		var points []point
		for x := -1.6; x <= 1.6; x += 0.04 {
			height := (0.36 - 0.09*float64(wave)) * math.Exp(-0.7*x*x)
			points = append(points, d.place(x, height*math.Sin(speed*x+phase+0.5*float64(wave))))
		}
		d.path(k.wide((0.018-0.004*float64(wave))*d.unit), points...)
	}
}

// meters shows rows of marks that are lit up to a level.
func (d display) meters() {
	const marks = 40
	for row := -6; row <= 6; row++ {
		y, level := 0.15*float64(row), 0.2+0.7*d.rng.Float64()
		for mark := range marks + 1 {
			k := d.faint()
			if float64(mark)/marks < level {
				k = d.bright()
			}
			x := 0.075 * (float64(mark) - marks/2)
			if d.shows(d.place(x, y), 0.055*d.unit) {
				d.line(k.wide(0.032*d.unit), x, y-0.036, x, y+0.036)
			}
		}
	}
}

// drawFrame draws the thin frame of a lit panel.
func (p *picture) drawFrame(panel *panel, color string) {
	frame, middle := p.pen(&p.metal, panel.slot, 1), p.wall.center(panel.slot)
	frame.band(p.metalLook(panel), middle, 0.93*p.wall.apothem, p.wall.apothem)
	p.pen(&p.displays, panel.slot, 1).ring(look{color: color, light: 0.9}, middle, border*p.wall.apothem)
}

// These are sizes as shares of the size of a panel.
const (
	glass  = 0.905 // the screen of a display, which includes the line around it
	border = 0.88  // the line around a display
	screen = 0.835 // the display
)

// chooseDisplay chooses the color of a display and a kind that is not among those of its neighbors, if
// there is one left.
func (p *picture) chooseDisplay(panel *panel, taken []int, rng *rand.Rand) {
	// The first two colors are more frequent than the others.
	panel.color = p.colors[[]int{0, 0, 1, 1, 2, 3}[rng.Intn(6)]]
	var kinds []int
	for kind := range displayKinds {
		if !slices.Contains(taken, kind) {
			kinds = append(kinds, kind)
		}
	}
	panel.kind = rng.Intn(len(displayKinds))
	if len(kinds) > 0 {
		panel.kind = kinds[rng.Intn(len(kinds))]
	}
}

// drawDisplay draws the display that chooseDisplay chose.
func (p *picture) drawDisplay(panel *panel, rng *rand.Rand) {
	p.drawFrame(panel, panel.color)
	displayKinds[panel.kind](display{
		pen: p.pen(&p.displays, panel.slot, screen), rng: rng, color: panel.color,
		middle: add(p.wall.center(panel.slot), p.wall.middle), unit: p.wall.unit,
	})
}

// drawPart draws a lit panel that shows its part of the image.
func (p *picture) drawPart(panel *panel) {
	panel.color = p.colors[1]
	p.drawFrame(panel, p.shade(p.colors[1], 0.6))
	pen, middle := p.pen(&p.displays, panel.slot, screen), p.wall.center(panel.slot)
	for _, line := range p.image.lines {
		pen.path(line.look, line.points...)
	}
	for _, d := range p.image.dots {
		if dist(d.at, middle) < p.wall.radius {
			pen.dot(d.look, d.at, d.size)
		}
	}
}
