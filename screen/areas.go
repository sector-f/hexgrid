package screen

import (
	"fmt"
	"slices"

	"github.com/sector-f/hexgrid/geometry"
)

// The areas of a picture that a part of the effect can apply to.
const (
	// AreaImage treats the whole picture as one screen.
	AreaImage = "image"
	// AreaScreens treats each screen in Pictures.Screens as a screen of its own, and leaves the
	// rest of the picture alone.
	AreaScreens = "screens"
)

func validateArea(name, area string) error {
	if area != "" && area != AreaImage && area != AreaScreens {
		return fmt.Errorf("the %s area must be %s or %s", name, AreaImage, AreaScreens)
	}
	return nil
}

// UsesScreens reports whether the effect needs Pictures.Screens.
func (o Options) UsesScreens() bool {
	return o.TubeArea == AreaScreens || o.GlassArea == AreaScreens
}

// pane is one screen of the design. Its lengths are in pixels of the whole picture.
type pane struct {
	outline []geometry.Point
	covers  [][]geometry.Point
	// middle is the center of the outline, and reach is the distance from there to its sides.
	middle, reach geometry.Point
}

func enlarged(points []geometry.Point, scale float64) []geometry.Point {
	points = slices.Clone(points)
	for i := range points {
		points[i].X *= scale
		points[i].Y *= scale
	}
	return points
}

// panesOf returns the screens of a picture at a resolution in pixels per inch.
func panesOf(m geometry.ScreenMap, dpi float64) []pane {
	var panes []pane
	for _, s := range m.Screens {
		p := pane{outline: enlarged(s.Outline, dpi)}
		for _, cover := range s.Covers {
			p.covers = append(p.covers, enlarged(cover, dpi))
		}
		low, high := p.outline[0], p.outline[0]
		for _, corner := range p.outline {
			low = geometry.Point{X: min(low.X, corner.X), Y: min(low.Y, corner.Y)}
			high = geometry.Point{X: max(high.X, corner.X), Y: max(high.Y, corner.Y)}
		}
		p.middle = geometry.Point{X: (low.X + high.X) / 2, Y: (low.Y + high.Y) / 2}
		p.reach = geometry.Point{X: (high.X - low.X) / 2, Y: (high.Y - low.Y) / 2}
		if p.reach.X > 0 && p.reach.Y > 0 {
			panes = append(panes, p)
		}
	}
	return panes
}

// span is a part of a row, from one x to another.
type span struct{ from, to float64 }

// spansAt returns the parts of the horizontal line at y that are inside a polygon, from left to
// right.
func spansAt(polygon []geometry.Point, y float64) []span {
	var crossings []float64
	for i, a := range polygon {
		b := polygon[(i+1)%len(polygon)]
		if (a.Y <= y) != (b.Y <= y) {
			crossings = append(crossings, a.X+(y-a.Y)/(b.Y-a.Y)*(b.X-a.X))
		}
	}
	slices.Sort(crossings)
	var spans []span
	for i := 0; i+1 < len(crossings); i += 2 {
		spans = append(spans, span{crossings[i], crossings[i+1]})
	}
	return spans
}

// without returns the parts of the spans that are not in a hole.
func without(spans []span, hole span) []span {
	var rest []span
	for _, s := range spans {
		if s.from < hole.from {
			rest = append(rest, span{s.from, min(s.to, hole.from)})
		}
		if s.to > hole.to {
			rest = append(rest, span{max(s.from, hole.to), s.to})
		}
	}
	return rest
}

// within returns the parts of the spans that are in one of the others.
func within(spans, others []span) []span {
	var common []span
	for _, s := range spans {
		for _, o := range others {
			if from, to := max(s.from, o.from), min(s.to, o.to); from < to {
				common = append(common, span{from, to})
			}
		}
	}
	return common
}

// paneRow tells which screen each pixel of a row belongs to.
type paneRow struct {
	// shown is the share of each pixel that its screen covers, and pane is the index of the
	// screen. It means nothing where shown is 0.
	shown []float32
	pane  []int32
	// one is a buffer for the shares of one screen.
	one []float32
}

func newPaneRow(w int) *paneRow {
	return &paneRow{make([]float32, w), make([]int32, w), make([]float32, w)}
}

