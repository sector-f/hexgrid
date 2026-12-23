package console

import (
	"math"
	"math/rand"
)

// arranger divides a board into panels.
type arranger struct {
	o     Options
	board *board
	rng   *rand.Rand
	// root is the whole area to divide. It extends beyond the board by half a gap,
	// so that the outer panels reach the edges of the board.
	root area
	// typical is the size of a panel if all panels had the same size.
	typical float64
	// minRows and minWidth are the smallest size of an area that can hold a panel.
	minRows, minWidth int
	hasMain           bool
	panels            []*panel
	// choose picks the kind of instrument for a row of a rack, whose panels have
	// about the given numbers of rows and cells per row.
	choose func(rows, cells int) kind
}

func newArranger(o Options, b *board, rng *rand.Rand) *arranger {
	a := &arranger{o: o, board: b, rng: rng, minRows: o.Gap + 11, minWidth: 2*o.Gap + 26}
	a.root = area{board: b, top: -b.bottom - (o.Gap+1)/2, bottom: b.bottom + o.Gap/2, left: edge{rim: -1}, right: edge{rim: 1}}
	// An outline can be too narrow at one end.
	for a.root.top < a.root.bottom && a.root.widthAt(a.root.top) < a.minWidth {
		a.root.top++
	}
	for a.root.top < a.root.bottom && a.root.widthAt(a.root.bottom) < a.minWidth {
		a.root.bottom--
	}
	// The seed varies the number of panels a little.
	a.typical = float64(a.root.size()) / float64(o.PanelCount) * a.between(0.75, 1.3)
	return a
}

func (a *arranger) between(low, high float64) float64 { return low + (high-low)*a.rng.Float64() }

func (a *arranger) sign() int { return 1 - 2*a.rng.Intn(2) }

// fits reports whether each area can hold a panel.
func (a *arranger) fits(areas ...area) bool {
	for _, p := range areas {
		if p.rows() < a.minRows || p.narrow() < a.minWidth {
			return false
		}
	}
	return true
}

// add turns p into a panel, which leaves half of a gap on each side.
func (a *arranger) add(p area) *panel {
	p.top += (a.o.Gap + 1) / 2
	p.bottom -= a.o.Gap / 2
	p.left = p.left.moved(a.o.Gap + 1)
	p.right = p.right.moved(-a.o.Gap - 1)
	q := &panel{area: p}
	a.panels = append(a.panels, q)
	return q
}

func (a *arranger) addMain(p area) *panel {
	a.hasMain = true
	q := a.add(p)
	q.main = true
	return q
}

// arrange divides the board as the named arrangement describes. It reports false
// if the board has no room for the arrangement, and it then adds no panels.
func (a *arranger) arrange(name string) bool {
	// Some random proportions leave no room for the smaller panels, so these
	// arrangements get several attempts. An attempt that fails adds no panels.
	attempt := func(try func() bool) bool {
		for range 40 {
			if try() {
				return true
			}
		}
		return false
	}
	switch name {
	case ArrangementHero:
		return attempt(a.hero)
	case ArrangementCore:
		return attempt(a.core)
	case ArrangementCockpit:
		return attempt(a.cockpit)
	case ArrangementRack:
		a.rack()
	default:
		a.split(a.root)
		if !a.hasMain {
			a.promote()
		}
	}
	return true
}

// promote makes the largest panel the main display.
func (a *arranger) promote() {
	largest := a.panels[0]
	for _, p := range a.panels {
		if p.size() > largest.size() {
			largest = p
		}
	}
	largest.main = true
}

