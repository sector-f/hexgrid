package kowloon

import (
	"math"
	"math/rand"
	"slices"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/genutil"
)

// rect is an area of the ground.
type rect struct{ x0, y0, x1, y1 int }

func (r rect) overlaps(o rect) bool {
	return r.x0 < o.x1 && o.x0 < r.x1 && r.y0 < o.y1 && o.y0 < r.y1
}

// town is the neighborhood that the picture shows.
type town struct {
	*space
	o        Options
	place    string
	alphabet alphabet
	words    *vocabulary

	// far is a distance that lies beyond the edges of the canvas, and sky is the
	// height of a wall whose top lies above the canvas.
	far, sky int
	walls    []side
	// mainWalls is the number of walls that have hanging signs, which come first in
	// walls. innerWall is the index of the wall of a side alley, or 0.
	mainWalls, innerWall int
	roofs                []roof
	// dist returns how far a point of the ground is from the walls, and how far
	// along them. It is nil if the picture shows no ground.
	dist func(x, y int) (int, int)
	// cityBehind reports whether a skyline rises where x is below 0. The ground there
	// is not a part of the place.
	cityBehind bool
	// road reports whether there is a road with traffic.
	road bool
	// keepOff reports whether a point is no place to stand on. It can be nil.
	keepOff func(x, y int) bool
	// used holds the areas of the ground where something stands.
	used []rect

	// signShapes holds the outlines of the signs. landmarks holds the outlines of
	// what no sign may cover, and traffic those of what nothing in the street may
	// cover.
	signShapes, landmarks, traffic []shape

	vans []van
	// crossing is where the zebra crossing starts, on the middle of the road.
	crossing *v3
	// red is the color of tail lights and of the temple.
	red       int
	lastColor int

	signCount, shopCount, litWindows int
}

// camera is where the origin of a place is in the picture, as fractions of half a
// canvas with the usual height: to the right of its center and below it. On a low
// canvas, the origin is at most ground half canvases above the bottom.
type camera struct {
	right, down, ground float64
	// front is how far below the origin the things in front of the walls reach, in half
	// rows. On a high canvas, this point stays where it is on a usual one, so that the
	// picture shows more of the walls instead of an empty field in front.
	front float64
}

// usualRows is the height of a canvas, in half rows from its center to its edges, that
// suits the positions of the cameras.
const usualRows = 168

// origin returns where the origin is on a canvas of the given size. A lower canvas
// shows less of the walls, but almost as much of the ground, because the places need
// the room.
func (c camera) origin(w, h int) (int, int) {
	size := float64(h) / usualRows
	ground := usualRows * (1 - c.down)
	if size < 1 {
		ground = min(ground*math.Pow(size, 0.3), c.ground*float64(h))
	} else {
		front := min(c.front, ground)
		ground = front + (ground-front)*size
	}
	x, y := int(c.right*float64(w)), h-int(ground)
	return x, y + (x+y)&1
}

var cameras = map[string]camera{
	PlaceAlley:        {0, 0.28, 1.15, 75},
	PlaceMarket:       {0, 0, 1.15, 100},
	PlaceCourtyard:    {0, 0.12, 1.15, 120},
	PlaceCanal:        {0, 0.02, 1.15, 110},
	PlaceRailway:      {0.2, -0.06, 1.15, 110},
	PlaceStairs:       {-0.15, 0.12, 1.15, 100},
	PlaceSideAlley:    {0, 0.25, 0.85, 96},
	PlaceInsideCorner: {0, 0.3, 1.15, 100},
	PlaceStreetCorner: {0, 0.45, 0.7, 96},
	PlaceCutaway:      {0.12, 0.98, 1.15, 0},
}

// usualView is how much of a wall is visible above the origin on a canvas with the
// default size. The heights of the low buildings suit it.
const usualView = 109

// visible scales a height that suits the default canvas to the canvas.
func (t *town) visible(height int) int {
	return height * max(60, (t.v0+t.h)/2) / usualView
}

