package collision

import (
	"context"
	"errors"
	"math"
	"math/rand"

	"github.com/sector-f/hexgrid/internal/genutil"
	"github.com/sector-f/hexgrid/internal/sixfold"
)

const (
	sections = len(sixfold.Directions)
	// spacing is the distance between neighboring bars, in lines of the lattice.
	spacing = 2
	// barGap is the distance from the wall to the first cell of a bar, in pitches, and
	// cellSize is the size of the cells, which are 2 pitches apart.
	barGap, cellSize = 4, 1.45
	// edgeMargin is how far the bars stay away from the edge of the canvas, in pitches.
	edgeMargin = 2.5
	// borderMargin is how far the bars stay away from the borders of their section.
	borderMargin = 1
	// vertexSize is the size of the hexagon in the middle.
	vertexSize = 7
	// maxCurlJets is the largest number of jets in a picture with a curl.
	maxCurlJets = MaxJets - 1
	// centered is the angle to the middle line of a section below which a jet aims at both
	// sides of it.
	centered = 0.12
	// hotShare is where the hot part of a bar begins, as a share of the greatest height.
	hotShare = 0.42
)

// spot is a place on the wall, on a channel of a section.
type spot struct{ section, channel int }

// jet is a direction in which much of the energy goes.
type jet struct {
	angle, width, power float64
	// side is the side of the middle line of its section at which the jet aims, which is
	// 1 or -1 like the sign of the channels there, or 0 for both sides.
	side int
}

// picture is a finished picture.
type picture struct {
	o Options
	*sixfold.Drawing
	light Light
	// unit is how large the canvas is in comparison with span.
	unit float64
	// wall is the radius of the wall, and rings holds those of the rings inside it.
	wall  int
	rings []int
	jets  []jet
	// hot holds the sides of each section at which jets aim. Only they have hot bars and
	// hot tracks.
	hot   [sections]map[int]bool
	spots []spot
	// bars holds the numbers of cells of the bars, and tallest is the greatest height that
	// the bars are measured against, also in cells.
	bars    map[spot]int
	tallest int
	// tracks holds the paths of the tracks, and hits counts the dots on them.
	tracks map[spot][]sixfold.Point
	dots   []sixfold.Point
	// curled reports whether the picture has a curl.
	curled bool
}

func newPicture(ctx context.Context, o Options) (*picture, error) {
	if err := genutil.CheckContext(ctx); err != nil {
		return nil, err
	}
	short := min(o.Width, o.Height) / o.Pitch
	p := &picture{o: o, light: o.Light.orDefault(), unit: short / span, bars: map[spot]int{}, tracks: map[spot][]sixfold.Point{}}
	p.Drawing = sixfold.NewDrawing(func(at sixfold.Point) bool { return o.inside(at, -beyondEdge*o.Pitch) })

	// Every choice uses its random numbers, even if an option replaces the result, so
	// that the option changes nothing else.
	rng := stageRand(*o.Seed, stageStyle)
	// The corners of the wall are farther from its middle than its sides are.
	p.wall = int(o.Size * short / 2 * math.Sqrt(3) / 2 * within(rng, 0.75, 1.25))
	if p.wall < minWall {
		return nil, errors.New("the canvas is too small for a detector of this size at this pitch")
	}
	p.tallest = int(o.BarHeight * short * within(rng, 0.75, 1.25) / 2)
	p.aim(rng)
	for r := 11 + rng.Intn(4); r < p.wall-4 && len(p.rings) < 4; r += 5 + rng.Intn(6) {
		p.rings = append(p.rings, r)
	}
	last := sixfold.LastChannel(float64(p.wall), borderMargin) / spacing
	for section := range sections {
		for i := -last; i <= last; i++ {
			p.spots = append(p.spots, spot{section, i * spacing})
		}
	}

	p.drawDetector()
	p.drawBars()
	p.drawTracks()
	p.drawCurl()
	p.drawChambers()
	return p, genutil.CheckContext(ctx)
}

