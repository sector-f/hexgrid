package serpent

import (
	"context"
	"errors"
	"math"
	"math/rand"

	"github.com/sector-f/hexgrid/internal/genutil"
)

const (
	// halfWidth is the distance from the middle of the body to its outline.
	halfWidth = 5
	// stride is the number of lattice steps in one step of the path.
	stride = 20
	// finHeight is the height of a fin.
	finHeight = 3
	// bodyRoom is the distance from the middle of the body to the edge of the canvas.
	bodyRoom = halfWidth + finHeight + 1
	// tailRoom is the length of the tuft at the end of the tail.
	tailRoom = 20
)

// path is the way of the body from the tail to the head, on a coarse lattice whose
// steps are stride steps long. It crosses itself only straight through.
type path struct {
	points []pos
	dirs   []int
	// shift is the position on the canvas of the origin of the path.
	shift pos
}

func (p *path) head() int { return p.dirs[len(p.dirs)-1] }

// corner returns the position of point i on the lattice.
func (p *path) corner(i int) pos { return times(p.points[i], stride) }

// box is the room that a head needs, in the coordinates of its frame.
type box struct {
	back, front float64
	down, up    int
}

func (b box) corners(f frame) []pos {
	var out []pos
	for _, x := range []float64{b.back, b.front} {
		for _, row := range []int{b.down, b.up} {
			out = append(out, f.at(x+float64(mod(row, 2))/2, row))
		}
	}
	return out
}

// span is the smallest rectangle around some vectors.
type span struct{ x0, x1, y0, y1 float64 }

func (s *span) add(v vector, margin float64) {
	s.x0, s.x1 = min(s.x0, v.x-margin), max(s.x1, v.x+margin)
	s.y0, s.y1 = min(s.y0, v.y-margin), max(s.y1, v.y+margin)
}

func emptySpan() span {
	return span{math.Inf(1), math.Inf(-1), math.Inf(1), math.Inf(-1)}
}

// poseRules are the limits and the goals of a pose.
type poseRules struct {
	// turn is the smallest cosine of the angle between the path and its heading.
	turn float64
	// crossings is the number of crossings, or -1 for any number.
	crossings int
	// length is the length of the path as a multiple of the length of the canvas.
	length float64
	// height is the share of the canvas across the heading that the path should use.
	height float64
	// upright is the weight of a body whose back faces up.
	upright float64
	// swings is the number of times that the path should change between up and down, and
	// overhangs is the number of steps that should lead back.
	swings, overhangs int
}

var rules = map[string]poseRules{
	PoseWave:   {turn: 0.4, crossings: 0, length: 1.2, height: 0.45, upright: 26, swings: 3},
	PoseBends:  {turn: -0.6, crossings: 0, length: 1.6, height: 0.8, upright: 26, swings: 3, overhangs: 3},
	PoseLoop:   {turn: -2, crossings: 1, length: 2.1, height: 0.78, upright: 26, swings: 2},
	PoseCoiled: {turn: -2, crossings: -1, upright: 9},
}

// visited remembers the points of one attempt. Points hold the number of the attempt,
// so a new attempt does not have to clear them.
type visited struct {
	attempt []int
	count   []int
	axis    []int
}

const (
	// visitedSize is larger than twice the longest path.
	visitedSize  = 160
	longestPath  = 70
	shortestPath = 4
)

// turned is the axis of a point at which the path turns or ends.
const turned = -1

func newVisited() *visited {
	n := visitedSize * visitedSize
	return &visited{make([]int, n), make([]int, n), make([]int, n)}
}

func (v *visited) index(p pos) int {
	return (p.Q+visitedSize/2)*visitedSize + p.R + visitedSize/2
}

// times returns how often the path visited p.
func (v *visited) times(p pos, attempt int) int {
	if i := v.index(p); v.attempt[i] == attempt {
		return v.count[i]
	}
	return 0
}

func (v *visited) visit(p pos, attempt int) {
	i := v.index(p)
	if v.attempt[i] != attempt {
		v.attempt[i], v.count[i] = attempt, 0
	}
	v.count[i]++
	v.axis[i] = turned
}

var errTooSmall = errors.New("the canvas is too small for a serpent at this pitch; increase the size of the canvas or reduce the pitch")