// readPanes finds the screens in row y of the area.
func (r *renderer) readPanes(y int, row *paneRow) {
	clear(row.shown)
	const lines = 4 // The number of lines in a row of pixels.
	top, left := float64(y+r.area.Min.Y), float64(r.area.Min.X)
	for i, p := range r.panes {
		if p.middle.Y+p.reach.Y <= top || p.middle.Y-p.reach.Y >= top+1 {
			continue
		}
		first, last := r.w, 0
		for line := range lines {
			at := top + (float64(line)+0.5)/lines
			spans := within(spansAt(p.outline, at), spansAt(r.designArea, at))
			for _, cover := range p.covers {
				for _, hole := range spansAt(cover, at) {
					spans = without(spans, hole)
				}
			}
			for _, s := range spans {
				from, to := max(s.from-left, 0), min(s.to-left, float64(r.w))
				if from >= to {
					continue
				}
				first, last = min(first, int(from)), max(last, min(int(to)+1, r.w))
				for x := int(from); x < r.w && float64(x) < to; x++ {
					row.one[x] += float32(min(to, float64(x+1))-max(from, float64(x))) / lines
				}
			}
		}
		for x := first; x < last; x++ {
			if v := row.one[x]; v > row.shown[x] {
				row.shown[x], row.pane[x] = v, int32(i)
			}
			row.one[x] = 0
		}
	}
}

// separate moves one color channel away from the middle of each screen, or toward it. scale returns
// how far a pixel of a screen is from the middle in the old picture, as a share of its distance now.
func (r *renderer) separate(from, to *plane, scale func(p pane) float64) {
	r.rows(r.h, func() func(int) {
		row := newPaneRow(r.w)
		return func(y int) {
			dst := to.row(y)
			copy(dst, from.row(y))
			r.readPanes(y, row)
			for x, shown := range row.shown {
				if shown == 0 {
					continue
				}
				p := r.panes[row.pane[x]]
				k := scale(p)
				// These are the positions of the middles of pixels in the area.
				middleX, middleY := p.middle.X-float64(r.area.Min.X)-0.5, p.middle.Y-float64(r.area.Min.Y)-0.5
				dst[x] = from.at(middleX+(float64(x)-middleX)*k, middleY+(float64(y)-middleY)*k)
			}
		}
	})
}

// paneTubes applies the faults of an old picture tube to each screen of the design.
func (r *renderer) paneTubes() {
	dpi := float64(r.o.DPI)
	changed := newPlane(r.w, r.h)
	for c, p := range r.picture {
		// Red moves away from the middle, and blue moves toward it.
		shift := float64(1-c) * r.o.Aberration * dpi
		r.separate(p, changed, func(p pane) float64 { return max(1-shift/p.reach.X, 0) })
		r.gauss(changed, r.scratch, r.o.Blur*dpi)
		r.rows(r.h, func() func(int) {
			row := newPaneRow(r.w)
			return func(y int) {
				r.readPanes(y, row)
				dst, faulty := p.row(y), changed.row(y)
				for x, shown := range row.shown {
					dst[x] += (faulty[x] - dst[x]) * shown
				}
			}
		})
	}
	if r.o.ScanLines == 0 {
		return
	}
	r.scanLines(func() func(y int, dst []float32) {
		row := newPaneRow(r.w)
		return func(y int, dst []float32) {
			r.readPanes(y, row)
			copy(dst, row.shown)
		}
	})
}

// paneGlass describes the glass in front of each screen in row y. dirt holds the dirt of the row.
// The other slices get the values that glassAt returns, and there is no glass between the screens.
func (r *renderer) paneGlass(y int, row *paneRow, dirt, clears, rooms, dusts []float32) {
	r.readPanes(y, row)
	for x, shown := range row.shown {
		clears[x], rooms[x], dusts[x] = 1, 0, 0
		if shown == 0 {
			continue
		}
		p := r.panes[row.pane[x]]
		u := (float64(x+r.area.Min.X) + 0.5 - p.middle.X) / p.reach.X
		v := (float64(y+r.area.Min.Y) + 0.5 - p.middle.Y) / p.reach.Y
		clear, room, dust := r.o.glassAt(float32(u), float32(v), dirt[x])
		clears[x], rooms[x], dusts[x] = 1+(clear-1)*shown, room*shown, dust*shown
	}
}
