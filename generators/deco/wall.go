package deco

import (
	"math"
	"math/rand"
	"slices"
)

// wall is the arrangement of the panels. Each row of panels covers the lower part of the one above
// it.
type wall struct {
	// apothem and radius are the distances from the middle of a panel to its sides and to its
	// corners.
	apothem, radius float64
	// unit is the size of the details of the displays. It is 1 for panels of the default size.
	unit float64
	// turn is the angle of one side of the panels.
	turn float64
	// step is the distance between two panels of a row and between two rows. Every other row is
	// moved by half a step.
	step point
	// middle is the middle of the visible part of a panel, measured from the middle of the panel.
	middle point
	// focus is the middle of the visible part of the panel in row 0 and column 0.
	focus point
}

// slot is the row and the column of a panel.
type slot struct{ row, column int }

// halfColumn returns how many half steps a panel is to the right of the focus. Every other row is moved
// by half a step.
func (s slot) halfColumn() int { return 2*s.column + s.row&1 }

const (
	// panelSize is the distance between two opposite sides of a panel, in inches.
	panelSize = 2.8
	// PanelArea is the area of the visible part of a panel, in square inches. The Scale of the
	// canvas enlarges it.
	PanelArea = panelSize * panelSize * 0.4330127018922193
	// unitRadius is the radius of the panels for which the details of the displays were designed.
	unitRadius = 1.6
)

// positions holds the directions from the center of the canvas to the places where the focus can be.
var positions = map[string]point{
	PositionCenter:      {},
	PositionTop:         {Y: -1},
	PositionBottom:      {Y: 1},
	PositionLeft:        {X: -1},
	PositionRight:       {X: 1},
	PositionTopLeft:     {X: -1, Y: -1},
	PositionTopRight:    {X: 1, Y: -1},
	PositionBottomLeft:  {X: -1, Y: 1},
	PositionBottomRight: {X: 1, Y: 1},
}

// newWall chooses the place of the focus. canvas is the area that the design fills.
func newWall(o Options, canvas convex, rng *rand.Rand) wall {
	w := wall{apothem: panelSize / 2, radius: panelSize / 2 * toRadius}
	w.unit = w.radius / unitRadius
	if o.Orientation == "flat" {
		w.turn = sixth / 2
		w.step = point{X: 3 * w.radius, Y: w.apothem / 2}
		w.middle = point{Y: -0.52 * w.apothem}
	} else {
		w.step = point{X: 2 * w.apothem, Y: 0.75 * w.radius}
		w.middle = point{Y: -0.29 * w.radius}
	}
	x, y := 2*rng.Float64()-1, 2*rng.Float64()-1
	x, y = 0.12*x, 0.09*y-0.02
	if direction, ok := positions[o.Position]; ok {
		const aside = 0.28 // of the size of the canvas
		x, y = aside*direction.X, aside*direction.Y
	}
	// The panel at the focus must fit on the canvas.
	room := max(0, o.Height/2-0.7*w.radius)
	w.focus.Y = min(room, max(-room, y*o.Height))
	// The wall stays symmetrical if the focus moves by half steps.
	half := w.step.X / 2
	steps := math.Round(x * o.Width / half)
	for steps != 0 && canvas.distance(point{X: steps * half, Y: w.focus.Y}) > -w.apothem {
		steps -= math.Copysign(1, steps)
	}
	w.focus.X = steps * half
	return w
}

// center returns the middle of a panel.
func (w wall) center(s slot) point {
	column := float64(s.column)
	if s.row&1 == 1 {
		column += 0.5
	}
	return point{
		X: w.focus.X - w.middle.X + column*w.step.X,
		Y: w.focus.Y - w.middle.Y + float64(s.row)*w.step.Y,
	}
}

// group returns the number of the row, the column, the chevron, or the ring that a panel belongs to.
// Neighboring groups have consecutive numbers, and the panel at the focus is in group 0.
func (w wall) group(pattern string, s slot) int {
	column := s.halfColumn()
	switch pattern {
	case MetalPatternRows:
		return s.row
	case MetalPatternColumns:
		return column
	case MetalPatternChevrons:
		return (s.row - max(column, -column)) / 2
	case MetalPatternRings:
		return w.ring(s)
	}
	return 0
}

