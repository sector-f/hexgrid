package city

import (
	"cmp"
	"math"
	"math/rand"
	"slices"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/genutil"
)

// kind is a kind of district.
type kind int

const (
	downtown kind = iota
	housing
	industrial
	data
	park
	kindCount
)

// smallestLot returns the shortest side of a lot in a district of kind k.
func (k kind) smallestLot() int {
	switch k {
	case downtown:
		return 5
	case housing:
		return 6
	}
	return 7
}

// widestBuilding returns the longest side of a building in a district of kind k.
func (k kind) widestBuilding() int {
	switch k {
	case downtown:
		return 12
	case housing:
		return 14
	}
	return 18
}

// district is a rectangle of ground between the highways.
type district struct {
	rect
	kind kind
}

// highway runs along the middle of the gap between two districts. It follows the
// x axis or the y axis from one coordinate to another.
type highway struct {
	alongX   bool
	at       int
	from, to int
}

// points returns the points of the highway on the ground, in order.
func (h highway) points() []point {
	var points []point
	for t := h.from; t <= h.to; t++ {
		if h.alongX {
			points = append(points, point{t, h.at, groundLevel})
		} else {
			points = append(points, point{h.at, t, groundLevel})
		}
	}
	return points
}

// plan is the layout of a city.
type plan struct {
	o         Options
	model     *model
	districts []district
	highways  []highway
	// buildings holds the buildings by their numbers. The first entry stands for
	// the ground.
	buildings []building
	// shift is the offset from a projected point to its position on the canvas.
	shift hexgrid.GridPosition
	// room is the largest height, above the bottom of the model, of a part whose
	// rearmost corner is at x+y = 0. It grows by one for every two steps toward
	// the front.
	room int
}

// The stages of the generator draw their random numbers from different sources,
// so that an option that changes one stage does not change the others.
const (
	stagePlan = iota + 1
	stageKinds
	stageDetails
	// stageDistricts is the stage of the first district, and the others follow it.
	stageDistricts
	// stageLight lies far beyond the stages of the districts.
	stageLight = 1 << 20
)

func stageRand(seed int64, stage int) *rand.Rand {
	return rand.New(rand.NewSource(genutil.AttemptSeed(seed, stage)))
}

// newPlan lays out a city for a canvas that is cols columns of lattice positions
// wide and rows rows high.
func newPlan(o Options, cols, rows float64) *plan {
	p := &plan{o: o, buildings: make([]building, 1)}
	var ground rect
	count := o.DistrictCount
	if o.Layout == LayoutBlock {
		size := min(int(cols/2)-1, int((rows-4)*0.55))
		if size < 10 {
			return nil
		}
		p.model = newModel(size)
		p.room = int(rows) - 3 - size
		ground = rect{2, 2, size - 4, size - 4}
	} else {
		// The ground reaches far enough beyond the canvas that tall buildings
		// below the canvas and streets above it cover all of it.
		size := int(math.Ceil(cols/2+rows)) + o.MaxHeight + 4
		p.model = newModel(size)
		p.room = 128
		ground = rect{0, 0, size, size}
		count = int(min(math.Round(float64(ground.area())*float64(o.DistrictCount)/(cols*rows)), float64(ground.area())))
	}
	p.divide(ground, max(count, 1))
	p.chooseKinds(cols, rows)
	for i := range p.districts {
		p.build(p.districts[i], stageRand(*o.Seed, stageDistricts+i))
	}

	if o.Layout == LayoutBlock {
		p.shift.R = -(p.top() + p.model.size) / 2
	} else {
		p.shift.R = -p.model.size/2 + o.MaxHeight/2
	}
	return p
}

// top returns the row of the highest part of the model.
func (p *plan) top() int {
	top := math.MaxInt
	for x := range p.model.size {
		for y := range p.model.size {
			c := p.model.at(x, y)
			for z := 127; z >= 0; z-- {
				if c.has(z) {
					top = min(top, (x+y)/2-z-1)
					break
				}
			}
		}
	}
	return top
}

// parcel is a part of the ground that divide may still divide. Its edges are the
// coordinates where the highways on its four sides run, or its own sides where
// there is no highway.
type parcel struct {
	rect
	left, right, top, bottom int
}

