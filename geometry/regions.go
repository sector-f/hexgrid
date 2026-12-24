package geometry

import (
	"cmp"
	"fmt"
	"image/color"
	"math"
	"slices"
	"strings"

	svgo "github.com/ajstarks/svgo"

	"github.com/sector-f/hexgrid/internal/coloring"
)

// Region is a set of grid cells that belong to one part of a design. Tiles.Style
// selects how the renderer draws it.
type Region struct {
	// Color is a hex color or a CSS color name.
	Color string
	// Cells lists the cells of the region. A cell belongs to one region at most.
	Cells []RegionCell
	// Dimming is how much of its light the region lacks, from 0 to 1. Only
	// RenderLight uses it.
	Dimming float64
}

// RegionCell is one cell of a Region. Q and R count the cell's steps from the
// center of the canvas along the axes that gridgeom.GridAxes describes.
type RegionCell struct {
	Q, R int
	// Level is how strongly the cell shows the color of the region, from 0 to 1.
	Level float64
}

const (
	// regionMosaicStrength is how far a tile of TileStyleRegions moves from
	// Tiles.Color toward the color of its region at a level of 1.
	regionMosaicStrength = 0.42
	// regionMosaicVariation is the part of Tiles.Variation that
	// TileStyleRegions uses.
	regionMosaicVariation = 1.0 / 3
	// regionFade is the brightness of a cell relative to that of its neighbor
	// one step closer to the border of the region.
	regionFade = 0.62
	// regionLineScale is the width of the scan lines and the borders as a
	// fraction of the pitch.
	regionLineScale = 0.045
	// maxRegionLineRatio limits the width of the scan lines and the borders to
	// a multiple of the thinnest lines of the design. On a coarse grid, they
	// would otherwise be much thicker than the traces and hide them.
	maxRegionLineRatio = 2
	// regionBorderOpacity is the opacity of the borders.
	regionBorderOpacity = 0.8
	// regionBlurScale is the blur radius of the borders as a fraction of the
	// pitch.
	regionBlurScale = 0.12
	// scanDirections is the number of directions of scan lines. Each follows
	// one of the three axes of the grid.
	scanDirections = 3
	// opacitySteps is the number of different opacities. The renderer draws
	// everything with the same color and opacity as one path.
	opacitySteps = 32

	regionGlowFilterID = "region-glow"
)

// cellNeighbors holds the steps from a grid cell to its neighbors. The first
// three are the directions of the scan lines, in order.
var cellNeighbors = [6][2]int{{1, 0}, {0, 1}, {-1, 1}, {-1, 0}, {0, -1}, {1, -1}}

// ValidateTileColor returns an error if s is not a color that the tiles can
// use, which is a hex color or a CSS color name.
func ValidateTileColor(s string) error {
	_, err := parseColor(s)
	return err
}

// regionCell is a cell that the canvas shows.
type regionCell struct {
	gridCell
	region int // the index of the cell's region, or -1
	level  float64
	// depth is the distance from the border of the region, counted from 1. It
	// is 0 if no border of the region is on the canvas.
	depth int
}

// regionMap holds the cells that the canvas shows and the regions they are in.
type regionMap struct {
	cells []*regionCell
	at    map[[2]int]*regionCell
}

func newRegionMap(scene Scene, radius float64) regionMap {
	type member struct {
		region int
		level  float64
	}
	members := map[[2]int]member{}
	for i, region := range scene.Regions {
		for _, c := range region.Cells {
			members[[2]int{c.Q, c.R}] = member{i, min(1, max(0, c.Level))}
		}
	}
	m := regionMap{at: map[[2]int]*regionCell{}}
	for _, g := range tileCells(scene, radius) {
		c := &regionCell{gridCell: g, region: -1}
		if found, ok := members[[2]int{g.q, g.r}]; ok {
			c.region, c.level = found.region, found.level
		}
		m.cells = append(m.cells, c)
		m.at[[2]int{g.q, g.r}] = c
	}
	return m
}

