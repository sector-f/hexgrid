package rupture

import (
	"cmp"
	"math"
	"math/rand"
	"slices"

	"github.com/sector-f/hexgrid"
)

// jog is a place at which all lines step aside together. It lies in front of or behind
// all ruptures.
type jog struct {
	y, by int
	// ahead reports whether it lies in front, so that the lines have their usual
	// columns after it.
	ahead bool
}

// field draws the lines.
type field struct {
	*drawing
	rng     *rand.Rand
	spacing int     // the distance between neighboring lines, in columns
	unit    float64 // the size of a single rupture
	second  float64 // the share of lines in the second color
	tear    bool
	jogs    []jog
	// rows is the largest y. Every line runs from -rows to rows.
	rows int
	// columns is how far the lines reach from the middle of the canvas.
	columns int
	// broken and bent count the lines.
	broken, bent int
}

// flank is the lines on one side of a group.
type flank struct {
	f     *field
	group *group
	// sign is 1 to the right of the column of the group, and -1 to its left. All
	// columns of a flank count away from the group.
	sign int
	// room is where the flank of the next group starts.
	room int
	// open is how far the ruptures reach in each row, or -Inf, and most is the largest
	// of these values. bound is what the lines that go around them have to keep free.
	open, bound []float64
	most        float64
	// inner is the column of the last line that goes around, in each row. It is nil
	// before the first one.
	inner []int
	bands []band
}

// band is a bundle of lines of one color. The background tiles show it.
type band struct {
	second bool
	x      int
	// columns is the column of its first line in each row, if that line goes around.
	columns []int
}

// steps returns n scaled to the size of the ruptures, but at least least.
func (f *field) steps(n float64, least int) int { return max(least, int(math.Round(n*f.unit))) }

// newJogs chooses where the lines step aside.
func (f *field) newJogs(groups []*group) {
	first, last := 0, 0
	for _, g := range groups {
		_, start, end := extent(g.bodies, g.col)
		first, last = min(first, int(2*start)), max(last, int(2*end))
	}
	margin := f.steps(34, 8)
	for _, ahead := range []bool{true, false} {
		// Every jog uses its random numbers, even if it is left out.
		use, by, far := f.rng.Intn(3) > 0, 8+f.rng.Intn(16), 6+f.rng.Intn(60)
		if f.rng.Intn(2) == 0 {
			by = -by
		}
		y := last + margin + far
		if ahead {
			y = first - margin - far
		}
		if use {
			f.jogs = append(f.jogs, jog{y, by, ahead})
		}
	}
}

// shift returns how far all lines have stepped to the right in row y.
func (f *field) shift(y int) int {
	shift := 0
	for _, j := range f.jogs {
		n := y - j.y
		if j.ahead {
			n = -n
		}
		if n = min(max(n, 0), max(j.by, -j.by)); j.by < 0 {
			n = -n
		}
		shift += n
	}
	return shift
}

// draw draws the lines around all groups, which must be in the order of their columns.
func (f *field) draw(groups []*group) []*flank {
	var flanks []*flank
	for i, g := range groups {
		left, right := f.columns+g.col, f.columns-g.col
		if i > 0 {
			left = (g.col - groups[i-1].col) / 2
		}
		if i < len(groups)-1 {
			right = (groups[i+1].col - g.col) / 2
		}
		for _, s := range []*flank{{sign: 1, room: right}, {sign: -1, room: left}} {
			s.f, s.group = f, g
			s.measure()
			s.draw(i > 0 && s.sign < 0 || i < len(groups)-1 && s.sign > 0)
			flanks = append(flanks, s)
		}
	}
	return flanks
}

// measure fills in open, most, and bound.
func (s *flank) measure() {
	rows := s.f.rows
	s.open, s.bound = make([]float64, 2*rows+1), make([]float64, 2*rows+1)
	for i := range s.open {
		s.open[i] = math.Inf(-1)
		for _, b := range s.group.bodies {
			if off := math.Abs(float64(i-rows)/2 - b.p.Y()); off <= b.r {
				edge := float64(s.sign*(b.p.x-s.group.col)) + (2*b.r-off)/sqrt3/columnWidth
				s.open[i] = max(s.open[i], edge)
			}
		}
		s.most = max(s.most, s.open[i])
	}
	// Without the small dents, the lines around a rupture have long, straight parts.
	// They leave it diagonally, so that they return to their columns as fast as they can.
	smooth := closed(s.open, s.f.steps(30, 6))
	step := float64(s.f.steps(6, 2))
	for i := range s.bound {
		for j, v := range smooth {
			s.bound[i] = max(s.bound[i], step*math.Ceil((v+2)/step)-math.Abs(float64(i-j)))
		}
	}
	s.bound = closed(s.bound, s.f.steps(12, 3))
}

