package void

import (
	"cmp"
	"math"
	"math/rand"
	"slices"

	"github.com/sector-f/hexgrid/geometry"
)

// thing is what the traces surround.
type thing struct {
	kind, shape string
	// walls are the polygons that the traces do not enter, and lines are further obstacles.
	walls, lines [][]Point
	// moat is the smallest number of steps between the thing and a trace.
	moat int
	// bordered puts a row of pads along the edge of the empty area.
	bordered bool
	// corners holds the corners of that row, or of the area itself if the traces start there. The index
	// is the cell beside the corner, where its trace ends or starts.
	corners map[int]Point
	// overlaid lays out the board as if there were no thing. The thing then breaks the traces that
	// it touches.
	overlaid bool
	// padded reports whether the traces that the thing breaks end at pads.
	padded bool
	// emits reports whether the traces start at the thing instead of ending around it.
	emits   bool
	eclipse *eclipse
	strands []strand
}

// strand is a line that belongs to the thing.
type strand struct {
	points []Point
	color  ink
	// strength is how much the color stands out from the background, or 0 for the color itself.
	strength float64
	// cools makes the line weaker toward its ends.
	cools bool
	// padStart and padEnd report whether the line has a pad at its ends, and pad is their radius.
	padStart, padEnd bool
	pad              float64
}

// kept returns the number of steps around the thing that the board leaves free.
func (t *thing) kept() int {
	if t.overlaid {
		return 0
	}
	return t.moat
}

// gap returns the distance from the thing to the closest trace.
func (t *thing) gap() float64 { return math.Sqrt(3) / 2 * float64(t.moat) }

// edge returns the distance from the thing to the row of pads around it, or 0 if there is no row. The
// closest cells are one step away from the thing, so with a moat of one step, the row is right at the
// edge of the shape.
func (t *thing) edge() float64 {
	if !t.bordered {
		return 0
	}
	return math.Sqrt(3) / 2 * float64(t.moat-1)
}

// isCorner reports whether the pad of a cell stands at a corner of the row around the empty area.
func (t *thing) isCorner(cell int) bool {
	_, ok := t.corners[cell]
	return ok
}

// lineRoom is the room beside the lines of the thing that no trace can enter.
const lineRoom = 1.2

// covers reports whether the thing occupies a place.
func (t *thing) covers(p Point) bool {
	return slices.ContainsFunc(t.walls, func(w []Point) bool { return geometry.PointInPolygon(p, w) }) ||
		slices.ContainsFunc(t.lines, func(l []Point) bool { return toLine(p, l) < lineRoom })
}

// distance returns the distance from a place to the thing. It is infinite if there is none.
func (t *thing) distance(p Point) float64 {
	if t.eclipse != nil {
		return math.Abs(apart(p, t.eclipse.center) - t.eclipse.radius)
	}
	closest := math.Inf(1)
	for _, w := range t.walls {
		closest = min(closest, toLine(p, closed(w)))
	}
	for _, l := range t.lines {
		closest = min(closest, toLine(p, l))
	}
	return closest
}

// away returns how much farther from the thing a place is than the closest traces.
func (t *thing) away(p Point) float64 {
	if t.emits && t.covers(p) {
		return 0
	}
	return max(0, t.distance(p)-t.gap())
}

// attach moves the start of a line that comes from inside the thing to one of the thing's own lines, and
// it reports whether there is one. If touch is true, an eclipse closes a gap in a ring there.
func (t *thing) attach(line []Point, touch bool) (attached []Point, ok bool) {
	if !t.covers(line[0]) && !touch {
		return nil, false
	}
	switch {
	case t.eclipse != nil:
		return t.eclipse.attach(line, touch), true
	case len(t.lines) == 0:
		return line, true
	}
	// The first line of a rift in the way back from the second corner is the outermost one.
	const farthest = 4
	back := times(sub(line[0], line[1]), 1/apart(line[0], line[1]))
	from, closest := line[1], apart(line[0], line[1])+farthest
	for _, l := range t.lines {
		for i := 1; i < len(l); i++ {
			if distance, ok := meets(from, back, l[i-1], l[i]); ok {
				closest, attached = min(closest, distance), line
			}
		}
	}
	if attached == nil || closest == apart(line[0], line[1])+farthest {
		return nil, false
	}
	return append([]Point{add(from, times(back, closest))}, line[1:]...), true
}

// brightness is that of the light that the thing sheds on a place, from 0 to 1.
func (t *thing) brightness(p Point) float64 {
	if t.eclipse != nil {
		return t.eclipse.brightness(p)
	}
	return 1
}