// neighbor returns the neighbor of c in one of the directions of
// cellNeighbors, or nil if the canvas does not show it.
func (m regionMap) neighbor(c *regionCell, direction int) *regionCell {
	d := cellNeighbors[direction]
	return m.at[[2]int{c.q + d[0], c.r + d[1]}]
}

// measureDepths sets the depth of every cell.
func (m regionMap) measureDepths() {
	var frontier []*regionCell
	for _, c := range m.cells {
		for d := range cellNeighbors {
			if n := m.neighbor(c, d); n != nil && n.region != c.region {
				c.depth = 1
				frontier = append(frontier, c)
				break
			}
		}
	}
	for len(frontier) > 0 {
		var next []*regionCell
		for _, c := range frontier {
			for d := range cellNeighbors {
				if n := m.neighbor(c, d); n != nil && n.region == c.region && n.depth == 0 {
					n.depth = c.depth + 1
					next = append(next, n)
				}
			}
		}
		frontier = next
	}
}

// directions returns the direction of the scan lines of each region. Regions
// that touch get different directions where possible.
func (m regionMap) directions(count int) []int {
	touching := map[[2]int]bool{}
	for _, c := range m.cells {
		for d := range cellNeighbors {
			if n := m.neighbor(c, d); n != nil {
				touching[[2]int{c.region, n.region}] = true
			}
		}
	}
	return coloring.Greedy(count, scanDirections, func(a, b int) bool { return touching[[2]int{a, b}] })
}

// drawRegionMosaic draws the tiles of TileStyleRegions.
func drawRegionMosaic(canvas *svgo.SVG, scene Scene) {
	t := scene.Tiles
	t.Variation *= regionMosaicVariation
	base, err := parseColor(t.Color)
	if err != nil {
		return
	}
	tints := make([]color.RGBA, len(scene.Regions))
	for i, region := range scene.Regions {
		if tints[i], err = parseColor(region.Color); err != nil {
			return
		}
	}
	paths := newPathSet[string]()
	shades := map[string][mosaicShades]string{}
	for _, c := range newRegionMap(scene, t.Radius).cells {
		mixed := base
		if c.region >= 0 {
			share := regionMosaicStrength * math.Round(c.level*opacitySteps) / opacitySteps
			mixed = mixRGBA(base, tints[c.region], share)
		}
		t.Color = fmt.Sprintf("#%02x%02x%02x", mixed.R, mixed.G, mixed.B)
		if _, ok := shades[t.Color]; !ok {
			shades[t.Color], _ = t.shades()
		}
		writeHexagon(paths.path(shades[t.Color][t.shadeOf(c.q, c.r)]), c.center, t.Radius, scene.Orientation)
	}
	canvas.Group(`id="background-tiles"`, `stroke="none"`)
	for _, fill := range paths.keys {
		canvas.Path(paths.path(fill).String(), fmt.Sprintf(`fill="%s"`, fill))
	}
	canvas.Gend()
}

// mixRGBA returns the color that lies the given share of the way from a to b.
func mixRGBA(a, b color.RGBA, share float64) color.RGBA {
	mix := func(a, b uint8) uint8 {
		return uint8(math.Round(float64(a) + share*(float64(b)-float64(a))))
	}
	return color.RGBA{R: mix(a.R, b.R), G: mix(a.G, b.G), B: mix(a.B, b.B), A: 255}
}

// pathSet collects the data of several paths and remembers their order.
type pathSet[K comparable] struct {
	keys  []K
	paths map[K]*strings.Builder
}

func newPathSet[K comparable]() *pathSet[K] {
	return &pathSet[K]{paths: map[K]*strings.Builder{}}
}

func (s *pathSet[K]) path(key K) *strings.Builder {
	if s.paths[key] == nil {
		s.paths[key] = &strings.Builder{}
		s.keys = append(s.keys, key)
	}
	return s.paths[key]
}

