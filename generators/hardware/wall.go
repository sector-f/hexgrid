package hardware

import (
	"math"
	"math/rand"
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

// newWall chooses the place of the focus.
func newWall(o Options, rng *rand.Rand) wall {
	// unitRadius is the radius of the panels for which the details of the displays were designed.
	const unitRadius = 1.6
	w := wall{apothem: o.PanelSize / 2, radius: o.PanelSize / 2 * toRadius}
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
	// The wall stays symmetrical if the focus moves by half steps.
	w.focus.X = math.Round(0.12*o.Width*x/(w.step.X/2)) * w.step.X / 2
	w.focus.Y = 0.09*o.Height*y - 0.02*o.Height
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

// covers returns the panels that cover parts of the given one, with a small gap around them.
func (w wall) covers(s slot) []convex {
	var covers []convex
	c := w.center(s)
	for row := s.row + 1; float64(row-s.row)*w.step.Y < 2*w.radius; row++ {
		for column := s.column - 1; column <= s.column+1; column++ {
			if o := w.center(slot{row, column}); dist(o, c) < 2*w.radius {
				covers = append(covers, w.panel(o, w.apothem+0.03*w.unit))
			}
		}
	}
	return covers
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
