package containment

import (
	"maps"
	"math"
	"math/rand"
	"slices"

	"github.com/sector-f/hexgrid/internal/sixfold"
)

// images returns the points at which a specimen has the same parts as at p, starting with
// p itself. A point on an axis of symmetry occurs more than once. Every kind of specimen
// has at least one axis, so that none of them seems to turn one way.
func images(specimen string, p sixfold.Point) []sixfold.Point {
	step := map[string]int{SpecimenMirrored: 6, SpecimenThreeWay: 2, SpecimenSixWay: 1}[specimen]
	var all []sixfold.Point
	for k := 0; k < 6; k += step {
		all = append(all, p.Turn(k), p.Flip().Turn(k))
	}
	return all
}

// drawSpecimen draws what the machine holds.
func (p *picture) drawSpecimen() {
	rng := stageRand(*p.o.Seed, stageSpecimen)
	// The specimen never touches the machine.
	radius := float64(p.gap) - 4
	if p.specimen == SpecimenCrystal {
		p.crystal(rng, radius)
		return
	}
	g := &growth{picture: p, rng: rng, radius: radius, used: map[sixfold.Point]bool{}, joints: map[sixfold.Point]float64{}}
	g.grow()
}

// growth is a specimen with limbs that is growing.
type growth struct {
	*picture
	rng *rand.Rand
	// radius is how far the limbs can reach, and body is the size of the body.
	radius, body float64
	used         map[sixfold.Point]bool
	// joints holds the sizes of the joints, and lights the places of the dots at the ends
	// of the limbs.
	joints map[sixfold.Point]float64
	lights []sixfold.Point
	// ends holds the last points of the limbs, from the end inward.
	ends [][]sixfold.Point
	// branching is how often a limb branches, bending is how often it turns, and
	// lightSize is the size of the largest dot.
	branching, bending, lightSize float64
}

// onAxis reports whether p lies on an axis of symmetry.
func (g *growth) onAxis(p sixfold.Point) bool {
	return slices.Contains(images(g.specimen, p)[1:], p)
}

// each calls do for each image of p, once for each place.
func (g *growth) each(p sixfold.Point, do func(q sixfold.Point)) {
	all := images(g.specimen, p)
	for i, q := range all {
		if !slices.Contains(all[:i], q) {
			do(q)
		}
	}
}

func (g *growth) grow() {
	rng := g.rng
	g.body = g.radius * within(rng, 0.42, 0.6)
	g.branching, g.bending, g.lightSize = within(rng, 0.12, 0.26), within(rng, 0.45, 1), within(rng, 1.2, 2)

	// The joints surround the body, one in each direction.
	joint := max(1.6, g.body*within(rng, 0.24, 0.36))
	far := int(math.Ceil((g.body+1.1*joint)/2 + within(rng, 0.4, 2)))
	var roots []sixfold.Point
	for _, d := range rng.Perm(6) {
		root, size := sixfold.Directions[d].Times(far), joint*within(rng, 0.7, 1.1)
		if _, taken := g.joints[root]; taken {
			continue
		}
		roots = append(roots, root)
		g.each(root, func(q sixfold.Point) { g.joints[q] = size })
	}
	for _, root := range roots {
		g.mark(root)
	}
	for _, root := range roots {
		g.limb(root, root.Section(), int(g.radius*within(rng, 0.6, 1.5)), 0)
	}

	for _, end := range g.ends {
		g.dot(end)
	}

	light := g.light.Body
	// Any fixed order gives the same picture for the same seed.
	for _, q := range slices.SortedFunc(maps.Keys(g.joints), sixfold.Compare) {
		size := g.joints[q]
		g.Line(lineDepth, sixfold.Ink{Color: accentColor, Shade: sixfold.Bright}, sixfold.Walk(sixfold.Point{}, sixfold.Leg{Direction: q.Section(), Steps: far}), 1, light)
		g.Outline(lineDepth, sixfold.Ink{Color: accentColor, Shade: sixfold.Bright}, q, size, light)
		g.Solid(coreDepth, sixfold.Ink{Color: accentColor, Shade: sixfold.Lit}, q, 0.5*size, light)
	}
	middle := sixfold.Point{}
	g.Outline(lineDepth, sixfold.Ink{Color: accentColor, Shade: sixfold.Bright}, middle, g.body, light)
	g.Outline(coreDepth, sixfold.Ink{Color: accentColor, Shade: sixfold.Lit}, middle, 0.8*g.body, light)
	g.Outline(coreDepth, sixfold.Ink{Color: accentColor, Shade: sixfold.Dim}, middle, 0.62*g.body, light)
	g.Solid(coreDepth, sixfold.Ink{Color: accentColor, Shade: sixfold.Bright}, middle, 0.42*g.body, light)
}

func (g *growth) mark(p sixfold.Point) {
	g.each(p, func(q sixfold.Point) { g.used[q] = true })
}

