package serpent

import (
	"context"
	"math"
	"math/rand"

	"github.com/sector-f/hexgrid/internal/genutil"
	"github.com/sector-f/hexgrid/internal/latticepath"
)

// cloud is a row of overlapping hexagons whose undersides are on one line.
type cloud struct {
	base   pos
	length int
	middle []pos
	radius []int
}

func newCloud(base pos, size float64, rng *rand.Rand) *cloud {
	c := &cloud{base: base}
	count := 2 + rng.Intn(5)
	for i := range count {
		center := 1 - math.Abs(float64(i)-float64(count-1)/2)/float64(count)*1.3
		r := max(4, int(math.Round((5+8*center+3*rng.Float64())*size)))
		if i > 0 {
			c.length += r
		}
		c.middle = append(c.middle, toward(base.Add(pos{Q: c.length}), 5, r*2/3+rng.Intn(3)))
		c.radius = append(c.radius, r)
		c.length += r / 2
	}
	return c
}

func (c *cloud) contains(p pos) bool {
	if p.R > c.base.R {
		return false
	}
	for i, m := range c.middle {
		if p.DistanceTo(m) <= c.radius[i] {
			return true
		}
	}
	return false
}

// cells returns the positions of the cloud, from top to bottom and from left to right.
func (c *cloud) cells() []pos {
	low, high, top := math.MaxInt, math.MinInt, c.base.R
	for i, m := range c.middle {
		low, high, top = min(low, m.Q-c.radius[i]), max(high, m.Q+c.radius[i]), min(top, m.R-c.radius[i])
	}
	var out []pos
	for r := top; r <= c.base.R; r++ {
		for q := low; q <= high; q++ {
			if p := (pos{Q: q, R: r}); c.contains(p) {
				out = append(out, p)
			}
		}
	}
	return out
}

// sky draws clouds around a dragon.
type sky struct {
	*drawing
	rng *rand.Rand
	// busy holds the positions of the dragon and a gap around it.
	busy map[pos]bool
	// drawn holds the positions that a cloud uses, so that no two lines touch.
	drawn map[pos]bool
	// covered holds the cells of all clouds.
	covered map[pos]bool
	// clouds holds the visible cells of each cloud.
	clouds [][]pos
}

// drawClouds fills a share of the free space with clouds in one style. The middle is
// the position in the middle of the canvas.
func (s *sky) drawClouds(ctx context.Context, o Options, style string, middle pos) error {
	l := o.plane()
	width, height := o.Width/o.Pitch, o.Height/o.Pitch
	// size makes the clouds of one picture larger or smaller than those of another.
	size := 0.7 + 0.6*s.rng.Float64()
	most := int(math.Ceil(o.CloudCover * width * height / (1900 * size * size)))
	if o.CloudCover == 0 {
		most = 0
	}
	claimed := map[pos]bool{}
	for try := 0; try < 60*most && len(s.clouds) < most; try++ {
		if try%100 == 0 {
			if err := genutil.CheckContext(ctx); err != nil {
				return err
			}
		}
		at := vector{(s.rng.Float64() - 0.55) * width, (s.rng.Float64() - 0.45) * height}
		c := newCloud(l.nearest(at).Add(middle), size*[]float64{0.7, 1, 1.25}[s.rng.Intn(3)], s.rng)
		clash := false
		for _, p := range c.middle {
			clash = clash || claimed[p]
		}
		if clash {
			continue // This is much faster than a look at every cell.
		}
		cells := c.cells()
		var free []pos
		for _, p := range cells {
			if clash = clash || claimed[p]; clash {
				break
			}
			if s.visible(p) && !s.busy[p] {
				free = append(free, p)
			}
		}
		if clash || 2*len(free) < len(cells) {
			continue
		}
		s.clouds = append(s.clouds, free)
		for _, p := range cells {
			claimed[p], s.covered[p] = true, true
			for i := range dirs {
				claimed[toward(p, i, 5)] = true
			}
		}
		for _, p := range s.drawCloud(c, cells, style) {
			for i := range dirs {
				claimed[toward(p, i, 2)] = true
			}
		}
	}
	return nil
}