// ink is the color of a region at one of the opacity steps.
type ink struct {
	region, opacity int
}

func inkOf(region int, opacity float64) ink {
	return ink{region, int(math.Round(min(1, max(0, opacity)) * opacitySteps))}
}

func writeSegment(path *strings.Builder, a, b Point) {
	fmt.Fprintf(path, "M%d %dL%d %d", userUnits(a.X), userUnits(a.Y), userUnits(b.X), userUnits(b.Y))
}

// drawRegionLight draws the tiles of TileStyleShield and TileStyleHolo. It
// draws translucent light in the colors of the regions, so that the background
// shows through.
func drawRegionLight(canvas *svgo.SVG, scene Scene) {
	pitch := scene.Grid.Pitch
	radius := pitch / math.Sqrt(3)
	holo := scene.Tiles.Style == TileStyleHolo

	m := newRegionMap(scene, radius)
	m.measureDepths()
	directions := m.directions(len(scene.Regions))

	fills, borders := newPathSet[ink](), newPathSet[ink]()
	scan := scanLines{scene: scene, radius: radius, parts: map[scanLine][]scanPart{}}
	broken := map[*regionCell]damage{}
	for _, c := range m.cells {
		if c.region < 0 {
			continue
		}
		fade := math.Pow(regionFade, float64(max(1, c.depth)-1))
		if c.depth == 0 {
			fade = 0
		}
		if !holo {
			writeHexagon(fills.path(inkOf(c.region, 0.05+0.42*fade*(0.35+0.65*c.level))), c.center, 0.96*radius, scene.Orientation)
			continue
		}

		// Some light remains in the middle of a large region.
		fade = 0.22 + 0.78*fade
		direction := directions[c.region]
		state := scene.Tiles.damageOf(c.q, c.r, direction)
		broken[c] = state
		fill := 0.03 + 0.24*fade*(0.35+0.65*c.level)
		line := 0.12 + 0.55*fade*(0.45+0.55*c.level)
		// A stronger cell has more lines.
		perCell := []int{2, 3, 4, 4}[min(3, int(c.level*4))]
		switch state {
		case damageDark:
			continue
		case damageHot:
			writeHexagon(fills.path(inkOf(c.region, 0.26+0.24*c.level)), c.center, 0.9*radius, scene.Orientation)
			continue
		case damageFaint:
			fill, line, perCell = fill/2, line*0.7, 1
		}
		writeHexagon(fills.path(inkOf(c.region, fill)), c.center, radius, scene.Orientation)
		scan.add(c, direction, perCell, inkOf(c.region, line))
	}

	for _, c := range m.cells {
		for d := range scanDirections {
			n := m.neighbor(c, d)
			if n == nil || n.region == c.region {
				continue
			}
			// The stronger of the two cells owns the border between them.
			owner := c
			if c.region < 0 || n.region >= 0 && n.level > c.level {
				owner = n
			}
			if broken[owner] == damageDark {
				continue
			}
			// The border is the side that the two hexagons share.
			middle := Point{X: (c.center.X + n.center.X) / 2, Y: (c.center.Y + n.center.Y) / 2}
			along := Point{X: -(n.center.Y - c.center.Y) / pitch * radius / 2, Y: (n.center.X - c.center.X) / pitch * radius / 2}
			writeSegment(borders.path(inkOf(owner.region, regionBorderOpacity)),
				Point{X: middle.X - along.X, Y: middle.Y - along.Y}, Point{X: middle.X + along.X, Y: middle.Y + along.Y})
		}
	}

	lineWidth := min(regionLineScale*pitch, maxRegionLineRatio*min(scene.TraceStrokeWidth, scene.ComponentStrokeWidth))
	width := fmt.Sprintf(`stroke-width="%s"`, formatFloat(math.Round(lineWidth*unitsPerInch*100)/100))
	draw := func(set *pathSet[ink], attribute string) {
		for _, key := range set.keys {
			region := scene.Regions[key.region]
			paint, _ := scene.dimmed(region.Color, region.Dimming)
			c, err := parseColor(paint)
			if err != nil {
				continue
			}
			canvas.Path(set.path(key).String(), fmt.Sprintf(`%s="#%02x%02x%02x"`, attribute, c.R, c.G, c.B),
				fmt.Sprintf(`%s-opacity="%s"`, attribute, formatFloat(math.Round(float64(key.opacity)/opacitySteps*1000)/1000)))
		}
	}
	canvas.Group(`id="background-tiles"`, fmt.Sprintf(`opacity="%s"`, formatFloat(scene.Tiles.Opacity)))
	canvas.Group(`stroke="none"`)
	draw(fills, "fill")
	canvas.Gend()
	if holo {
		canvas.Group(`id="background-scan-lines"`, `fill="none"`, width)
		draw(scan.paths(), "stroke")
		canvas.Gend()
	}
	borderAttributes := []string{`id="background-borders"`, `fill="none"`, width, `stroke-linecap="round"`}
	if !scene.lightOnly {
		borderAttributes = append(borderAttributes, fmt.Sprintf(`filter="url(#%s)"`, regionGlowFilterID))
	}
	canvas.Group(borderAttributes...)
	draw(borders, "stroke")
	canvas.Gend()
	canvas.Gend()
}