// newTown lays out the place.
func newTown(o Options, place string, cells []hexgrid.GridPosition, w, h int) *town {
	rng := stageRand(*o.Seed, stageLayout)
	mirrored := rng.Intn(2) == 1
	c0, v0 := cameras[place].origin(w, h)
	t := &town{
		space: &space{art: newArt(cells, w, h, mirrored), rng: rng, c0: c0, v0: v0},
		o:     o, place: place,
		alphabet: newAlphabet(stageRand(*o.Seed, stageAlphabet)),
		words:    newVocabulary(o.Words, stageRand(*o.Seed, stageWords)),
		far:      max(150, w+h+20),
		sky:      (v0+h)/2 + w/2 + 20,
		red:      reddest(o.colors()),
	}
	if place == PlaceCutaway { // it has no ground in front
		t.cutaway()
		return t
	}
	t.mainWalls = 4
	ground := t.add(v3{-t.far, -t.far, -1}, v3{t.far, t.far, 0}, mark{base, edges, 0.1})
	ground.wet = true
	switch place {
	case PlaceAlley:
		t.alley()
	case PlaceMarket:
		t.square(t.lowHeight(3, 2))
		t.market()
	case PlaceCourtyard:
		t.square(t.lowHeight(4, 2))
		t.temple(v3{22, 20, 0})
		t.gate(v3{24, 76, 0})
	case PlaceCanal:
		t.square(t.lowHeight(3, 2))
		t.canal()
	case PlaceRailway:
		t.square(t.lowHeight(3, 2))
		t.road = true
		t.railway()
	case PlaceStairs:
		t.stairs()
	case PlaceSideAlley:
		t.sideAlley()
	case PlaceInsideCorner:
		t.square(t.lowHeight(3, 3))
		t.road = true
	case PlaceStreetCorner:
		t.streetCorner()
	}
	t.hangSigns(o.SignCount, signGap)
	for _, w := range t.walls {
		t.build(w)
	}
	if t.road {
		t.addTraffic()
	}
	if place == PlaceStairs {
		t.furnishSquare(20, stairWidth+18, 5)
	}
	t.addProps()
	for _, r := range t.roofs {
		t.furnish(r)
	}
	return t
}

// draw draws everything that is visible.
func (t *town) draw() {
	t.look()
	t.drawBulbs()
	for _, paint := range t.first {
		paint()
	}
	t.drawEdges()
	for _, paint := range t.paint {
		paint()
	}
	t.settle() // the aerials depend on the lit windows
	for _, paint := range slices.Concat(t.aerials, t.last) {
		paint()
	}
	if t.dist != nil {
		t.painting = none
		t.drawGround()
	}
	t.settle()
}

// lowHeight returns the height of a low building, which has at least the given number
// of floors above the shops on the default canvas.
func (t *town) lowHeight(floors, spread int) int {
	floors += t.rng.Intn(spread)
	return shopHeight + storey*max(2, int(math.Round(float64(t.visible(floors*100))/100)))
}

// anyColor returns a random color of the signs.
func (t *town) anyColor() int { return accent + t.rng.Intn(colorCount-1) }

// signColor returns a random color of the signs other than the color of the lamps.
func (t *town) signColor() int { return accent + t.rng.Intn(colorCount-2) }

// pick returns a random color of the signs that differs from the last one.
func (t *town) pick() int {
	color := t.anyColor()
	for color == t.lastColor {
		color = t.anyColor()
	}
	t.lastColor = color
	return color
}

// reserve keeps the signs away from the picture of a box.
func (t *town) reserve(lo, hi v3) { t.landmarks = append(t.landmarks, shapeOf(lo, hi)) }

// keep keeps the street furniture away from an area of the ground.
func (t *town) keep(r rect) { t.used = append(t.used, r) }

func (t *town) isUsed(r rect) bool {
	for _, o := range t.used {
		if r.overlaps(o) {
			return true
		}
	}
	return false
}

// insideDist is the distance from two walls that meet behind the ground.
func insideDist(x, y int) (int, int) {
	if x > y {
		return y, x
	}
	return x, y
}

// square puts a tall wall and a low one behind the ground, with the city behind the
// low one.
func (t *town) square(low int) {
	t.dist = insideDist
	t.skyline(low)
	t.walls = []side{
		{s: t.space, onY: true, len: t.far, top: t.sky, base: level, corner: 10},
		{s: t.space, len: t.far, top: low, base: level, corner: 10},
	}
}