// divide splits the ground into count districts, or fewer if they would be too
// small, and it puts a highway between each two parts.
func (p *plan) divide(ground rect, count int) {
	rng := stageRand(*p.o.Seed, stagePlan)
	const smallest = 9
	avenue := p.o.StreetWidth + 3
	parcels := []parcel{{ground, ground.x, ground.x + ground.dx, ground.y, ground.y + ground.dy}}
	for len(parcels) < count {
		largest := -1
		for i, c := range parcels {
			if max(c.dx, c.dy) >= 2*smallest+avenue && (largest < 0 || c.area() > parcels[largest].area()) {
				largest = i
			}
		}
		if largest < 0 {
			break
		}
		a := parcels[largest]
		b := a
		alongX := a.dy > a.dx || a.dy == a.dx && rng.Intn(2) == 0
		length := a.dx
		if alongX {
			length = a.dy
		}
		first := max(smallest, int(float64(length-avenue)*(0.3+0.4*rng.Float64())))
		first = min(first, length-avenue-smallest)
		if alongX {
			middle := a.y + first + avenue/2
			p.highways = append(p.highways, highway{true, middle, a.left, a.right})
			b.y, b.dy = a.y+first+avenue, a.dy-first-avenue
			a.dy = first
			a.bottom, b.top = middle, middle
		} else {
			middle := a.x + first + avenue/2
			p.highways = append(p.highways, highway{false, middle, a.top, a.bottom})
			b.x, b.dx = a.x+first+avenue, a.dx-first-avenue
			a.dx = first
			a.right, b.left = middle, middle
		}
		parcels[largest] = a
		parcels = append(parcels, b)
	}
	for _, c := range parcels {
		p.districts = append(p.districts, district{rect: c.rect})
	}
}

// chooseKinds gives each district a kind. The shares of the ground that the
// kinds cover follow the weights as closely as the sizes of the districts allow.
func (p *plan) chooseKinds(cols, rows float64) {
	rng := stageRand(*p.o.Seed, stageKinds)
	weights := p.o.weights()
	total := 0
	for _, w := range weights {
		total += w
	}
	// Districts outside the canvas do not count toward the shares.
	area := make([]float64, len(p.districts))
	var sum float64
	for i, d := range p.districts {
		area[i] = 0.01 * float64(d.area())
		for x := d.x; x < d.x+d.dx; x++ {
			for y := d.y; y < d.y+d.dy; y++ {
				q := x - y
				r := float64(x+y-p.model.size) / 2
				if p.o.Layout == LayoutPage {
					r += float64(p.o.MaxHeight/2 - groundLevel)
				}
				if p.o.Layout == LayoutBlock || math.Abs(float64(q)) < cols/2 && math.Abs(r) < rows/2 {
					area[i]++
				}
			}
		}
		sum += area[i]
	}
	// The districts lie on a line in random order, each as long as its area. The
	// kinds lie on the same line, each as long as its share, and the line starts
	// at a random place. A district gets the kind that lies at its middle.
	at := rng.Float64() * sum
	for _, i := range rng.Perm(len(p.districts)) {
		middle := math.Mod(at+area[i]/2, sum) / sum * float64(total)
		at += area[i]
		for k, w := range weights {
			if w == 0 {
				continue
			}
			p.districts[i].kind = kind(k)
			if middle < float64(w) {
				break
			}
			middle -= float64(w)
		}
	}
}

// lots divides a district into the lots of its buildings.
func (p *plan) lots(d district, rng *rand.Rand) []rect {
	want := between(rng, p.o.MinBuildings, p.o.MaxBuildings)
	smallest, street := d.kind.smallestLot(), p.o.StreetWidth
	lots := []rect{d.rect}
	for len(lots) < want {
		largest := -1
		for i, l := range lots {
			if max(l.dx, l.dy) >= 2*smallest+street && (largest < 0 || l.area() > lots[largest].area()) {
				largest = i
			}
		}
		if largest < 0 {
			break
		}
		a := lots[largest]
		b := a
		cut := func(length int) int {
			c := between(rng, length*3/10, length*7/10)
			return min(max(c, smallest), length-street-smallest)
		}
		if a.dx > a.dy || a.dx == a.dy && rng.Intn(2) == 0 {
			c := cut(a.dx)
			a.dx, b.x, b.dx = c, a.x+c+street, a.dx-c-street
		} else {
			c := cut(a.dy)
			a.dy, b.y, b.dy = c, a.y+c+street, a.dy-c-street
		}
		lots[largest] = a
		lots = append(lots, b)
	}
	for i, l := range lots {
		dx := min(l.dx, d.kind.widestBuilding()-rng.Intn(3))
		dy := min(l.dy, d.kind.widestBuilding()-rng.Intn(3))
		lots[i] = rect{l.x + rng.Intn(l.dx-dx+1), l.y + rng.Intn(l.dy-dy+1), dx, dy}
	}
	// The buildings go up around a random point, nearest first.
	cx, cy := d.x+rng.Intn(d.dx), d.y+rng.Intn(d.dy)
	distance := func(l rect) int {
		x, y := 2*l.x+l.dx-2*cx, 2*l.y+l.dy-2*cy
		return x*x + y*y
	}
	slices.SortStableFunc(lots, func(a, b rect) int { return cmp.Compare(distance(a), distance(b)) })
	return lots
}

// between returns a random integer from low to high.
func between(rng *rand.Rand, low, high int) int {
	if high <= low {
		return low
	}
	return low + rng.Intn(high-low+1)
}
