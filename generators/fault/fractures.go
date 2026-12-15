package fault

import (
	"context"
	"math/rand"
	"slices"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/genutil"
	"github.com/sector-f/hexgrid/internal/latticepath"
)

// minBranchLength is the number of steps that a side branch of a fracture must
// reach. The generator removes shorter branches, which read as noise.
const minBranchLength = 3

// minForkSpacing is the number of steps that a fracture tip must travel after it
// starts or forks before it can fork again.
const minForkSpacing = 3

// edge is a step between two neighboring cells of a fracture.
type edge struct {
	from, to hexgrid.GridPosition
}

// craterRadius is the number of steps from an impact point to the edge of its
// crater. The impact destroys the substrate inside the crater.
const craterRadius = 2

// tip is the growing end of a fracture.
type tip struct {
	position hexgrid.GridPosition
	// impact is the impact point where the tip's fracture tree starts.
	impact hexgrid.GridPosition
	// heading is the direction in which the tip travels on average, and
	// direction is the direction of its next step, which is heading or one of
	// the two directions beside it. Both are indexes into
	// latticepath.Directions.
	heading   int
	direction int
	// energy is the number of steps that the tip can still travel.
	energy int
	// generation is 0 for a fracture that leaves an impact point, and it is
	// one more than the parent's generation for a branch.
	generation int
	// sinceFork is the number of steps since the tip started or last forked.
	sinceFork int
}

// fractures holds the fracture trees as a graph of cracked cells.
type fractures struct {
	domain map[hexgrid.GridPosition]bool
	// impacts lists the impact points in the order in which they were added.
	impacts  []hexgrid.GridPosition
	isImpact map[hexgrid.GridPosition]bool
	// craterOf maps each cell inside a crater to the crater's impact point.
	// Only the fractures that leave that impact point can enter the cell.
	craterOf map[hexgrid.GridPosition]hexgrid.GridPosition
	// cracked lists the cracked cells in the order in which the fractures
	// reached them. It can hold cells that pruneShortBranches removed later.
	cracked   []hexgrid.GridPosition
	isCracked map[hexgrid.GridPosition]bool
	neighbors map[hexgrid.GridPosition][]hexgrid.GridPosition
	// generation records the generation of the tip that cracked each edge.
	generation map[edge]int
	tips       []*tip
}

func newFractures(domain map[hexgrid.GridPosition]bool) *fractures {
	return &fractures{
		domain:     domain,
		isImpact:   make(map[hexgrid.GridPosition]bool),
		craterOf:   make(map[hexgrid.GridPosition]hexgrid.GridPosition),
		isCracked:  make(map[hexgrid.GridPosition]bool),
		neighbors:  make(map[hexgrid.GridPosition][]hexgrid.GridPosition),
		generation: make(map[edge]int),
	}
}

// addImpact adds an impact point and the tips of the fractures that leave it in
// distinct random directions.
func (f *fractures) addImpact(o Options, rng *rand.Rand, impact hexgrid.GridPosition) {
	f.impacts = append(f.impacts, impact)
	f.isImpact[impact] = true
	f.isCracked[impact] = true
	f.cracked = append(f.cracked, impact)
	for dq := -craterRadius; dq <= craterRadius; dq++ {
		for dr := -craterRadius; dr <= craterRadius; dr++ {
			cell := impact.Add(hexgrid.GridPosition{Q: dq, R: dr})
			if cell.DistanceTo(impact) <= craterRadius {
				f.craterOf[cell] = impact
			}
		}
	}
	rays := o.MinRays + rng.Intn(o.MaxRays-o.MinRays+1)
	for _, direction := range rng.Perm(6)[:rays] {
		f.tips = append(f.tips, &tip{
			position:  impact,
			impact:    impact,
			heading:   direction,
			direction: direction,
			energy:    int(float64(o.CrackLength) * (0.6 + 0.8*rng.Float64())),
		})
	}
}

// inCrater reports whether p lies inside the crater of an impact.
func (f *fractures) inCrater(p hexgrid.GridPosition) bool {
	_, ok := f.craterOf[p]
	return ok
}