// closed fills the gaps in values that are at most twice as wide as reach.
func closed(values []float64, reach int) []float64 {
	spread := func(in []float64, pick func(a, b float64) float64) []float64 {
		out := make([]float64, len(in))
		for i := range in {
			out[i] = in[i]
			for j := max(0, i-reach); j <= min(len(in)-1, i+reach); j++ {
				out[i] = pick(out[i], in[j])
			}
		}
		return out
	}
	return spread(spread(values, math.Max), math.Min)
}

// draw draws the lines of a flank, from the inside to the outside. limited reports
// whether another group follows.
func (s *flank) draw(limited bool) {
	f, rng := s.f, s.f.rng
	// The lines up to this column snap.
	share := 0.62
	if f.tear {
		share = 0.86
	}
	// Each line keeps this share of its distance from the ones farther in.
	yield := within(rng, 0.3, 0.55)
	if limited {
		yield = max(0, min(yield, 1-(s.most+7)/float64(s.room)))
	}
	hot := (9*max(f.unit, 0.4) + 0.12*s.most) * 3 / float64(f.spacing+1)

	x := (s.group.col%2 + 2) % 2
	if s.sign < 0 {
		x = f.spacing - x
	}
	around := 0
	for x < s.room {
		size := 3 + rng.Intn(7)
		if f.spacing > 2 {
			size = 2 + rng.Intn(5)
		}
		ink := ink{shade: rng.Intn(len(shades)), light: f.light.Lines * between(rng, minBundleLight)}
		if rng.Float64() < f.second {
			ink.second, ink.shade = true, 1
		}
		b := band{second: ink.second, x: x}
		for i := 0; i < size && x < s.room; i, x = i+1, x+f.spacing {
			var line *bentLine
			if float64(x) > share*s.most {
				line = s.bend(x, yield)
			}
			if line == nil {
				s.snap(x, ink)
				continue
			}
			if i == 0 {
				b.columns = line.columns
			}
			s.inner = line.columns
			s.drawBent(line, ink, 1-float64(around)/hot)
			around++
		}
		s.bands = append(s.bands, b)
		x += f.spacing * rng.Intn(5-min(2, f.spacing/2-1))
	}
}

// place returns the position in the frame of a point of the flank.
func (s *flank) place(x, y int) pt { return pt{s.group.col + s.sign*x, y} }

// aside returns how far the lines of the flank have moved outward in row y without a
// rupture.
func (s *flank) aside(y int) int { return s.sign * s.f.shift(y) }

// bentLine is a line that goes around the ruptures.
type bentLine struct {
	path []pt
	// first and last are the parts of the path between which the line is out of its
	// column. They are -1 if it never is.
	first, last int
	// columns is the column of the line in each row.
	columns []int
}

// bend returns the line of column x0, or nil if there is no room for it.
func (s *flank) bend(x0 int, yield float64) *bentLine {
	rows := s.f.rows
	line := &bentLine{first: -1, last: -1, columns: make([]int, 2*rows+1)}
	x, y := x0+s.aside(-rows), -rows
	if start := even(y, s.group.col+x, 1); start != y {
		line.columns[0], y = x, start
	}
	free := func(x, y int) bool {
		if y > rows {
			return true
		}
		if bound := s.bound[y+rows]; bound > 0 && float64(x-s.aside(y)) < bound {
			return false
		}
		return s.inner == nil || x >= s.inner[y+rows]+2
	}
	for y <= rows {
		if off := x - s.aside(y); off > x0+1 {
			if line.last = len(line.path); line.first < 0 {
				line.first = line.last
			}
			if off >= s.room {
				return nil
			}
		}
		line.path = append(line.path, s.place(x, y))
		line.columns[y+rows] = x
		bound := s.bound[min(2*rows, y+1+rows)]
		want := max(x0, int(math.Round(bound+yield*float64(x0)))) + s.aside(y+1)
		switch {
		case want > x || !free(x, y+1) || !free(x, y+2):
			x, y = x+1, y+1
		case want < x && free(x-1, y+1):
			x, y = x-1, y+1
		default:
			if y < rows {
				line.columns[y+1+rows] = x
			}
			y += 2
		}
	}
	return line
}