// split divides p into panels of random sizes. The first area of a suitable size
// becomes the main display, unless there is one already.
func (a *arranger) split(p area) {
	total, size := float64(a.root.size()), float64(p.size())
	// A main display as wide as the canvas would look like a banner.
	strip := !a.hasMain && p.left.rim != 0 && p.right.rim != 0 && size < 0.5*total
	if !a.hasMain && !strip && size < 0.34*total && size > 0.14*total {
		a.addMain(p)
		return
	}
	if size < 0.43*a.typical || size < 2.4*a.typical && a.rng.Float64() < 0.2 {
		a.add(p)
		return
	}
	height, width := float64(p.rows())*sqrt3/2, float64(p.widthAt((p.top+p.bottom)/2))/2
	sideBySide := strip || width*a.between(0.6, 1.4) > height*1.2
	for range 2 {
		for range 12 {
			f := a.between(0.25, 0.75)
			if size > 0.5*total {
				f = a.between(0.36, 0.64)
			}
			if strip {
				f = a.between(0.62, 0.74)
				if a.rng.Intn(2) == 0 {
					f = 1 - f
				}
			}
			var first, second area
			if sideBySide {
				slope := a.sign()
				// Panels whose sides lean different ways look less like a view from an
				// angle.
				if lean := p.left.slope + p.right.slope; lean != 0 && a.rng.Intn(4) > 0 {
					slope = -1
					if lean < 0 {
						slope = 1
					}
				}
				r := (p.top + p.bottom) / 2
				first, second = p.cutAt(p.leftAt(r)+int(f*float64(p.widthAt(r))), slope)
				if need := p.rows() * 5 / 4; first.narrow() < need || second.narrow() < need {
					continue
				}
			} else {
				first, second = p.cutRow(p.top + int(f*float64(p.rows())))
			}
			if !a.fits(first, second) {
				continue
			}
			if a.rng.Intn(2) == 0 {
				first, second = second, first
			}
			a.split(first)
			a.split(second)
			return
		}
		sideBySide = !sideBySide
	}
	a.add(p)
}

// hero draws one huge display, with small panels on two or three sides of it.
func (a *arranger) hero() bool {
	height := float64(a.root.rows())
	width := a.root.widthAt((a.root.top + a.root.bottom) / 2)
	// The column beside the display leans, so a tall one needs much width. A tall
	// canvas therefore has taller strips above and below the display.
	tallest := 2 * (int(0.36*float64(width)) - a.minWidth)
	strips := []int{0, 0}
	first := a.rng.Intn(2)
	strips[first] = max(a.minRows, int(a.between(0.16, 0.24)*height))
	if excess := a.root.rows() - strips[first] - tallest; excess > 0 {
		strips[1-first] = max(a.minRows, excess)
		if total := strips[0] + strips[1]; total > 2*a.minRows {
			strips[0] = max(a.minRows, min(total-a.minRows, int(a.between(0.3, 0.7)*float64(total))))
			strips[1] = total - strips[0]
		}
	} else if a.rng.Intn(3) == 0 {
		strips[1-first] = max(a.minRows, int(a.between(0.16, 0.2)*height))
	}
	body := a.root
	var rest []area
	if strips[0] > 0 {
		var strip area
		strip, body = body.cutRow(body.top + strips[0])
		rest = append(rest, strip)
	}
	if strips[1] > 0 {
		var strip area
		body, strip = body.cutRow(body.bottom - strips[1])
		rest = append(rest, strip)
	}
	r := (body.top + body.bottom) / 2
	width = body.widthAt(r)
	f := min(a.between(0.7, 0.78), 1-float64(body.rows()/2+a.minWidth+4)/float64(width))
	if f < 0.55 {
		return false
	}
	slope := a.sign()
	var display, column area
	if a.rng.Intn(2) == 0 {
		display, column = body.cutAt(body.leftAt(r)+int(f*float64(width)), slope)
	} else {
		column, display = body.cutAt(body.rightAt(r)-int(f*float64(width)), slope)
	}
	rest = append(rest, column)
	if !a.fits(display) || !a.fits(rest...) {
		return false
	}
	a.addMain(display)
	for _, p := range rest {
		a.split(p)
	}
	return true
}

// core draws a hexagonal display in the middle, with the other panels fitted
// around it.
func (a *arranger) core() bool {
	b := a.board
	radius := int(min(a.between(0.6, 0.74)*float64(b.bottom), float64(b.limit(0)-a.minWidth)/2-1))
	if radius < a.o.Gap+14 {
		return false
	}
	above, rest := a.root.cutRow(-radius)
	middle, below := rest.cutRow(radius)
	upper, lower := middle.cutRow(0)
	upperLeft, lowerLeft, upperRight, lowerRight := upper, lower, upper, lower
	upperLeft.right = edge{x: -2 * radius, slope: -1}
	lowerLeft.right = edge{x: -2 * radius, slope: 1}
	upperRight.left = edge{x: 2 * radius, slope: 1}
	lowerRight.left = edge{x: 2 * radius, slope: -1}
	around := []area{above, below, upperLeft, lowerLeft, upperRight, lowerRight}
	if !a.fits(around...) {
		return false
	}
	display := middle
	display.left = edge{x: -2 * radius, slope: 1, bent: true}
	display.right = edge{x: 2 * radius, slope: -1, bent: true}
	p := a.addMain(display)
	// The display is symmetric even if the gap is odd.
	p.bottom = -p.top
	for _, p := range around {
		a.split(p)
	}
	return true
}