// findPath looks for the best of many random paths in a pose. The room is the space
// that the head needs.
func findPath(ctx context.Context, o Options, pose string, room box, rng *rand.Rand) (*path, error) {
	const attempts = 20000
	l := o.plane()
	rule := rules[pose]
	// The position on the canvas is only accurate to a lattice step.
	width, height := o.Width/o.Pitch-1, o.Height/o.Pitch-1
	wide := o.Width >= o.Height
	headings := []vector{{0, -1}}
	along, across := height, width
	if wide {
		headings = []vector{{1, 0}, {-1, 0}}
		along, across = width, height
	}
	// These are the largest extents of the path in steps of the path.
	fitAlong := max(1, (along-room.front-tailRoom-2*bodyRoom+stride)/stride)
	fitAcross := max(1, (across-4*bodyRoom)/stride)

	var steps [6]vector
	for i := range steps {
		steps[i] = l.at(dirs[i])
	}
	seen := newVisited()
	var best *path
	bestScore := math.Inf(-1)
	for attempt := 1; attempt <= attempts; attempt++ {
		if attempt%1000 == 0 {
			if err := genutil.CheckContext(ctx); err != nil {
				return nil, err
			}
		}
		heading := headings[rng.Intn(len(headings))]
		cos := func(d int) float64 { return steps[d].x*heading.x + steps[d].y*heading.y }
		// Shorter paths leave room for the head. The score prefers the longest that fits.
		want := int(math.Round(fitAlong*rule.length*(0.6+0.55*rng.Float64()))) + rng.Intn(3)
		if pose == PoseCoiled {
			want = int(fitAlong * fitAcross * (0.55 + 0.35*rng.Float64()))
		}
		want = min(longestPath, max(want, shortestPath))

		w := &path{points: []pos{{}}}
		seen.visit(pos{}, attempt)
		extent := emptySpan()
		extent.add(vector{}, bodyRoom)
		d := rng.Intn(6)
		for cos(d) < rule.turn {
			d = rng.Intn(6)
		}
		bias := 1 - 2*rng.Intn(2)
		straight, crossings, turns := 0, 0, 0
		var p pos
		for len(w.dirs) < want {
			type choice struct {
				d      int
				weight float64
			}
			var choices [3]choice
			count, total := 0, 0.0
			for _, t := range []int{0, 1, -1} {
				next := mod(d+t, 6)
				if len(w.dirs) > 0 && t != 0 && seen.times(p, attempt) > 1 {
					continue // The path goes straight through a crossing.
				}
				if cos(next) < rule.turn {
					continue
				}
				q := p.Add(dirs[next])
				e := extent
				e.add(l.at(times(q, stride)), bodyRoom)
				if e.x1-e.x0 > width || e.y1-e.y0 > height {
					continue
				}
				if n := seen.times(q, attempt); n > 0 {
					axis := seen.axis[seen.index(q)]
					if rule.crossings >= 0 && crossings >= rule.crossings || n > 1 || axis == turned || axis == next%3 {
						continue
					}
				}
				weight := 1.0
				switch {
				case t == bias:
					weight = 1.9
				case t == -bias:
					weight = 0.5
				case straight > 1:
					weight = 0.4
				}
				choices[count] = choice{next, weight}
				count++
				total += weight
			}
			if count == 0 {
				break
			}
			v, i := rng.Float64()*total, 0
			for ; i < count-1 && v > choices[i].weight; i++ {
				v -= choices[i].weight
			}
			next := choices[i].d
			if len(w.dirs) > 0 {
				if next == d {
					seen.axis[seen.index(p)] = next % 3
					straight++
				} else {
					straight = 0
					turns++
				}
			}
			if flip := rng.Float64(); flip < 0.13 || flip < 0.4 && rule.crossings == 0 {
				bias = -bias
			}
			d, p = next, p.Add(dirs[next])
			if seen.times(p, attempt) == 1 {
				crossings++
			}
			seen.visit(p, attempt)
			extent.add(l.at(times(p, stride)), bodyRoom)
			w.points, w.dirs = append(w.points, p), append(w.dirs, next)
		}
		n := len(w.dirs)
		if n < shortestPath || seen.times(p, attempt) > 1 || rule.crossings > 0 && crossings != rule.crossings {
			continue
		}

		body := vector{(extent.x1 - extent.x0 - 2*bodyRoom) / stride, (extent.y1 - extent.y0 - 2*bodyRoom) / stride}
		side := l.back(d)
		corners := room.corners(frame{w.corner(n), d, side})
		tail := toward(pos{}, w.dirs[0]+3, tailRoom)
		full := extent
		for _, c := range corners {
			full.add(l.at(c), 0)
		}
		full.add(l.at(tail), bodyRoom)
		if full.x1-full.x0 > width || full.y1-full.y0 > height {
			continue
		}

		var score float64
		if pose == PoseCoiled {
			score = 0.7*float64(n) + 4*float64(min(crossings, 7)) + 14*float64(n)/((body.x+1)*(body.y+1)) +
				20*(full.x1-full.x0)/width + 20*(full.y1-full.y0)/height
		} else {
			long, high := body.x, body.y
			if !wide {
				long, high = high, long
			}
			score = 55*min(1, long/fitAlong) - 5*math.Abs(high-rule.height*fitAcross) + 0.7*float64(turns)
			swings, overhangs, last := 0, 0, 0.0
			for _, d := range w.dirs {
				if cos(d) < -0.1 {
					overhangs++
				}
				slope := steps[d].x*heading.y - steps[d].y*heading.x
				if slope*last < -0.1 {
					swings++
				}
				if math.Abs(slope) > 0.1 {
					last = slope
				}
			}
			score += 7*float64(min(swings, rule.swings)) + 5*float64(min(overhangs, rule.overhangs))
			switch c := cos(d); {
			case c < -0.8:
				score -= 33
			case c < 0.8:
				score -= 3
			}
		}
		// Keep the back above the belly along most of the body.
		up := 0.0
		for _, d := range w.dirs {
			up -= (steps[mod(d+side, 6)].y + steps[mod(d+2*side, 6)].y) / math.Sqrt(3)
		}
		score += rule.upright * up / float64(n)
		// Keep the space around the head and the pearl free.
		if w.dirs[n-2] != d {
			score -= 3
		}
		ahead := p.Add(dirs[d])
		far := ahead.Add(dirs[d])
		left, right := dirs[mod(d+1, 6)], dirs[mod(d-1, 6)]
		for _, place := range []struct {
			p       pos
			penalty float64
		}{
			{ahead, 99}, {far, 40}, {p.Add(left), 4}, {p.Add(right), 4}, {ahead.Add(left), 18}, {ahead.Add(right), 18},
			{far.Add(dirs[d]), 25}, {far.Add(left), 14}, {far.Add(right), 14},
			{toward(p, d+2, 1), 4}, {toward(p, d-2, 1), 4},
			{toward(pos{}, w.dirs[0]+3, 1), 14}, // the tuft of the tail
		} {
			if seen.times(place.p, attempt) > 0 {
				score -= place.penalty
			}
		}
		score -= 0.8 * l.at(p).y
		if steps[d].y > 0.6 {
			score -= 25
		}
		if score <= bestScore {
			continue
		}
		if o.place(w, l, full, corners, tail) {
			best, bestScore = w, score
		}
	}
	if best == nil {
		return nil, errTooSmall
	}
	return best, nil
}

// place moves a path to the middle of the canvas. If the canvas has slanted sides, it
// also tries places above and below the middle. It reports whether the dragon fits.
func (o Options) place(w *path, l plane, full span, corners []pos, tail pos) bool {
	x0, y0 := o.center(pos{})
	middle := vector{(o.Width/2-x0)/o.Pitch - (full.x0+full.x1)/2, (o.Height/2-y0)/o.Pitch - (full.y0+full.y1)/2}
	tries := 1
	if o.TopWidth != 0 || o.BottomWidth != 0 {
		tries = 7
	}
	slack := (o.Height/o.Pitch - 1 - (full.y1 - full.y0)) / 2
	fits := func(shift pos) bool {
		for i := range w.points {
			if !o.inside(w.corner(i).Add(shift), (bodyRoom-1)*o.Pitch) {
				return false
			}
		}
		for _, c := range corners {
			if !o.inside(c.Add(shift), 0) {
				return false
			}
		}
		return o.inside(tail.Add(shift), 0)
	}
	for i := range tries {
		dy := slack * float64((i+1)/2*(1-2*(i%2))) / 3
		if shift := l.nearest(vector{middle.x, middle.y + dy}); fits(shift) {
			w.shift = shift
			return true
		}
	}
	return false
}