func (t *town) alley() {
	const in, long = 24, 28
	far, s, rng := t.far, t.space, t.rng
	s.addPlain(v3{-far, -far, 0}, v3{long - 4, -4, t.sky})
	s.addPlain(v3{-far, -far, 0}, v3{-4, long - 4, t.sky})
	t.dist = func(x, y int) (int, int) {
		if x >= long && x > y {
			return y + in, x
		}
		if y >= long && y > x {
			return x + in, y
		}
		return insideDist(x, y)
	}
	// Shacks on the other side of the alley.
	for i := 0; 40+i*21 < far; i++ {
		if t.seen(v3{40 + i*21, 32, 0}, -15) {
			t.shack(40+i*21, 22, 15, 10)
		}
		if t.seen(v3{32, 40 + i*21, 0}, -15) {
			t.shack(22, 40+i*21, 11, 14)
		}
	}
	t.table(29, 29)
	// Cables, lanterns, and laundry across the alley.
	for i := 0; i < 6 || 24+i*15 < (t.v0+t.h)/2; i++ {
		at, z := 14+rng.Intn(10), 24+i*15+rng.Intn(6)
		n := 1 + rng.Intn(3)
		s.later(func() {
			for j := range n {
				s.line3(mark{base, details, 0.5}, v3{at + j, 0, z}, v3{at + j, at + j, z}, v3{0, at + j, z})
			}
		})
		if i < 3 {
			color := t.pick()
			for a := 5; a < at; a += 7 {
				t.lantern(color, v3{at, a, z}, 6)
				t.lantern(color, v3{a, at, z}, 6)
			}
		}
	}
	t.walls = []side{
		{s: s, onY: true, len: long, top: t.sky, base: level, corner: 10},
		{s: s, len: long, top: t.sky, base: level, corner: 10},
		{s: s, onY: true, o: v3{long, -in, 0}, len: far, top: t.sky, base: level, corner: 10},
		{s: s, o: v3{-in, long, 0}, len: far, top: t.sky, base: level, corner: 10},
		{s: s, o: v3{long, -in, 0}, len: in, top: t.sky, base: level, corner: 10},
		{s: s, onY: true, o: v3{-in, long, 0}, len: in, top: t.sky, base: level, corner: 10},
	}
}

const (
	// stairWidth is the width of the stairs. Each flight has flightSteps steps, and
	// with the landing below it, it is flightLength long. The flights rise to
	// stairRise.
	stairWidth   = 11
	flightSteps  = 8
	flightLength = 25
	stairRise    = 24
	landing      = 10
)

// stairLevel returns the height of the stairs at x.
func stairLevel(x int) int {
	if x < landing {
		return stairRise
	}
	flight, along := (x-landing)/flightLength, (x-landing)%flightLength
	return max(0, stairRise-flightSteps*flight-min(flightSteps, along/2+1))
}

func (t *town) stairs() {
	s, far := t.space, t.far
	for x := 0; x < far && stairLevel(x) > 0; {
		to := x + 1
		for stairLevel(to) == stairLevel(x) {
			to++
		}
		lo, hi := v3{x, 0, 0}, v3{to, stairWidth, stairLevel(x)}
		s.addPlain(lo, hi).wet = true
		t.reserve(lo, hi)
		x = to
	}
	low := stairRise + t.lowHeight(2, 3)
	t.skyline(low)
	t.walls = []side{
		{s: s, onY: true, len: far, top: t.sky, base: stairLevel, corner: 10, section: flightLength},
		{s: s, len: stairWidth, top: low, base: func(int) int { return stairRise }, corner: 10},
		{s: s, o: v3{0, stairWidth, 0}, len: far, top: low, base: level},
	}
	// A lamppost on each landing.
	for i := range 4 {
		x := landing/2 + i*flightLength
		if i > 0 {
			x++
		}
		color := t.anyColor()
		p := v3{x, stairWidth - 2, stairLevel(x)}
		s.shine(p.up(13), color, 14)
		s.bulb(color, p.up(13))
		s.later(func() {
			m := mark{color, lamps, 0.7}
			s.line3(m, p, p.up(12))
			for _, z := range []int{0, 11} { // the foot and a crossbar
				s.line3(m, p.add(v3{-1, 0, z}), p.add(v3{1, 0, z}))
			}
		})
	}
	// Arches below the steps.
	for x := 4; stairLevel(x+8) >= 12; x += 13 {
		f := face{v3{x, stairWidth, 0}, v3{1, 0, 0}, 8, 10}
		color := t.anyColor()
		s.shine(v3{x + 4, stairWidth + 2, 4}, color, 12)
		s.later(func() {
			s.rect(mark{color, shops, 0.6}, f, 0, 0, 8, 9)
			s.fill(mark{color, shops, 0.4}, f, 1, 1, 7, 8, 0.5)
		})
	}
	t.dist = func(x, y int) (int, int) {
		if y < stairWidth { // nothing stands on the stairs
			return -1, 0
		}
		if x > y-stairWidth {
			return y - stairWidth, x
		}
		return x, y
	}
}