// drawBent draws a line that goes around the ruptures. heat is up to 1 for the
// innermost line, and at most 0 for the lines that stay calm.
func (s *flank) drawBent(line *bentLine, calm ink, heat float64) {
	const glowing = 0.42 // the heat at which a line takes on the hot color
	if line.first < 0 || heat <= 0 {
		s.f.line(line.path, calm)
		return
	}
	s.f.bent++
	// The heat spreads a little beyond the bend.
	beyond := int(within(s.f.rng, 2, 22) * heat * max(s.f.unit, 0.3))
	first, last := max(0, line.first-beyond), min(len(line.path)-1, line.last+beyond)
	lit := calm.lit()
	if heat >= glowing {
		lit = ink{hot: true, light: s.f.light.HotLines * (minHotLight + (1-minHotLight)*heat)}
	}
	s.f.line(line.path[:first+1], calm)
	s.f.line(line.path[first:last+1], lit)
	s.f.line(line.path[last:], calm)
	// The dots cover the gaps between the parts of the line.
	for _, p := range []pt{line.path[first], line.path[last]} {
		if lit.hot {
			s.f.dot(p, jointSize, lit.light)
		} else {
			s.f.component(lit.layer(), p, 2*s.f.end, lit.light, hexgrid.ComponentStyleFilled)
		}
	}
}

// snap draws what is left of the line of column x: a loose end on each side of every
// rupture in its way. It draws the whole line if there is none.
func (s *flank) snap(x int, calm ink) {
	f, rng := s.f, s.f.rng
	// gaps are the first and the last row of everything that is in the way.
	var gaps [][2]int
	merge := f.steps(40, 14)
	for y := -f.rows; y <= f.rows; y++ {
		if s.open[y+f.rows] < float64(x)-1 && (s.inner == nil || s.inner[y+f.rows]+2 <= x+s.aside(y)) {
			continue
		}
		if n := len(gaps); n > 0 && y-gaps[n-1][1] <= merge {
			gaps[n-1][1] = y
		} else {
			gaps = append(gaps, [2]int{y, y})
		}
	}
	if len(gaps) == 0 {
		f.line(s.straight(x, -f.rows, f.rows), calm)
		return
	}
	f.broken++
	hot := ink{hot: true, light: f.light.HotLines}
	// tail draws the hot part of a loose end that starts next to a gap, and it returns
	// the rest of the path.
	tail := func(path []pt) []pt {
		joint := min(4+rng.Intn(f.steps(26, 4)), len(path)/2)
		f.line(path[:joint+1], hot)
		f.dot(path[0], endSize, f.light.Ends)
		f.dot(path[joint], jointSize, f.light.Ends)
		return path[joint:]
	}
	back := func() int { return 3 + int(math.Abs(rng.NormFloat64())*11*max(f.unit, 0.2)) }

	if before := s.straight(x, -f.rows, gaps[0][0]-back()); len(before) > 1 {
		slices.Reverse(before)
		f.line(tail(before), calm.lit())
	}
	for i := range gaps[1:] {
		between := s.straight(x, gaps[i][1]+back()/2+2, gaps[i+1][0]-back()/2-2)
		if len(between) < 8 {
			continue
		}
		rest := tail(between)
		slices.Reverse(rest)
		f.line(tail(rest), calm.lit())
	}
	if after := s.straight(x, gaps[len(gaps)-1][1]+back(), f.rows); len(after) > 1 {
		f.line(tail(after), calm.lit())
	}
}

// straight returns the path of the line of column x between two rows if no rupture is
// in its way.
func (s *flank) straight(x, from, to int) []pt {
	var path []pt
	at := x + s.aside(from)
	for y := even(from, s.group.col+at, 1); y <= to; {
		path = append(path, s.place(at, y))
		switch want := x + s.aside(y+1); {
		case want != at:
			at, y = at+cmp.Compare(want, at), y+1
		default:
			y += 2
		}
	}
	return path
}