// newThing chooses the kind, the place, and the size of the thing. Every choice uses its random
// numbers, even if an option replaces the result, so that the option changes nothing else.
func (p *picture) newThing(rng *rand.Rand) *thing {
	o := p.o
	kind := []string{KindEclipse, KindRift, KindNothing}[rng.Intn(3)]
	if o.Kind != KindAuto {
		kind = o.Kind
	}
	shape := []string{ShapeRectangle, ShapeSquare, ShapeCircle, ShapeHexagon, ShapeTriangle}[rng.Intn(5)]
	if o.Shape != ShapeAuto {
		shape = o.Shape
	}
	short := 2 * o.Outline().CenterRadius(o.Width, o.Height) / o.Pitch
	size := o.Size * short * (0.9 + 0.2*rng.Float64())
	place := p.place(rng)
	seed := rng.Int63()
	rng = rand.New(rand.NewSource(seed))

	var t *thing
	cut := false
	switch kind {
	case KindFull:
		return &thing{kind: kind}
	case KindRift:
		// A rift is long, so it moves less than the others.
		t = p.newRift(times(place, 0.35), 0.43*size, rng)
	case KindNothing:
		polygon := p.polygon(shape, size)
		t = &thing{walls: [][]Point{polygon}, moat: 1, bordered: true, shape: shape}
		cut = o.Ending == EndingCut
		center := p.fit(place, polygon, 6)
		for i := range polygon {
			polygon[i] = add(polygon[i], center)
		}
	default:
		// A smaller disc has no room for the rings.
		radius := max(4, size/2)
		t = &thing{moat: max(3, int(math.Round(0.32*radius)))}
		center := p.fit(place, arc(Point{}, radius, 0, 2*math.Pi), float64(t.moat)+4)
		t.eclipse = p.newEclipse(center, radius, rng)
		breaches := o.Breaches
		if o.From == FromVoid {
			breaches = 0
		}
		t.eclipse.open(p.board, breaches, rng)
		t.walls = [][]Point{t.eclipse.disc()}
	}
	t.kind = kind
	t.moat = cmp.Or(o.Moat, t.moat)
	overlaid := cut || p.board.flow.directed()
	if overlaid && kind == KindNothing {
		// The traces end at the edge of the shape.
		t.moat = 0
	}
	if overlaid {
		t.overlaid, t.bordered = true, false
	}
	t.padded = !cut
	if o.From == FromVoid {
		t.emits, t.overlaid, t.bordered, t.moat = true, false, false, 1
		t.padded = t.padded && kind == KindNothing
	}
	return t
}

// place returns about where the void is.
func (p *picture) place(rng *rand.Rand) Point {
	halfWidth, halfHeight := p.o.Width/p.o.Pitch/2, p.o.Height/p.o.Pitch/2
	wide := halfWidth >= halfHeight
	position := PositionCenter
	switch choice := rng.Float64(); {
	case choice < 0.3 && wide:
		position = PositionLeft
	case choice < 0.3:
		position = PositionTop
	case choice < 0.6 && wide:
		position = PositionRight
	case choice < 0.6:
		position = PositionBottom
	}
	if p.o.Position != PositionAuto {
		position = p.o.Position
	}
	off := 0.26 + 0.12*rng.Float64()
	switch position {
	case PositionLeft:
		return Point{X: -off * halfWidth}
	case PositionRight:
		return Point{X: off * halfWidth}
	case PositionTop:
		return Point{Y: -off * halfHeight}
	case PositionBottom:
		return Point{Y: off * halfHeight}
	}
	return Point{}
}

// fit moves a place toward the middle of the canvas until a line around it is at least room
// pitches away from the edges, or until it is in the middle.
func (p *picture) fit(place Point, line []Point, room float64) Point {
	for share := 1.0; share > 0; share -= 0.05 {
		center := times(place, share)
		if !slices.ContainsFunc(line, func(q Point) bool { return p.o.edgeDistance(add(center, q)) < room }) {
			return center
		}
	}
	return Point{}
}

// polygon returns the shape of the empty area around the origin.
func (p *picture) polygon(shape string, size float64) []Point {
	// All shapes with the same size have about the same area.
	switch shape {
	case ShapeSquare:
		h := 0.52 * size
		return []Point{{X: -h, Y: -h}, {X: h, Y: -h}, {X: h, Y: h}, {X: -h, Y: h}}
	case ShapeCircle:
		outline := arc(Point{}, 0.59*size, 0, 2*math.Pi)
		return outline[:len(outline)-1]
	case ShapeHexagon, ShapeTriangle:
		// The corners lie between the directions of the lattice, so most traces meet the sides
		// at a right angle.
		corners, radius := 6, 0.65*size
		first := angleOf(p.board.step[0]) + math.Pi/6
		if shape == ShapeTriangle {
			// The triangle stands on one of its sides, or it points to the right.
			corners, radius = 3, 0.9*size
			for math.Abs(math.Remainder(first+math.Pi/2, 2*math.Pi)) > 0.1 && math.Abs(math.Remainder(first, 2*math.Pi)) > 0.1 {
				first += math.Pi / 3
			}
		}
		var polygon []Point
		for i := range corners {
			polygon = append(polygon, toward(first+2*math.Pi*float64(i)/float64(corners), radius))
		}
		return polygon
	default:
		long := max(p.o.Width, p.o.Height) / p.o.Pitch
		x, y := 0.35*size, min(0.78*size, 0.36*long)
		if p.o.Width > p.o.Height {
			x, y = y, x
		}
		return []Point{{X: -x, Y: -y}, {X: x, Y: -y}, {X: x, Y: y}, {X: -x, Y: y}}
	}
}