// tileDefinitions returns the <defs> element that holds the filter of the
// region borders, or an empty string if the tiles do not use it.
func tileDefinitions(scene Scene) string {
	if scene.lightOnly || scene.Tiles.Style != TileStyleShield && scene.Tiles.Style != TileStyleHolo {
		return ""
	}
	return "<defs>" + glowFilter(scene, regionGlowFilterID, Layer{GlowBlurRadius: regionBlurScale * scene.Grid.Pitch, GlowOpacity: 1}) + "</defs>"
}

// scanLine identifies one scan line of a region. The lines of a cell that has
// perCell lines are 1/perCell of the pitch apart.
type scanLine struct {
	region, direction, perCell, index int
}

// scanPart is the part of a scan line that crosses one cell, measured along the
// line.
type scanPart struct {
	from, to float64
	ink      ink
}

// scanLines collects the parts of the scan lines, so that paths can join the
// parts of neighboring cells.
type scanLines struct {
	scene  Scene
	radius float64
	parts  map[scanLine][]scanPart
}

// axes returns the direction of the scan lines and the direction across them.
func (s scanLines) axes(direction int) (along, across Point) {
	angle := OrientationBaseAngle(s.scene.Orientation) + float64(direction)*math.Pi/scanDirections
	return Point{X: math.Cos(angle), Y: math.Sin(angle)}, Point{X: -math.Sin(angle), Y: math.Cos(angle)}
}

// add adds the lines that cross a cell. The lines have fixed places on the
// canvas, so they continue from one cell to the next.
func (s scanLines) add(c *regionCell, direction, perCell int, ink ink) {
	along, across := s.axes(direction)
	project := func(p Point) (float64, float64) {
		x, y := p.X-s.scene.Width/2, p.Y-s.scene.Height/2
		return x*along.X + y*along.Y, x*across.X + y*across.Y
	}
	spacing := s.scene.Grid.Pitch / float64(perCell)
	vertices := HexVertices(c.center.X, c.center.Y, s.radius, s.scene.Orientation)
	_, middle := project(c.center)
	for k := int(math.Floor((middle-s.radius)/spacing - 0.5)); float64(k) <= (middle+s.radius)/spacing; k++ {
		at := (float64(k) + 0.5) * spacing
		from, to := math.Inf(1), math.Inf(-1)
		for i := range vertices {
			t0, a := project(vertices[i])
			t1, b := project(vertices[(i+1)%len(vertices)])
			if (a < at) != (b < at) {
				t := t0 + (at-a)/(b-a)*(t1-t0)
				from, to = min(from, t), max(to, t)
			}
		}
		if to > from {
			key := scanLine{c.region, direction, perCell, k}
			s.parts[key] = append(s.parts[key], scanPart{from, to, ink})
		}
	}
}