// blocked reports whether a limb that started at root cannot go from one point to another.
// before is the point before from, or from itself at the start.
func (g *growth) blocked(root, before, from, to sixfold.Point, level int) bool {
	if to.Radius() > g.radius-g.lightSize/2 || to.Radius() < g.body/2+1 || g.used[to] || g.onAxis(to) && !g.onAxis(from) {
		return true
	}
	for joint, size := range g.joints {
		if sixfold.Apart(to, joint) < size/2+0.8 && (level > 0 || joint != root || sixfold.Apart(from, joint) > sixfold.Apart(to, joint)) {
			return true
		}
	}
	// A limb keeps its distance from the others, except where it starts.
	for _, step := range sixfold.Directions {
		q := to.Add(step)
		if g.used[q] && q != from && q != before && sixfold.Apart(q, root) > 1.5 {
			return true
		}
	}
	return false
}

// limb grows a limb and its branches. length is how long it can become, and level is the
// number of branchings between it and its joint.
func (g *growth) limb(root sixfold.Point, direction, length, level int) {
	type bud struct {
		at        sixfold.Point
		direction int
	}
	var buds []bud
	path := []sixfold.Point{root}
	// A limb that meets something can turn away from it a few times.
	for tries := 4; length > 0 && tries > 0; {
		for range min(length, 2+g.rng.Intn(5)) {
			from := path[len(path)-1]
			to := from.Add(sixfold.Directions[direction])
			if g.blocked(root, path[max(0, len(path)-2)], from, to, level) {
				tries--
				break
			}
			g.mark(to)
			path = append(path, to)
			if length--; level < 3 && len(path) > 3 && g.rng.Float64() < g.branching {
				buds = append(buds, bud{to, direction})
			}
		}
		// A limb on an axis of symmetry stays there, and its branches come in pairs.
		if !g.onAxis(path[len(path)-1]) && (tries < 4 || g.rng.Float64() < g.bending) {
			direction = (direction + 1 + 4*g.rng.Intn(2)) % 6
		}
	}
	if len(path) > 2 {
		ink := sixfold.Ink{Color: accentColor, Shade: sixfold.Bright}
		if level > 1 {
			ink.Shade = sixfold.Lit
		}
		all := make([][]sixfold.Point, len(images(g.specimen, root)))
		for _, at := range path {
			for i, q := range images(g.specimen, at) {
				all[i] = append(all[i], q)
			}
		}
		for _, limb := range all {
			g.Line(lineDepth, ink, limb, 1, g.light.Limbs)
		}
		end := slices.Clone(path[max(0, len(path)-4):])
		slices.Reverse(end)
		g.ends = append(g.ends, end)
	}
	for _, b := range buds {
		g.limb(b.at, (b.direction+1+4*g.rng.Intn(2))%6, int(g.radius*within(g.rng, 0.2, 0.6)), level+1)
	}
}

// dot puts a dot at the end of a limb, unless it would touch another dot or limb.
func (g *growth) dot(end []sixfold.Point) {
	p, size, shade := end[0], g.lightSize*within(g.rng, 0.6, 1), sixfold.Lit
	if g.rng.Intn(2) == 0 {
		shade = sixfold.Bright
	}
	for q := range g.used {
		if !slices.Contains(end, q) {
			size = min(size, 2*sixfold.Apart(p, q)-0.7)
		}
	}
	if size < 0.8 {
		return
	}
	near := func(q sixfold.Point) bool { return sixfold.Apart(p, q) < g.lightSize+0.4 }
	others := slices.DeleteFunc(images(g.specimen, p), func(q sixfold.Point) bool { return q == p })
	if slices.ContainsFunc(g.lights, near) || slices.ContainsFunc(others, near) {
		return
	}
	g.each(p, func(q sixfold.Point) {
		g.lights = append(g.lights, q)
		g.Solid(coreDepth, sixfold.Ink{Color: accentColor, Shade: shade}, q, size, g.light.Limbs)
	})
}

// crystal draws a specimen without limbs.
func (p *picture) crystal(rng *rand.Rand, radius float64) {
	middle := sixfold.Point{}
	size := 1.75 * radius
	shades := []sixfold.Shade{sixfold.Dim, sixfold.Lit, sixfold.Bright}
	outer := math.Inf(1)
	for i := 0; size > 0.4*radius; i++ {
		p.Outline(lineDepth, sixfold.Ink{Color: accentColor, Shade: shades[min(i, 2)]}, middle, size, p.light.Body)
		// The dots of neighboring shells must not touch.
		at, dot := int(size/2), max(1, 0.09*radius)
		shade := sixfold.Bright
		if i%2 == 1 {
			dot, shade = 1.5*dot, sixfold.Lit
		}
		if float64(at)+dot/2+0.3 < outer {
			for _, d := range sixfold.Directions {
				p.Solid(coreDepth, sixfold.Ink{Color: accentColor, Shade: shade}, d.Times(at), dot, p.light.Limbs)
			}
			outer = float64(at) - dot/2
		}
		size *= within(rng, 0.62, 0.82)
	}
	p.Solid(coreDepth, sixfold.Ink{Color: accentColor, Shade: sixfold.Bright}, middle, 0.75*size, p.light.Body)
}