// aim chooses the directions of the jets. A jet aims at one side of the middle line of its
// section, or at the middle line. The second jet never aims at the same side as the first,
// so that the bright tracks cannot all bend the same way and seem to spin.
func (p *picture) aim(rng *rand.Rand) {
	count := []int{1, 2, 2, 3, 3}[rng.Intn(5)]
	if p.o.Jets != 0 {
		count = p.o.Jets
	}
	// The first jet aims where its bars have room. The others have fixed angles to it.
	first, most := 0.0, -1
	for range 12 {
		angle := within(rng, 0, 2*math.Pi)
		if room := min(p.room(angle), p.tallest); room > most {
			first, most = angle, room
		}
	}
	for i := range count {
		j := jet{angle: first + 2*math.Pi*float64(i)/float64(count) + within(rng, -0.35, 0.35)*min(1, float64(i)), width: within(rng, 0.1, 0.32), power: within(rng, 0.45, 1)}
		if i == 0 {
			j.power = 1
		}
		section, off := p.section(j.angle)
		side := 0
		if math.Abs(off) >= centered {
			side = int(math.Copysign(1, off))
		}
		if i == 1 && p.jets[0].side != 0 {
			side = -p.jets[0].side
		}
		j.side = side
		j.angle += float64(side)*max(math.Abs(off), centered) - off
		p.jets = append(p.jets, j)
		if p.hot[section] == nil {
			p.hot[section] = map[int]bool{}
		}
		p.hot[section][side] = true
	}
}

// canBeHot reports whether a spot is on the side of its section at which a jet aims.
func (p *picture) canBeHot(s spot) bool {
	sides := p.hot[s.section]
	return sides[0] || sides[1] && s.channel > 0 || sides[-1] && s.channel < 0
}

// room returns how many cells a bar in the direction of an angle can have.
func (p *picture) room(angle float64) int {
	section, off := p.section(angle)
	channel := int(math.Round(math.Tan(off) * float64(p.wall) / (math.Sqrt(3) / 2)))
	cells := 0
	for p.fits(spot{section, channel}, cells) {
		cells++
	}
	return cells
}

// fits reports whether a cell of a bar is on the canvas and not too close to its edge.
func (p *picture) fits(s spot, cell int) bool {
	return p.o.inside(sixfold.Channel(s.section, s.channel, p.wall+barGap+2*cell), edgeMargin*p.o.Pitch)
}

// section returns the section that holds an angle, and the angle between its middle line
// and that angle.
func (p *picture) section(angle float64) (int, float64) {
	best, least := 0, math.Inf(1)
	for d, step := range sixfold.Directions {
		if off := math.Remainder(angle-math.Atan2(step.Y(), step.X()), 2*math.Pi); math.Abs(off) < math.Abs(least) {
			best, least = d, off
		}
	}
	return best, least
}

// energy returns how much energy arrives in the direction of a point.
func (p *picture) energy(at sixfold.Point) (sum float64) {
	angle := math.Atan2(at.Y(), at.X())
	for _, j := range p.jets {
		off := math.Remainder(angle-j.angle, 2*math.Pi) / j.width
		sum += j.power * math.Exp(-off*off)
	}
	return sum
}

func (p *picture) drawDetector() {
	for i, r := range p.rings {
		shade := sixfold.Faint
		if i == 0 {
			shade = sixfold.Dead
		}
		p.Ring(ringDepth, sixfold.Ink{Color: baseColor, Shade: shade}, float64(r), p.light.Wall)
	}
	p.Ring(ringDepth, sixfold.Ink{Color: baseColor, Shade: sixfold.Dim}, float64(p.wall)+1.2, p.light.Wall)
	p.Ring(ringDepth, sixfold.Ink{Color: baseColor, Shade: sixfold.Faint}, float64(p.wall)+2.2, p.light.Wall)
	p.Outline(partDepth, sixfold.Ink{Color: baseColor, Shade: sixfold.Lit}, sixfold.Point{}, vertexSize, p.light.Vertex)
	p.Solid(dotDepth, sixfold.Ink{Color: baseColor, Shade: sixfold.Bright}, sixfold.Point{}, 0.57*vertexSize, p.light.Vertex)
}

// hotFrom returns the index of the first cell of a bar that is hot.
func (p *picture) hotFrom() int { return max(2, int(math.Ceil(hotShare*float64(p.tallest)))) }