// ring returns the number of the ring around the focus that a panel belongs to. Each ring is a closed
// loop of panels that touch each other. It is a diamond, or a hexagon if the panels have flat tops.
func (w wall) ring(s slot) int {
	column, row := s.halfColumn(), s.row
	column, row = max(column, -column), max(row, -row)
	// Diagonal neighbors always touch, so the loops can follow the diagonals.
	ring := (column + row) / 2
	if w.turn != 0 {
		// Panels with flat tops also touch the ones above and below them, so a loop can have
		// vertical sides.
		ring = max(ring, column)
	}
	return ring
}

// slots returns the panels that can be visible on a canvas, from top to bottom.
func (w wall) slots(width, height float64) []slot {
	origin := w.center(slot{})
	low := int(math.Floor((-height/2 - w.radius - origin.Y) / w.step.Y))
	high := int(math.Ceil((height/2 + w.radius - origin.Y) / w.step.Y))
	left := int(math.Floor((-width/2-w.radius-origin.X)/w.step.X)) - 1
	right := int(math.Ceil((width/2 + w.radius - origin.X) / w.step.X))
	var slots []slot
	for row := low; row <= high; row++ {
		for column := left; column <= right; column++ {
			if c := w.center(slot{row, column}); math.Abs(c.X) < width/2+w.radius {
				slots = append(slots, slot{row, column})
			}
		}
	}
	return slots
}

// at returns the panel that is visible at a place.
func (w wall) at(p point) slot {
	origin := w.center(slot{})
	// The lowest row that reaches the place covers the others.
	row := int(math.Floor((p.Y - origin.Y + w.radius) / w.step.Y))
	for ; ; row-- {
		shift := 0.0
		if row&1 == 1 {
			shift = 0.5
		}
		s := slot{row, int(math.Round((p.X-origin.X)/w.step.X - shift))}
		if w.panel(w.center(s), w.apothem).distance(p) <= 0 {
			return s
		}
	}
}

// coverGap is the width of the gap around a panel that covers others, as a multiple of w.unit.
const coverGap = 0.03

// covers returns the panels that cover parts of the given one, with a small gap around them.
func (w wall) covers(s slot) []convex {
	var covers []convex
	for _, middle := range w.inFront(s) {
		covers = append(covers, w.panel(middle, w.apothem+coverGap*w.unit))
	}
	return covers
}

// visible returns the share of the screen of a panel that is on the canvas, from 0 to 1. The parts that
// other panels cover do not count.
func (w wall) visible(s slot, canvas convex) float64 {
	const steps = 60
	c, covers := w.center(s), w.covers(s)
	if canvas.distance(c) <= -w.radius {
		return 1
	}
	window := w.panel(c, glass*w.apothem)
	total, inside := 0, 0
	for i := range steps {
		for j := range steps {
			at := add(c, point{X: w.radius * (2*(float64(i)+0.5)/steps - 1), Y: w.radius * (2*(float64(j)+0.5)/steps - 1)})
			if window.distance(at) > 0 || slices.ContainsFunc(covers, func(cover convex) bool { return cover.distance(at) < 0 }) {
				continue
			}
			total++
			if canvas.distance(at) <= 0 {
				inside++
			}
		}
	}
	return float64(inside) / float64(total)
}

// inFront returns the middles of the panels that cover parts of the given one.
func (w wall) inFront(s slot) []point {
	var middles []point
	c := w.center(s)
	for row := s.row + 1; float64(row-s.row)*w.step.Y < 2*w.radius; row++ {
		for column := s.column - 1; column <= s.column+1; column++ {
			if o := w.center(slot{row, column}); dist(o, c) < 2*w.radius {
				middles = append(middles, o)
			}
		}
	}
	return middles
}

// panel returns a hexagon that is turned like the panels.
func (w wall) panel(middle point, apothem float64) convex { return hexagonAt(middle, apothem, w.turn) }

// corners returns the closed outline of a hexagon that is turned like the panels.
func (w wall) corners(middle point, apothem float64) []point {
	points := make([]point, 7)
	for i := range points {
		points[i] = add(middle, mul(direction(w.turn+(float64(i%6)+0.5)*sixth), apothem*toRadius))
	}
	return points
}