// paths joins the parts that touch and have the same ink, and it returns the
// resulting lines.
func (s scanLines) paths() *pathSet[ink] {
	// Rounding can move the ends of two parts that touch slightly apart.
	const gap = 1e-6
	keys := make([]scanLine, 0, len(s.parts))
	for key := range s.parts {
		keys = append(keys, key)
	}
	slices.SortFunc(keys, func(a, b scanLine) int {
		return cmp.Or(cmp.Compare(a.region, b.region), cmp.Compare(a.perCell, b.perCell), cmp.Compare(a.index, b.index))
	})
	result := newPathSet[ink]()
	for _, key := range keys {
		along, across := s.axes(key.direction)
		at := (float64(key.index) + 0.5) * s.scene.Grid.Pitch / float64(key.perCell)
		point := func(t float64) Point {
			return Point{X: s.scene.Width/2 + t*along.X + at*across.X, Y: s.scene.Height/2 + t*along.Y + at*across.Y}
		}
		parts := s.parts[key]
		slices.SortFunc(parts, func(a, b scanPart) int { return cmp.Compare(a.from, b.from) })
		joined := parts[0]
		for _, part := range parts[1:] {
			if part.ink == joined.ink && part.from <= joined.to+gap {
				joined.to = max(joined.to, part.to)
				continue
			}
			writeSegment(result.path(joined.ink), point(joined.from), point(joined.to))
			joined = part
		}
		writeSegment(result.path(joined.ink), point(joined.from), point(joined.to))
	}
	return result
}

// damage is the state of one cell of TileStyleHolo.
type damage int

const (
	damageNone  damage = iota
	damageDark         // The cell shows nothing.
	damageFaint        // The cell has one scan line and little light.
	damageHot          // The whole cell is stuck on bright.
)

const (
	// damagePatch is the size, in cells, of the areas that are damaged more or
	// less than others.
	damagePatch = 7
	// damageRun is the length, in cells, of the runs in which cells fail. The
	// runs follow the scan lines.
	damageRun = 3
)

// damageOf returns the state of a cell whose scan lines have the given
// direction.
func (t Tiles) damageOf(q, r, direction int) damage {
	if t.Damage <= 0 {
		return damageNone
	}
	// Each use of the hash has its own number, so that they are unrelated.
	random := func(use int, values ...int) float64 {
		return float64(tileHash(append([]int{int(t.Seed), use}, values...)...)>>11) / (1 << 53)
	}

	// The chance changes smoothly between the corners of large patches.
	corner := func(q, r int) float64 { return random(1, q, r) }
	x, y := float64(q)/damagePatch, float64(r)/damagePatch
	q0, r0 := int(math.Floor(x)), int(math.Floor(y))
	smooth := func(v float64) float64 { return v * v * (3 - 2*v) }
	u, v := smooth(x-float64(q0)), smooth(y-float64(r0))
	patch := (1-v)*((1-u)*corner(q0, r0)+u*corner(q0+1, r0)) + v*((1-u)*corner(q0, r0+1)+u*corner(q0+1, r0+1))
	chance := t.Damage * (0.06 + 0.84*smooth(min(1, max(0, (patch-0.35)/0.4))))

	along, across := q, r
	switch direction {
	case 1:
		along, across = r, q
	case 2:
		along, across = r, q+r
	}
	shift := int(random(2, direction, across) * damageRun)
	run := int(math.Floor(float64(along+shift) / damageRun))
	if random(3, direction, across, run) >= chance {
		return damageNone
	}
	// A few cells of a run survive, which gives it ragged ends.
	if random(4, q, r) < 0.15 {
		return damageNone
	}
	switch kind := random(5, direction, across, run); {
	case kind < 0.55:
		return damageDark
	case kind < 0.92:
		return damageFaint
	default:
		return damageHot
	}
}