// drawBars draws the bars around the wall.
func (p *picture) drawBars() {
	rng := stageRand(*p.o.Seed, stageBars)
	for _, s := range p.spots {
		noise, factor := 1.1+1.3*rng.ExpFloat64(), within(rng, 0.35, 1)
		if p.tallest == 0 {
			continue
		}
		cells := int(noise + factor*float64(p.tallest)*p.energy(sixfold.Channel(s.section, s.channel, p.wall)))
		if !p.canBeHot(s) {
			cells = min(cells, p.hotFrom())
		}
		// The bars stay whole.
		for i := range cells + 1 {
			if !p.fits(s, i) {
				cells = i
				break
			}
		}
		p.bars[s] = cells
		for i := range cells {
			ink := sixfold.Ink{Color: baseColor, Shade: sixfold.Lit}
			switch height := float64(i) / float64(p.tallest); {
			case i >= p.hotFrom():
				ink.Color = accentColor
			case height > 0.27:
				ink.Color = secondColor
			case height > 0.12:
				ink.Color = blendColor
			case i == 0:
				ink.Shade = sixfold.Dim
			}
			p.Solid(partDepth, ink, sixfold.Channel(s.section, s.channel, p.wall+barGap+2*i), cellSize, p.light.Bars)
		}
		if at := sixfold.Channel(s.section, s.channel, p.wall+barGap+2*cells); cells > 2 && p.fits(s, cells) {
			p.Outline(partDepth, sixfold.Ink{Color: baseColor, Shade: sixfold.Faint}, at, cellSize, p.light.Bars)
		}
	}
}

// drawTracks draws the tracks. Those that lead to a hot bar are hot. Every other track has
// a twin on the other side of its section, so that the tracks of a section spread like a
// fan. The hot ones are in three sections at most.
func (p *picture) drawTracks() {
	rng := stageRand(*p.o.Seed, stageTracks)
	want := map[spot]bool{}
	for _, s := range p.spots {
		energy := min(1, p.energy(sixfold.Channel(s.section, s.channel, p.wall)))
		if draw := rng.Float64(); draw < p.o.Tracks*(0.1+energy) {
			want[s], want[spot{s.section, -s.channel}] = true, true
		}
		if p.isHot(s) && p.o.Tracks > 0 {
			want[s] = true
		}
	}
	for _, s := range p.spots {
		if !want[s] {
			continue
		}
		path := p.track(s)
		p.tracks[s] = path
		if p.isHot(s) {
			p.Line(hotDepth, sixfold.Ink{Color: accentColor, Shade: sixfold.Lit}, path, 1, p.light.HotTracks)
			p.hits(path, accentColor, sixfold.Bright, p.light.HotTracks)
			continue
		}
		energy := min(1, p.energy(path[len(path)-1]))
		p.Line(trackDepth, sixfold.Ink{Color: baseColor, Shade: sixfold.ShadeFor(0.42 + 0.5*energy)}, path, 1, p.light.Tracks)
	}
	for _, s := range p.spots {
		if path := p.tracks[s]; path != nil && !p.isHot(s) {
			p.hits(path, baseColor, sixfold.Lit, p.light.Tracks)
		}
	}
}

// isHot reports whether a spot has a hot bar.
func (p *picture) isHot(s spot) bool { return p.bars[s] > p.hotFrom() }

// track returns the path from the middle to a spot. It runs outward, then sideways, and
// outward again. The outer tracks turn first.
func (p *picture) track(s spot) []sixfold.Point {
	away := max(s.channel, -s.channel)
	side, first := 1, min(2, away/6)
	if s.channel < 0 {
		side, first = 5, -first
	}
	// The path begins at the outline of the hexagon in the middle.
	at := sixfold.Channel(s.section, first, vertexSize/2)
	for at.Radius() < vertexSize/2.0 {
		at = at.Add(sixfold.Directions[s.section])
	}
	most := sixfold.LastChannel(float64(p.wall), borderMargin)
	path := sixfold.Walk(at,
		sixfold.Leg{Direction: s.section, Steps: 4 + (most-away)/3},
		sixfold.Leg{Direction: s.section + side, Steps: away - max(first, -first)})
	for {
		next := path[len(path)-1].Add(sixfold.Directions[s.section])
		if next.Radius() >= float64(p.wall) {
			return path
		}
		path = append(path, next)
	}
}

// hits draws a dot wherever a track crosses a ring, unless it would touch another dot.
func (p *picture) hits(path []sixfold.Point, color int, shade sixfold.Shade, light float64) {
	const size = 1
	for i := 1; i < len(path); i++ {
		for _, r := range p.rings {
			if R := float64(r); (path[i-1].Radius() < R) == (path[i].Radius() < R) {
				continue
			}
			free := true
			for _, q := range p.dots {
				free = free && sixfold.Apart(q, path[i]) >= size+0.2
			}
			if free {
				p.dots = append(p.dots, path[i])
				p.Solid(dotDepth, sixfold.Ink{Color: color, Shade: shade}, path[i], size, light)
			}
		}
	}
}