// cockpit stacks bands whose left half is a mirror image of the right half.
func (a *arranger) cockpit() bool {
	rows, b := a.root.rows(), a.board
	count := 2 + a.rng.Intn(2)
	if 4*rows > 3*b.limit(0) {
		count += 2 + a.rng.Intn(2)
	}
	count = max(1, min(count, rows/(2*a.minRows)))
	large := a.rng.Intn(count)
	weights, sum := make([]float64, count), 0.0
	for i := range weights {
		weights[i] = a.between(0.7, 1.1)
		if i == large {
			weights[i] = a.between(1.7, 2.2)
		}
		sum += weights[i]
	}
	type band struct{ left, center area }
	var bands []band
	rest, slope, y := a.root, a.sign(), 0.0
	for i, w := range weights {
		y += w / sum
		row := rest
		if i < count-1 {
			row, rest = rest.cutRow(a.root.top + int(y*float64(rows)))
		}
		half := float64(b.limit((row.top + row.bottom) / 2))
		x := int(a.between(0.22, 0.4) * half)
		if i == large {
			x = int(a.between(0.44, 0.58) * half)
		}
		x = min(x, int(half)-row.rows()/2-a.minWidth-2)
		x = max(x, row.rows()/2+a.minWidth/2+2)
		left, center := row.cutAt(-x, slope)
		center.right = edge{x: -center.left.x, slope: -center.left.slope}
		slope = -slope
		if !a.fits(left, center) {
			return false
		}
		bands = append(bands, band{left, center})
	}
	a.hasMain = true
	for i, band := range bands {
		if i == large {
			a.addMain(band.center)
		} else {
			a.add(band.center)
		}
		from := len(a.panels)
		a.split(band.left)
		for _, p := range a.panels[from:len(a.panels):len(a.panels)] {
			mirrored := &panel{area: p.area, twin: p}
			mirrored.left, mirrored.right = p.right.mirrored(), p.left.mirrored()
			a.panels = append(a.panels, mirrored)
		}
	}
	return true
}

func (e edge) mirrored() edge {
	return edge{x: -e.x, slope: -e.slope, rim: -e.rim}
}

// rack stacks rows of modules. All modules of a row hold the same instrument.
func (a *arranger) rack() {
	// unit is the number of rows of a square panel of the typical size.
	unit := math.Sqrt(a.typical*sqrt3/4) / (sqrt3 / 2)
	rest, slope := a.root, a.sign()
	zigzag := a.rng.Intn(2) == 0
	for number := 1; rest.rows() >= a.minRows; number++ {
		factors := []float64{0.65, 0.65, 0.8, 1.05, 1.35, 1.7}
		height := max(a.minRows, int(unit*factors[a.rng.Intn(len(factors))]))
		if rest.rows()-height < a.minRows {
			height = rest.rows()
		}
		var row area
		row, rest = rest.cutRow(rest.top + height)
		middle := (row.top + row.bottom) / 2
		width := row.widthAt(middle)
		most := max(1, min(width/max(a.minWidth+8, height*9/5), int(math.Ceil(float64(width*height)/a.typical*2))))
		count := 1 + a.rng.Intn(most)
		k := a.choose(height-a.o.Gap, width/count/2-a.o.Gap)
		if k == radar || k == buttons {
			count = max(1, most-a.rng.Intn(2))
		}
		from := row.leftAt(middle)
		for i := range count {
			module := row
			if i < count-1 {
				left, right := row.cutAt(from+(i+1)*width/count, slope)
				if !a.fits(left, right) {
					continue
				}
				module, row = left, right
			}
			p := a.add(module)
			p.row, p.kind = number, k
		}
		if zigzag {
			slope = -slope
		}
	}
}