// grow advances every tip by one step per round until no tip can move. A tip
// stops when it runs out of energy, leaves the canvas, or would touch another
// fracture. grow returns an error that wraps ctx.Err() if ctx ends first.
func (f *fractures) grow(ctx context.Context, o Options, rng *rand.Rand) error {
	for {
		if err := genutil.CheckContext(ctx); err != nil {
			return err
		}
		moved := false
		// advance can append new tips, and this loop advances them in the same
		// round.
		for i := 0; i < len(f.tips); i++ {
			if f.tips[i].energy > 0 {
				f.advance(o, rng, f.tips[i])
				moved = true
			}
		}
		if !moved {
			return nil
		}
	}
}

// advance moves t one step. Before the step, t can fork or turn.
//
// A fork either splits off a side branch at 60 degrees to t's heading while t
// keeps its heading, or it splits t into two branches whose headings each turn
// 60 degrees away from t's old heading. A side branch leaves on the opposite
// side from t's current turn, so that the two do not run into each other.
//
// A turn takes t 60 degrees away from its heading if t is on its heading, or
// back to its heading if t is not. With probability BendProbability, a tip
// that would turn back keeps its current direction as its new heading instead,
// so that the fracture bends. The tips that leave an impact point run straight
// until they leave the crater.
func (f *fractures) advance(o Options, rng *rand.Rand, t *tip) {
	side := 1
	if rng.Intn(2) == 0 {
		side = -1
	}
	// offset is 0 if t travels along its heading. It is 1 if t's direction is
	// the entry after its heading in latticepath.Directions, and -1 if t's
	// direction is the entry before its heading.
	offset := mod(t.direction-t.heading+1, 6) - 1
	insideCrater := t.position.DistanceTo(t.impact) < craterRadius
	if t.sinceFork >= minForkSpacing && rng.Float64() < o.ForkProbability {
		if offset != 0 {
			side = -offset
		}
		branchHeading := mod(t.heading+side, 6)
		branch := &tip{
			position:   t.position,
			impact:     t.impact,
			heading:    branchHeading,
			direction:  branchHeading,
			energy:     int(float64(t.energy) * (0.4 + 0.4*rng.Float64())),
			generation: t.generation + 1,
		}
		if rng.Intn(2) == 0 {
			t.heading = mod(t.heading-side, 6)
			t.direction = t.heading
		}
		t.sinceFork = 0
		f.tips = append(f.tips, branch)
	} else if !insideCrater && rng.Float64() < o.TurnProbability {
		switch {
		case offset == 0:
			t.direction = mod(t.heading+side, 6)
		case rng.Float64() < o.BendProbability:
			t.heading = t.direction
		default:
			t.direction = t.heading
		}
	}

	next := t.position.Add(latticepath.Directions[t.direction])
	if f.isBlocked(t, next) {
		t.energy = 0
		return
	}
	f.isCracked[next] = true
	f.cracked = append(f.cracked, next)
	f.neighbors[t.position] = append(f.neighbors[t.position], next)
	f.neighbors[next] = append(f.neighbors[next], t.position)
	f.generation[edge{t.position, next}] = t.generation
	f.generation[edge{next, t.position}] = t.generation
	t.position = next
	t.energy--
	t.sinceFork++
}

// isBlocked reports whether t cannot step to next. The tip cannot leave the
// canvas, enter a cracked cell or another impact's crater, or step next to a
// cracked cell. The cells that the fracture already links to the tip's current
// cell don't block the tip, because the first cells of the branches that leave
// a fork or an impact point touch each other.
func (f *fractures) isBlocked(t *tip, next hexgrid.GridPosition) bool {
	if !f.domain[next] || f.isCracked[next] {
		return true
	}
	if impact, ok := f.craterOf[next]; ok && impact != t.impact {
		return true
	}
	for _, d := range latticepath.Directions {
		neighbor := next.Add(d)
		if neighbor == t.position || slices.Contains(f.neighbors[t.position], neighbor) {
			continue
		}
		if f.isCracked[neighbor] {
			return true
		}
	}
	return false
}