// drawCloud draws a cloud and the wind below it, and it returns the positions of the wind.
func (s *sky) drawCloud(c *cloud, cells []pos, style string) []pos {
	for _, loop := range loops(cells) {
		s.broken(windLayer, loop)
	}
	switch style {
	case CloudContours:
		for level := range 4 {
			cells = shrink(cells, 2+level)
			for _, loop := range loops(cells) {
				s.broken(skyLayer, loop)
			}
		}
	case CloudHalftone:
		top := cells[0].R
		for _, p := range shrink(cells, 2) {
			if mod(p.Q-p.R, 3) != 0 || s.busy[p] || s.drawn[p] {
				continue
			}
			share := float64(c.base.R-p.R) / float64(max(1, c.base.R-top))
			s.component(skyLayer, p, filled, 0.4+1.5*share)
		}
	case CloudStripes:
		var row []pos
		flush := func() {
			for len(row) > 5 {
				n := min(len(row), 6+s.rng.Intn(24))
				s.broken(skyLayer, row[:n])
				row = row[min(len(row), n+2+s.rng.Intn(4)):]
			}
			row = nil
		}
		for _, p := range shrink(cells, 2) {
			if len(row) > 0 && row[len(row)-1].Add(dirs[0]) != p {
				flush()
			}
			if mod(c.base.R-p.R, 2) == 0 {
				row = append(row, p)
			}
		}
		flush()
	}
	// Lines of wind run below the cloud.
	var wind []pos
	for i := range 2 + s.rng.Intn(2) {
		start := toward(c.base.Add(pos{Q: -6 + s.rng.Intn(10)}), 2, 2+2*i).Add(pos{Q: i})
		length := c.length/2 + s.rng.Intn(c.length+10)
		path := line(start, start.Add(pos{Q: length}))
		// The line ends in front of another cloud.
		for j, p := range path {
			if s.covered[p] {
				path = path[:max(0, j-3)]
				break
			}
		}
		if s.broken(windLayer, path) {
			s.component(windLayer, path[len(path)-1], filled, 1.5)
		}
		wind = append(wind, path...)
	}
	return wind
}

// broken draws the parts of a path that are free. It reports whether it drew the end of
// the path.
func (s *sky) broken(layer int, path []pos) bool {
	var run []pos
	flush := func() bool {
		// A closed loop can start in a dead end.
		for len(run) > 3 && run[0] == run[len(run)-1] && run[1] == run[len(run)-2] {
			run = run[1 : len(run)-1]
		}
		// Short pieces would look like dirt.
		long := len(run) > 7
		if long {
			s.line(layer, run)
		}
		run = nil
		return long
	}
	for i, p := range path {
		if len(run) > 1 && run[len(run)-2] == p {
			run = run[:len(run)-1] // The path comes back from a dead end.
			continue
		}
		closes := i == len(path)-1 && len(run) > 3 && run[0] == p
		if s.busy[p] || !s.visible(p) || s.drawn[p] && !closes {
			flush()
			continue
		}
		s.drawn[p] = true
		run = append(run, p)
	}
	return flush()
}

// shrink removes the outermost layers of cells and keeps the order of the others.
func shrink(cells []pos, layers int) []pos {
	for range layers {
		set := make(map[pos]bool, len(cells))
		for _, p := range cells {
			set[p] = true
		}
		var kept []pos
		for _, p := range cells {
			inner := true
			for _, d := range dirs {
				inner = inner && set[p.Add(d)]
			}
			if inner {
				kept = append(kept, p)
			}
		}
		cells = kept
	}
	return cells
}

// loops returns the closed outlines of the connected parts of some cells, which must be
// sorted from top to bottom and from left to right.
func loops(cells []pos) [][]pos {
	left := make(map[pos]bool, len(cells))
	all := make(map[pos]bool, len(cells))
	for _, p := range cells {
		left[p], all[p] = true, true
	}
	var out [][]pos
	for _, first := range cells {
		if !left[first] {
			continue
		}
		delete(left, first)
		part := []pos{first}
		for i := 0; i < len(part); i++ {
			for _, d := range dirs {
				if q := part[i].Add(d); left[q] {
					delete(left, q)
					part = append(part, q)
				}
			}
		}
		if len(part) < 7 {
			continue
		}
		// The first cell of a part is on its outline. The way around keeps the outside on
		// its left.
		path, p, direction := []pos{first}, first, 0
		for range 6 * len(part) {
			for turn := -2; turn <= 3; turn++ {
				if q := p.Add(latticepath.Direction(direction + turn)); all[q] {
					p, direction = q, mod(direction+turn, 6)
					break
				}
			}
			path = append(path, p)
			if p == first {
				break
			}
		}
		out = append(out, path)
	}
	return out
}
