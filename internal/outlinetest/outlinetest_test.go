package outlinetest

import (
	"math"
	"testing"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/geometry"
	"github.com/sector-f/hexgrid/internal/gridgeom"
)

// recorder counts the errors that CheckInside reports. Embedding testing.TB
// satisfies the interface's unexported method.
type recorder struct {
	testing.TB
	errors int
}

func (r *recorder) Helper()               {}
func (r *recorder) Errorf(string, ...any) { r.errors++ }

func TestCheckInside(t *testing.T) {
	options := hexgrid.DefaultOptions()
	options.Outline = geometry.Outline{BottomWidth: 4}
	// corner is the lattice position nearest the bottom left corner of the
	// canvas, which the outline cuts off.
	var corner hexgrid.GridPosition
	best := math.Inf(1)
	for q := -20; q <= 20; q++ {
		for r := -20; r <= 20; r++ {
			c := gridgeom.PositionToPoint(q, r, options.Width, options.Height, options.Grid.Pitch, options.Orientation)
			if d := math.Hypot(c.X-0.5, c.Y-(options.Height-0.5)); d < best {
				corner, best = hexgrid.GridPosition{Q: q, R: r}, d
			}
		}
	}
	scene := hexgrid.Scene{
		Options: options,
		Layers: []hexgrid.Layer{{
			Name:       "base",
			Components: []hexgrid.GridComponent{{Position: hexgrid.GridPosition{Q: 0, R: 0}}},
			Traces:     []hexgrid.GridTrace{{Start: hexgrid.GridPosition{Q: 0, R: 0}, Path: []hexgrid.GridPosition{{Q: 1, R: 0}}}},
		}},
	}
	inside := &recorder{TB: t}
	CheckInside(inside, scene)
	if inside.errors != 0 {
		t.Errorf("CheckInside reported %d errors for a scene inside the outline", inside.errors)
	}

	scene.Layers[0].Components = append(scene.Layers[0].Components, hexgrid.GridComponent{Position: corner})
	outside := &recorder{TB: t}
	CheckInside(outside, scene)
	if outside.errors != 1 {
		t.Errorf("CheckInside reported %d errors for one component outside the outline, want 1", outside.errors)
	}
}
