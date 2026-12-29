package screen

import (
	"context"
	"fmt"
	"image"
	"math"

	"github.com/sector-f/hexgrid/geometry"
)

// Surroundings holds the parts of the effect that reach far or that depend on the
// position in the picture, such as the wide glow and the dirt on the glass. RenderPart
// needs them, because it sees only a part of the design. They have no fine detail, so
// they are coarse pictures of the whole, and they fit every resolution.
type Surroundings struct {
	// o holds the settings of the picture.
	o Options
	// gain is how bright the screen is, bulb is the light around each point, and areas is
	// 1 on the shapes that are too large to look like lines.
	gain, bulb, areas *plane
	// far is the wide glow.
	far [3]*plane
	// clear is the share of the light that the glass lets through, room is the light of
	// the room that it reflects, and dust is the dirt on it.
	clear, room, dust *plane
	// dirt is how dirty the glass is. If each screen has its own glass, it takes the place of
	// clear, room, and dust, which RenderPart then computes for each pixel.
	dirt *plane
	// screens holds the places of the screens.
	screens geometry.ScreenMap
}

// Bytes returns the size of the surroundings in memory.
func (s *Surroundings) Bytes() int {
	planes := 9
	if s.dirt != nil {
		planes = 7
	}
	return planes * 4 * len(s.gain.pix)
}

// Part describes a part of a picture.
type Part struct {
	// DPI is the resolution of the part.
	DPI int
	// Whole is the size of the whole picture at that resolution, in pixels.
	Whole image.Point
	// Bounds is where the part lies in the whole picture, in pixels.
	Bounds image.Rectangle
}

// Options returns the settings of the picture.
func (s *Surroundings) Options() Options { return s.o }

// Area returns the pixels of the pictures that RenderPart needs for a part. The area is larger than the part, because the light of a pixel reaches the
// pixels around it.
func (s *Surroundings) Area(p Part) image.Rectangle {
	// These lengths are in pixels at 300 DPI. Each blur reaches blurReach standard deviations,
	// and the renderer computes it from blocks of up to 8 pixels at 600 DPI. The
	// blurs of solid and rims in emit decide how bright a pixel is.
	const block = 12
	// The average light needs its reach, its blur, and the pixels that enlarge it.
	const average = (averageReach + blurReach + 1 + 2) * lengthsDPI / coarseDPI
	reach := max(blurReach*7+blurReach*8+2*block, average)
	// The near glow follows. The faults of the tube move the light, too.
	// The colors move farther up and down in a picture that is higher than it is wide.
	shape := max(float64(p.Whole.Y)/float64(p.Whole.X), 1)
	if s.o.TubeArea == AreaScreens {
		for _, pane := range panesOf(s.screens, 1) {
			shape = max(shape, pane.reach.Y/pane.reach.X)
		}
	}
	tube := (blurReach*s.o.Blur+s.o.Aberration*shape)*lengthsDPI + 4
	margin := int(math.Ceil((float64(reach) + max(blurReach*8+block, tube)) * float64(p.DPI) / lengthsDPI))

	area := p.Bounds
	if s.o.Reflection > 0 {
		sin, cos := math.Sincos(s.o.ReflectionAngle * math.Pi / 180)
		distance := s.o.ReflectionDistance * float64(p.DPI)
		// The reflection mixes the 4 nearest copies of the picture.
		shift := image.Pt(int(math.Floor(distance*cos)), int(math.Floor(distance*sin)))
		area = area.Union(p.Bounds.Sub(shift)).Union(p.Bounds.Sub(shift.Add(image.Pt(1, 1))))
	}
	area = area.Inset(-margin)

	// The blocks and the grains must lie where they lie in the whole picture.
	step := leastCommonMultiple(leastCommonMultiple(8, p.DPI/coarseDPI), grainSize(p.DPI))
	area.Min.X = max(area.Min.X, 0) / step * step
	area.Min.Y = max(area.Min.Y, 0) / step * step
	area.Max.X = (area.Max.X + step - 1) / step * step
	area.Max.Y = (area.Max.Y + step - 1) / step * step
	return area.Intersect(image.Rectangle{Max: p.Whole})
}

func leastCommonMultiple(a, b int) int {
	x, y := a, b
	for y != 0 {
		x, y = y, x%y
	}
	return a / x * b
}

// RenderPart renders a part of a picture whose surroundings RenderWhole returned. The
// result looks like the same part of the whole picture at the resolution of the part, but
// RenderPart needs much less time and memory. The pictures show the pixels in the area
// that Area returns. The bounds of the result are those of the part.
func (s *Surroundings) RenderPart(ctx context.Context, pictures Pictures, p Part) (*image.RGBA, error) {
	if p.Bounds.Empty() || !p.Bounds.In(image.Rectangle{Max: p.Whole}) {
		return nil, fmt.Errorf("the part %v is not inside the picture of %dx%d pixels", p.Bounds, p.Whole.X, p.Whole.Y)
	}
	o := s.o
	o.DPI = p.DPI
	if err := o.Validate(); err != nil {
		return nil, err
	}
	area := s.Area(p)
	if size := pictures.Design.Bounds().Size(); size != area.Size() {
		return nil, fmt.Errorf("the design has %dx%d pixels, but the part needs %dx%d", size.X, size.Y, area.Dx(), area.Dy())
	}
	picture, _, err := renderArea(ctx, pictures, o, p.Whole, area, p.Bounds, s)
	return picture, err
}