// isNode reports whether the cracked cell p ends a stretch of fracture: an
// impact point, a fork, or a tip.
func (f *fractures) isNode(p hexgrid.GridPosition) bool {
	return f.isImpact[p] || len(f.neighbors[p]) != 2
}

// isFork reports whether three or more fracture branches meet at p, which is not
// an impact point.
func (f *fractures) isFork(p hexgrid.GridPosition) bool {
	return !f.isImpact[p] && len(f.neighbors[p]) >= 3
}

// walk returns the cells of the fracture that starts at from and continues to
// its neighbor next, up to and including the next node.
func (f *fractures) walk(from, next hexgrid.GridPosition) []hexgrid.GridPosition {
	path := []hexgrid.GridPosition{from, next}
	for !f.isNode(next) {
		previous := path[len(path)-2]
		for _, neighbor := range f.neighbors[next] {
			if neighbor != previous {
				next = neighbor
				break
			}
		}
		path = append(path, next)
	}
	return path
}

// pruneShortBranches removes the side branches that end fewer than
// minBranchLength steps after their fork.
func (f *fractures) pruneShortBranches() {
	var leaves []hexgrid.GridPosition
	for _, p := range f.cracked {
		if !f.isImpact[p] && len(f.neighbors[p]) == 1 {
			leaves = append(leaves, p)
		}
	}
	for _, leaf := range leaves {
		path := f.walk(leaf, f.neighbors[leaf][0])
		fork := path[len(path)-1]
		if len(path)-1 >= minBranchLength || !f.isFork(fork) {
			continue
		}
		for _, p := range path[:len(path)-1] {
			delete(f.isCracked, p)
			delete(f.neighbors, p)
		}
		last := path[len(path)-2]
		var kept []hexgrid.GridPosition
		for _, neighbor := range f.neighbors[fork] {
			if neighbor != last {
				kept = append(kept, neighbor)
			}
		}
		f.neighbors[fork] = kept
	}
}

// components returns an impact component at each impact point and a small
// filled component at each fork.
func (f *fractures) components() []hexgrid.GridComponent {
	var result []hexgrid.GridComponent
	for _, impact := range f.impacts {
		result = append(result, hexgrid.GridComponent{
			Position:    impact,
			Style:       hexgrid.ComponentStyleTriple,
			RadiusScale: impactScale,
		})
	}
	for _, p := range f.cracked {
		if f.isCracked[p] && f.isFork(p) {
			result = append(result, hexgrid.GridComponent{
				Position:    p,
				Style:       hexgrid.ComponentStyleFilled,
				RadiusScale: forkScale,
			})
		}
	}
	return result
}

// traces returns one trace for each stretch of fracture between two nodes. Each
// trace starts at an impact point or a fork. It ends at a component if it
// reaches another fork, or in a terminal pad at the fracture's tip. The
// fractures that leave an impact point have o.TrunkLines lines, and their
// branches have one line.
func (f *fractures) traces(o Options) []hexgrid.GridTrace {
	starts := append([]hexgrid.GridPosition(nil), f.impacts...)
	for _, p := range f.cracked {
		if f.isCracked[p] && f.isFork(p) {
			starts = append(starts, p)
		}
	}
	visited := make(map[edge]bool)
	var result []hexgrid.GridTrace
	for _, start := range starts {
		for _, next := range f.neighbors[start] {
			if visited[edge{start, next}] {
				continue
			}
			path := f.walk(start, next)
			for i := 1; i < len(path); i++ {
				visited[edge{path[i-1], path[i]}] = true
				visited[edge{path[i], path[i-1]}] = true
			}
			end := path[len(path)-1]
			lines := 1
			if f.generation[edge{path[0], path[1]}] == 0 {
				lines = o.TrunkLines
			}
			result = append(result, hexgrid.GridTrace{
				Start:        start,
				Path:         latticepath.CompressPath(path),
				Lines:        lines,
				HideTerminal: f.isImpact[end] || f.isFork(end),
			})
		}
	}
	return result
}