func (t *town) sideAlley() {
	const gap, deep, low = 28, 74, shopHeight + 3
	s, far := t.space, t.far
	t.road = true
	t.innerWall = 1
	t.walls = []side{
		{s: s, onY: true, o: v3{-far, 0, 0}, len: far - gap/2, top: t.sky, base: level},
		{s: s, o: v3{-gap / 2, -deep, 0}, len: deep, top: t.sky, base: level, corner: 10},
		{s: s, onY: true, o: v3{gap / 2, 0, 0}, len: far, top: low, base: level},
		{s: s, onY: true, o: v3{gap/2 + 3, -36, 0}, len: far, top: low + storey, base: level},
		{s: s, onY: true, o: v3{-gap / 2, -deep, 0}, len: far, top: low + storey*max(5, t.visible(500)/100), base: level, corner: 10},
	}
	s.addPlain(v3{-far, -deep, 0}, v3{-gap/2 - 4, -4, t.sky})
	s.addPlain(v3{gap / 2, -30, 0}, v3{far, -4, low})
	t.roofs = append(t.roofs, roof{rect{gap / 2, -29, far, -15}, low})
	// Bridges between the houses.
	for i, y := range []int{-30, -52} {
		z, color := low+8+i*storey, t.anyColor()
		s.newObject()
		s.addPlain(v3{-gap / 2, y - 6, z}, v3{gap / 2, y, z + 9})
		f := face{v3{-gap / 2, y, z}, v3{1, 0, 0}, gap, 9}
		s.later(func() {
			for u := 2; u+4 < gap; u += 6 {
				s.rect(mark{color, windows, 0.45}, f, u, 3, u+4, 7)
				s.fill(mark{color, windows, 0.45}, f, u+1, 4, u+3, 6, 0.5)
			}
		})
		s.shine(v3{0, y + 4, z}, color, 14)
	}
	for y := -10; y > -deep; y -= 14 { // lamps across the alley
		color := t.anyColor()
		s.shine(v3{-4, y, 14}, color, 24)
		s.bulb(color, v3{0, y, 17})
		s.later(func() {
			s.line3(mark{base, details, 0.5}, v3{-gap / 2, y, 20}, v3{0, y, 20}, v3{0, y, 18})
		})
	}
	t.dist = func(x, y int) (int, int) { return y, x + far }
}

func (t *town) streetCorner() {
	const gap = 16
	s, far, rng := t.space, t.far, t.rng
	t.road = true
	long := 36 + rng.Intn(10)
	h, next := t.lowHeight(6, 3), t.lowHeight(4, 3)
	t.walls = []side{
		{s: s, onY: true, o: v3{-long, 0, 0}, len: long, top: h, base: level},
		{s: s, o: v3{0, -long, 0}, len: long, top: h, base: level},
		{s: s, onY: true, o: v3{-far, 0, 0}, len: far - long - gap, top: next + storey, base: level},
		{s: s, o: v3{-long - gap, -40, 0}, len: 40, top: next + storey, base: level},
		{s: s, o: v3{0, -far, 0}, len: far - long - gap, top: next, base: level},
		{s: s, onY: true, o: v3{-40, -long - gap, 0}, len: 40, top: next, base: level},
	}
	s.addPlain(v3{-long, -long, 0}, v3{-3, -3, h})
	t.roofs = append(t.roofs, roof{rect{-long, -long, -14, -14}, h})
	s.addPlain(v3{-far, -40, 0}, v3{-long - gap - 3, -3, next + storey})
	s.addPlain(v3{-40, -far, 0}, v3{-3, -long - gap - 3, next})
	t.dist = func(x, y int) (int, int) {
		if x > y {
			return x, far + y
		}
		return y, far + x
	}
}

// Every stage of the generation has its own random numbers, so that a change to one
// does not affect the others.
const (
	stagePlace = iota
	stageLayout
	stageAlphabet
	stageWords
)

func stageRand(seed int64, stage int) *rand.Rand {
	return rand.New(rand.NewSource(genutil.AttemptSeed(seed, stage)))
}
