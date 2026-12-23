package stack

import (
	"math"
	"math/rand"
)

// A box is a solid rectangle of cubes. The x axis runs down and to the right on
// the canvas, the y axis runs down and to the left, and the z axis runs up.
type box struct {
	x, y, z    int
	dx, dy, dz int
	// accent reports whether the edges of the box have the accent color.
	accent bool
}

// covers reports whether some part of b lies straight above or below c.
func (b box) covers(c box) bool {
	return b.x < c.x+c.dx && c.x < b.x+b.dx && b.y < c.y+c.dy && c.y < b.y+b.dy
}

// top returns the height of the upper side of b.
func (b box) top() int { return b.z + b.dz }

// plate is one layer of the stack, or one tile of a layer.
type plate struct {
	box
	// level numbers the plates that carry the same plates above them. The levels
	// are in order from bottom to top.
	level int
	kind  kind
	// blocks are the raised parts that stand on the plate.
	blocks []block
}

// variation holds the random choices that shape a structure. They do not depend
// on its size, so that the generator can look for the size that fits.
type variation struct {
	// sizes holds the two side lengths of each plate of a tower, as fractions of
	// the largest side.
	sizes [maxLayerCount][2]float64
	// stepX and stepY are the directions in which stairs climb.
	stepX, stepY int
	turned       bool
}

func newVariation(rng *rand.Rand) variation {
	v := variation{turned: rng.Intn(2) == 0}
	uneven := rng.Intn(2) == 0
	for i := range v.sizes {
		v.sizes[i] = [2]float64{1, 1}
		if uneven && i > 0 {
			v.sizes[i] = [2]float64{0.65 + 0.35*rng.Float64(), 0.65 + 0.35*rng.Float64()}
		}
	}
	// Stairs climb to the side, either straight or away from the viewer.
	steps := [][2]int{{-1, 1}, {1, -1}, {-1, 0}, {0, -1}}
	step := steps[rng.Intn(len(steps))]
	v.stepX, v.stepY = step[0], step[1]
	return v
}

// spread returns the smallest and the largest distance from one layer of a
// structure to the next, as fractions of the size of its largest plate.
func spread(structure string) (least, most float64) {
	switch structure {
	case StructureTower:
		return 0.5, 0.8
	case StructureTiles:
		return 0.6, 0.8
	case StructurePair:
		return 0.42, 0.65
	case StructureSlabs:
		// At a third, the corners of two crossed slabs would almost coincide on the
		// canvas.
		return 0.18, 0.24
	default:
		return 0.34, 0.55
	}
}

const (
	// minSize is the smallest size of a structure, in lattice steps.
	minSize = 20
	// minPlate is the smallest side of a plate.
	minPlate = 8
)

// build returns the plates of a structure without anything on them. The sides of
// its largest plate have size steps, and distance is the height from one layer to
// the next. The plates are in order from bottom to top.
func (v variation) build(structure string, layers, size, distance int) []plate {
	thickness := max(2, size/20)
	var plates []plate
	level := -1
	// add centers a plate at (cx, cy).
	add := func(cx, cy, z int, dx, dy float64) {
		even := func(side float64) int { return max(minPlate, 2*int(math.Round(side*float64(size)/2))) }
		b := box{z: z, dx: even(dx), dy: even(dy), dz: thickness}
		b.x, b.y = cx-b.dx/2, cy-b.dy/2
		plates = append(plates, plate{box: b, level: level})
	}
	for i := range layers {
		z := i * distance
		level++
		switch structure {
		case StructureTower:
			add(0, 0, z, v.sizes[i][0], v.sizes[i][1])
		case StructureTiles:
			if i%2 == 1 && (i < layers-1 || layers == 2) {
				apart := int(math.Round(0.275 * float64(size)))
				for _, c := range [][2]int{{-1, -1}, {1, -1}, {-1, 1}, {1, 1}} {
					add(c[0]*apart, c[1]*apart, z, 0.4, 0.4)
				}
				continue
			}
			side := 1.0
			if i > 0 {
				side = 0.75
			}
			add(0, 0, z, side, side)
		case StructureStairs:
			step := max(2, size/6)
			dx, dy := 0.7, 1.0
			if v.turned {
				dx, dy = dy, dx
			}
			add(i*step*v.stepX, i*step*v.stepY, z, dx, dy)
		case StructurePyramid:
			side := 1 - 0.72*float64(i)/float64(layers-1)
			add(0, 0, z, side, side)
		case StructurePair:
			if i == 0 {
				add(0, 0, z, 1, 1)
				continue
			}
			apart := int(math.Round(0.26 * float64(size)))
			first, second := z, z+distance/4
			if v.turned {
				first, second = second, first
			}
			add(-apart, apart, first, 0.43, 0.43)
			level++
			add(apart, -apart, second, 0.43, 0.43)
		case StructureSlabs:
			dx, dy := 0.34, 1.0
			if (i%2 == 0) == v.turned {
				dx, dy = dy, dx
			}
			add(0, 0, z, dx, dy)
		}
	}
	return plates
}

// extent returns the columns and rows of lattice positions that the boxes cover.
// Twice the row is a whole number.
func extent(boxes []box) (minCol, maxCol, minRow2, maxRow2 int) {
	minCol, minRow2, maxCol, maxRow2 = math.MaxInt, math.MaxInt, math.MinInt, math.MinInt
	for _, b := range boxes {
		minCol = min(minCol, b.x-b.y-b.dy)
		maxCol = max(maxCol, b.x+b.dx-b.y)
		minRow2 = min(minRow2, b.x+b.y-2*b.top())
		maxRow2 = max(maxRow2, b.x+b.dx+b.y+b.dy-2*b.z)
	}
	return minCol, maxCol, minRow2, maxRow2
}

// headroom returns the height of the tallest block that may stand on a plate
// with nothing above it.
func headroom(size int) int { return max(4, size/4) }

// fit returns the largest structure with the given number of layers that fits on
// cols columns and rows rows. It returns nil if there is none.
func (v variation) fit(structure string, layers int, cols, rows float64) []plate {
	fits := func(plates []plate, size int) bool {
		boxes := make([]box, len(plates))
		for i, p := range plates {
			boxes[i] = p.box
			boxes[i].dz += headroom(size)
		}
		minCol, maxCol, minRow2, maxRow2 := extent(boxes)
		return float64(maxCol-minCol) <= cols && float64(maxRow2-minRow2)/2 <= rows
	}
	largest := 2 * int(min(cols, 4*rows)/2)
	for size := largest; size >= minSize; size -= 2 {
		low, high := spread(structure)
		least, most := int(math.Ceil(low*float64(size))), int(high*float64(size))
		plates := v.build(structure, layers, size, least)
		if !fits(plates, size) {
			continue
		}
		// Use the height that remains, but keep the layers together.
		for distance := least + 1; distance <= most; distance++ {
			wider := v.build(structure, layers, size, distance)
			if !fits(wider, size) {
				break
			}
			plates = wider
		}
		return plates
	}
	return nil
}