// drawCurl draws the track of a light particle that curls up in the field of the
// detector. There is only one, because several would look like an ornament.
func (p *picture) drawCurl() {
	rng := stageRand(*p.o.Seed, stageCurl)
	longest, order := 8+rng.Intn(max(1, p.wall/4)), rng.Perm(2*sections)
	// Bright lines leave the middle in three directions at most, so that it stays calm.
	if !p.o.Curl || len(p.jets) > maxCurlJets {
		return
	}
	hot := map[sixfold.Point]bool{}
	for s, path := range p.tracks {
		if p.isHot(s) {
			for _, at := range path {
				hot[at] = true
			}
		}
	}
	// It curls up where it touches the fewest hot tracks.
	var best []sixfold.Point
	least := math.MaxInt
	for _, i := range order {
		path, touches := p.curl(i/2, 1+4*(i%2), min(longest, p.wall/2)), 0
		for _, at := range path {
			if hot[at] {
				touches++
			}
		}
		if touches < least {
			best, least = path, touches
		}
	}
	p.curled = true
	p.Line(hotDepth, sixfold.Ink{Color: accentColor, Shade: sixfold.Lit}, best, 1, p.light.HotTracks)
	p.Solid(dotDepth, sixfold.Ink{Color: accentColor, Shade: sixfold.Bright}, best[len(best)-1], 1.2, p.light.HotTracks)
}

// curl returns a path that starts at the hexagon in the middle, in the given direction.
// After each leg, it changes its direction by turn, and the next leg is one step shorter.
// The first leg has longest steps, or fewer if the path would then reach the wall.
func (p *picture) curl(direction, turn, longest int) []sixfold.Point {
	at, first := sixfold.Directions[direction].Times((vertexSize+1)/2), direction
	var legs []sixfold.Leg
	for steps := longest; steps > 0; steps-- {
		legs = append(legs, sixfold.Leg{Direction: direction % sections, Steps: steps})
		direction += turn
	}
	path := sixfold.Walk(at, legs...)
	for _, q := range path {
		if q.Radius() > float64(p.wall)-1 {
			return p.curl(first, turn, longest-1)
		}
	}
	return path
}

// drawChambers draws rows of faint hexagons far away from the wall. The ones in front of
// the jets light up, and the ones that would touch a bar are missing.
func (p *picture) drawChambers() {
	rng := stageRand(*p.o.Seed, stageChambers)
	r := p.wall + 8 + rng.Intn(14)
	for row := range p.o.Chambers {
		size := within(rng, 4, 8)
		every := int(size/0.75) + 1
		last := sixfold.LastChannel(float64(r), size/2+0.5) / every
		for section := range sections {
			for i := -last; i <= last; i++ {
				at := sixfold.Channel(section, i*every, r)
				lit := rng.Float64()
				if !p.Visible(at) || p.touchesBar(section, i*every, r, size) {
					continue
				}
				if near := p.energy(at); near > 0.25 && lit < near {
					ink := sixfold.Ink{Color: secondColor, Shade: sixfold.Dim}
					p.Outline(partDepth, ink, at, size, p.light.Chambers)
					p.Solid(dotDepth, ink, at, 0.4*size, p.light.Chambers)
					continue
				}
				shade := sixfold.Faint
				if row > 1 {
					shade = sixfold.Dead
				}
				p.Outline(partDepth, sixfold.Ink{Color: secondColor, Shade: shade}, at, size, p.light.Chambers)
			}
		}
		r += int(size) + 6 + rng.Intn(16)
	}
}

// touchesBar reports whether a hexagon on a channel of a section would touch a bar.
func (p *picture) touchesBar(section, channel, radius int, size float64) bool {
	for s, cells := range p.bars {
		if s.section != section || cells == 0 {
			continue
		}
		top := float64(p.wall + barGap + 2*cells + 1)
		if math.Abs(float64(s.channel-channel))*0.87 < 0.6*size+1.5 && float64(radius)-size/2 < top+1 {
			return true
		}
	}
	return false
}
