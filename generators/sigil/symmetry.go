package sigil

import (
	"math"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/gridgeom"
)

// The values that Options.Symmetry accepts. Every symmetry includes the mirror
// image across the vertical axis.
const (
	// SymmetryD6 repeats the design six times around the center and mirrors
	// it, like a snowflake.
	SymmetryD6 = "d6"
	// SymmetryD3 repeats the design three times around the center and
	// mirrors it.
	SymmetryD3 = "d3"
	// SymmetryD2 mirrors the design across the vertical and the horizontal
	// axes, which also repeats it twice around the center.
	SymmetryD2 = "d2"
	// SymmetryMirror mirrors the design across the vertical axis.
	SymmetryMirror = "mirror"
)

// rotate returns p rotated by 60 degrees around the origin. The rotation maps
// each direction in latticepath.Directions to the next one.
func rotate(p hexgrid.GridPosition) hexgrid.GridPosition {
	return hexgrid.GridPosition{Q: -p.R, R: p.Q + p.R}
}

// reflect returns p mirrored across the lattice line through the origin in the
// direction latticepath.Directions[0]. The reflection maps direction k to
// direction -k.
func reflect(p hexgrid.GridPosition) hexgrid.GridPosition {
	return hexgrid.GridPosition{Q: p.Q + p.R, R: -p.R}
}

// transform is one symmetry of a design: an optional mirror image followed by
// a number of 60-degree rotations.
type transform struct {
	// mirrorTurns is -1 if the transform does not mirror. Otherwise, the
	// transform first reflects with reflect and then rotates mirrorTurns
	// times, which together mirror across the vertical axis.
	mirrorTurns int
	// turns is the number of 60-degree rotations after the mirror image.
	turns int
}

// apply returns the image of p under the transform.
func (t transform) apply(p hexgrid.GridPosition) hexgrid.GridPosition {
	if t.mirrorTurns >= 0 {
		p = reflect(p)
		for range t.mirrorTurns {
			p = rotate(p)
		}
	}
	for range t.turns {
		p = rotate(p)
	}
	return p
}

// symmetryGroup returns the transforms of the named symmetry, starting with the
// identity: the rotations of the symmetry, followed by the mirror image across
// the vertical axis of the canvas combined with each of those rotations. Every
// design is therefore symmetric from left to right.
func symmetryGroup(symmetry, orientation string) []transform {
	turnStep := 1
	switch symmetry {
	case SymmetryD3:
		turnStep = 2
	case SymmetryD2:
		turnStep = 3
	case SymmetryMirror:
		turnStep = 6
	}
	var group []transform
	for turns := 0; turns < 6; turns += turnStep {
		group = append(group, transform{mirrorTurns: -1, turns: turns})
	}
	vertical := verticalMirrorTurns(orientation)
	for turns := 0; turns < 6; turns += turnStep {
		group = append(group, transform{mirrorTurns: vertical, turns: turns})
	}
	return group
}

// verticalMirrorTurns returns the number of rotations after reflect that
// mirror the lattice across the vertical axis of the canvas. It tests each of
// the six candidates on the physical positions of two lattice directions.
func verticalMirrorTurns(orientation string) int {
	point := func(p hexgrid.GridPosition) (float64, float64) {
		// The canvas size and pitch do not matter, because only the
		// directions of the vectors from the center are compared.
		c := gridgeom.PositionToPoint(p.Q, p.R, 0, 0, 1, orientation)
		return c.X, c.Y
	}
	tests := []hexgrid.GridPosition{{Q: 1, R: 0}, {Q: 0, R: 1}}
	for turns := range 6 {
		t := transform{mirrorTurns: turns}
		matches := true
		for _, p := range tests {
			x, y := point(p)
			mx, my := point(t.apply(p))
			if math.Abs(mx+x) > 1e-9 || math.Abs(my-y) > 1e-9 {
				matches = false
			}
		}
		if matches {
			return turns
		}
	}
	panic("no reflection of the lattice mirrors across the vertical axis")
}

// orbit returns the distinct images of p under the transforms of group, in the
// order of group.
func orbit(group []transform, p hexgrid.GridPosition) []hexgrid.GridPosition {
	var images []hexgrid.GridPosition
	seen := make(map[hexgrid.GridPosition]bool)
	for _, t := range group {
		image := t.apply(p)
		if !seen[image] {
			seen[image] = true
			images = append(images, image)
		}
	}
	return images
}
