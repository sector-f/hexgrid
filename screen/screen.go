// Package screen renders a design as a lit screen behind glass, as if in a photo.
//
// It combines pictures of the same size: the design, which hexgrid.Render draws, and
// the light that its parts give off, which hexgrid.RenderLight draws. If the background
// gives off light, the package also needs a picture of the design without its background.
// The package does not read SVG files, so the caller must first convert them to pixels.
// The glow of the design has no visible effect on the result, so the caller can leave it
// out.
package screen

import (
	"context"
	"errors"
	"fmt"
	"image"
	"image/draw"
	"math"
	"math/rand/v2"
	"slices"
	"sync"

	"github.com/sector-f/hexgrid/geometry"
)

const (
	// coarseDPI is the resolution at which Render computes everything that has no
	// fine detail.
	coarseDPI = 75
	// MaxDPI is the highest resolution that Render accepts.
	MaxDPI = 600
	// lengthsDPI is the resolution that the lengths in this package refer to.
	lengthsDPI = 300
)

// Pictures holds the pictures that the effect combines. They must have the same size, and
// transparent areas count as black.
type Pictures struct {
	// Design shows the whole design.
	Design image.Image
	// Light shows the light that the parts of the design give off.
	Light image.Image
	// Parts shows the design without its background, which is transparent. The
	// background is what Design shows in addition to Parts, so it can include a grid. The effect needs Parts only
	// if Options.Background is not zero.
	Parts image.Image
	// Screens holds the places of the screens in the design, which geometry.ReadScreenMap returns. The
	// effect needs them only if Options.UsesScreens reports so.
	Screens geometry.ScreenMap
}

// Options contains the settings of the effect. The zero value of each setting
// from Aberration to Grain turns its part of the effect off, except that a picture
// with an Exposure of zero is dark.
type Options struct {
	// DPI is the resolution of the pictures, in pixels per inch. It must be a
	// multiple of 75, up to MaxDPI. The result looks the same at every
	// resolution, apart from the finest details.
	DPI int
	// Seed selects where the picture is brighter and darker, and where the marks
	// on the glass are.
	Seed uint64

	// TubeArea is the area with the faults of a picture tube, which are the settings from
	// Aberration to Blur. It is AreaImage or AreaScreens, and an empty text means AreaImage.
	TubeArea string
	// Aberration is how far the red and the blue light are from their places at
	// the left and right edges, in inches. The distance falls to zero at the
	// center.
	Aberration float64
	// ScanLines is how dark the gaps between the scan lines are, from 0 to 1.
	ScanLines float64
	// ScanLinePitch is the distance between scan lines, in inches.
	ScanLinePitch float64
	// Blur is the standard deviation of the blur of the whole picture, in inches.
	Blur float64

	// Glow is the strength of the light around the lit parts.
	Glow float64
	// GlowReach is how far the glow spreads. A lower value keeps it closer to the lit parts.
	GlowReach float64
	// GlowSaturation makes the glow more colorful than the parts that give it off.
	GlowSaturation float64
	// BlackDepth is how much the faint parts of the glow darken, which keeps the empty
	// areas black.
	BlackDepth float64
	// Lines is the extra light of thin lines, which would otherwise look weak
	// beside the lamps.
	Lines float64
	// LineSize is the size of the largest solid shape that the effect draws like a
	// line, which is almost white. The size of a hexagon is the distance from its center
	// to a corner, in inches. Larger shapes are lamps, which keep their color. An area of
	// dense parallel lines counts as one shape. With 0, every solid shape is a lamp, and
	// the middles of small ones are darker than their sides.
	LineSize float64
	// AllLines makes the effect draw every shape like a line, so that LineSize has no
	// effect.
	AllLines bool
	// Exposure is the brightness of the lit parts.
	Exposure float64
	// Uneven is how much the brightness drifts across the picture, from 0 to 2.
	Uneven float64

	// Background is how much light the background gives off, from 0 to 1. Its light does
	// not spread, so it does not wash out the parts in front of it.
	Background float64
	// Ambient is how much light of the room falls on the design. It shows the parts
	// that give off no light. A part that gives off light reflects less of it, and a
	// fully lit part reflects none.
	Ambient float64
	// GlassArea is the area behind glass, for the settings from Reflection to Grime. It has the
	// same values as TubeArea.
	GlassArea string
	// Reflection is the strength of the reflections on the glass.
	Reflection float64
	// ReflectionAngle is the direction in which the glass shifts the reflection of
	// the screen, in degrees from 0 to 360. An angle of 0 is to the right, and 90 is
	// down.
	ReflectionAngle float64
	// ReflectionDistance is how far the glass shifts the reflection of the screen.
	ReflectionDistance float64
	// Grime is the amount of dirt, hairlines, and specks on the glass, from 0 to 2.
	Grime float64
	// Grain is the strength of the noise of the camera.
	Grain float64
}

// DefaultOptions returns the default settings, which have no aberration and no
// scan lines.
func DefaultOptions() Options {
	return Options{
		DPI:                300,
		Seed:               1,
		TubeArea:           AreaImage,
		ScanLinePitch:      0.033,
		Blur:               0.003,
		Glow:               0.6,
		GlowReach:          0.6,
		BlackDepth:         2,
		Lines:              0.9,
		LineSize:           0.125,
		Exposure:           1,
		Uneven:             1,
		Ambient:            1,
		GlassArea:          AreaImage,
		Reflection:         1,
		ReflectionAngle:    55,
		ReflectionDistance: 0.105,
		Grime:              1,
		Grain:              1,
	}
}

// Validate reports whether the options are acceptable.
func (o Options) Validate() error {
	if o.DPI < coarseDPI || o.DPI > MaxDPI || o.DPI%coarseDPI != 0 {
		return fmt.Errorf("the resolution must be a multiple of %d DPI, up to %d", coarseDPI, MaxDPI)
	}
	for _, item := range []struct {
		name       string
		value, max float64
	}{
		{"aberration", o.Aberration, 0.5},
		{"scan lines", o.ScanLines, 1},
		{"scan line pitch", o.ScanLinePitch, 10},
		{"blur", o.Blur, 0.5},
		{"glow", o.Glow, 100},
		{"glow reach", o.GlowReach, 100},
		{"glow saturation", o.GlowSaturation, 100},
		{"black depth", o.BlackDepth, 100},
		{"lines", o.Lines, 100},
		{"line size", o.LineSize, 100},
		{"exposure", o.Exposure, 100},
		{"uneven", o.Uneven, 2},
		{"background", o.Background, 1},
		{"ambient", o.Ambient, 100},
		{"reflection", o.Reflection, 100},
		{"reflection angle", o.ReflectionAngle, 360},
		{"reflection distance", o.ReflectionDistance, 5},
		{"grime", o.Grime, 2},
		{"grain", o.Grain, 100},
	} {
		// The negated comparison also rejects NaN.
		if !(0 <= item.value && item.value <= item.max) {
			return fmt.Errorf("%s must be between 0 and %g", item.name, item.max)
		}
	}
	if err := errors.Join(validateArea("tube", o.TubeArea), validateArea("glass", o.GlassArea)); err != nil {
		return err
	}
	if o.ScanLines > 0 && o.ScanLinePitch*float64(o.DPI) < 2 {
		return errors.New("the scan line pitch must be at least 2 pixels")
	}
	return nil
}

// linear holds the amount of light of each 8-bit color value.
var linear = func() (table [256]float32) {
	for i := range table {
		table[i] = float32(math.Pow(float64(i)/255, 2.2))
	}
	return table
}()

// encoded holds the color value from 0 to 255 for the square of i/(len(encoded)-1), before
// rounding. The squares put more entries where the eye sees more shades.
var encoded = func() (table [8192]float32) {
	for i := range table {
		table[i] = float32(255 * math.Pow(float64(i)/float64(len(table)-1), 2/2.2))
	}
	return table
}()

// encode returns the 8-bit color value of an amount of light. It adds a little noise before
// it rounds the value. Without the noise, a dark gradient has visible bands, because it has
// only a few values.
func encode(v float32, noise *rand.Rand) uint8 {
	// The noise of black pixels has no gradient to hide.
	change := noise.Float32() - noise.Float32()
	if v <= 0 {
		return 0
	}
	value := encoded[int(float32(math.Sqrt(float64(min(v, 1))))*float32(len(encoded)-1)+0.5)]
	return uint8(min(max(value+change+0.5, 0), 255))
}

// smooth rises from 0 at a to 1 at b without corners.
func smooth(v, a, b float32) float32 {
	t := min(max((v-a)/(b-a), 0), 1)
	return t * t * (3 - 2*t)
}

// overBlack returns the picture on a black background.
func overBlack(picture image.Image) *image.RGBA {
	if rgba, ok := picture.(*image.RGBA); ok {
		return rgba
	}
	b := picture.Bounds()
	rgba := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(rgba, rgba.Bounds(), picture, b.Min, draw.Src)
	return rgba
}

// channel returns a source for the light of one color channel of a picture.
func channel(picture *image.RGBA, c int) source {
	return func(y int, dst []float32) {
		row := picture.Pix[y*picture.Stride+c:]
		for x := range dst {
			dst[x] = linear[row[4*x]]
		}
	}
}

// rest returns a source for the light of one color channel of what picture shows in
// addition to parts.
func rest(picture, parts *image.RGBA, c int) source {
	return func(y int, dst []float32) {
		all, part := picture.Pix[y*picture.Stride+c:], parts.Pix[y*parts.Stride+c:]
		for x := range dst {
			// The colors of a transparent pixel are already multiplied by its opacity.
			dst[x] = linear[max(int(all[4*x])-int(part[4*x]), 0)]
		}
	}
}

// brightest returns a source for the largest of three channels.
func brightest(channels [3]source) source {
	return func(y int, dst []float32) {
		other := make([]float32, len(dst))
		channels[0](y, dst)
		for _, src := range channels[1:] {
			src(y, other)
			for x, v := range other {
				dst[x] = max(dst[x], v)
			}
		}
	}
}

// Render returns the picture of the lit screen. A picture of 20 megapixels needs about
// 1 GB of memory.
func Render(ctx context.Context, pictures Pictures, o Options) (*image.RGBA, error) {
	picture, _, err := RenderWhole(ctx, pictures, o)
	return picture, err
}

// RenderWhole does the same as Render, and it also returns what RenderPart needs to
// render parts of the same picture at other resolutions.
func RenderWhole(ctx context.Context, pictures Pictures, o Options) (*image.RGBA, *Surroundings, error) {
	size := pictures.Design.Bounds().Size()
	return renderArea(ctx, pictures, o, size, image.Rectangle{Max: size}, image.Rectangle{Max: size}, nil)
}

// renderArea renders the pixels of a picture that are in bounds. The picture has the size
// whole, and pictures show the pixels in area. If around is nil, area must be the
// whole picture, and renderArea computes the surroundings.
func renderArea(ctx context.Context, pictures Pictures, o Options, whole image.Point, area, bounds image.Rectangle, around *Surroundings) (*image.RGBA, *Surroundings, error) {
	if err := o.Validate(); err != nil {
		return nil, nil, err
	}
	w, h := pictures.Design.Bounds().Dx(), pictures.Design.Bounds().Dy()
	if size := pictures.Light.Bounds().Size(); size != image.Pt(w, h) {
		return nil, nil, fmt.Errorf("the design has %dx%d pixels, but its light has %dx%d", w, h, size.X, size.Y)
	}
	if o.Background > 0 {
		if pictures.Parts == nil {
			return nil, nil, errors.New("a background that gives off light needs a picture of the parts without the background")
		}
		if size := pictures.Parts.Bounds().Size(); size != image.Pt(w, h) {
			return nil, nil, fmt.Errorf("the design has %dx%d pixels, but the picture of its parts has %dx%d", w, h, size.X, size.Y)
		}
	}
	if w == 0 || h == 0 {
		return nil, nil, errors.New("the pictures are empty")
	}
	r := &renderer{
		workspace: workspace{ctx: ctx},
		o:         o,
		w:         w,
		h:         h,
		coarse:    o.DPI / coarseDPI,
		scale:     float64(o.DPI) / lengthsDPI,
		whole:     whole,
		area:      area,
		bounds:    bounds,
		around:    around,
	}
	shapes, lit := overBlack(pictures.Design), overBlack(pictures.Light)
	for c := range 3 {
		r.design[c], r.light[c] = channel(shapes, c), channel(lit, c)
	}
	if o.Background > 0 {
		parts := overBlack(pictures.Parts)
		for c := range 3 {
			r.background[c] = rest(shapes, parts, c)
		}
	}
	if o.UsesScreens() {
		screens := pictures.Screens
		if around != nil {
			screens = around.screens
		}
		r.panes = panesOf(screens, float64(o.DPI))
		r.designArea = enlarged(screens.Design, float64(o.DPI))
	}
	r.emit()
	if around == nil {
		r.around.screens = pictures.Screens
	}
	r.tube()
	result := r.photograph()
	if err := ctx.Err(); err != nil {
		return nil, nil, err
	}
	return result, r.around, nil
}

// renderer holds the state of one call of Render. Its lengths and the standard
// deviations of its blurs are in pixels at 300 DPI, unless a comment says
// otherwise.
type renderer struct {
	workspace
	o    Options
	w, h int
	// coarse is the size of a coarse pixel, in pixels.
	coarse int
	// scale is the size of a pixel at 300 DPI, in pixels.
	scale         float64
	design, light [3]source
	// background is the light of the visible background at full strength. It is nil if
	// the background gives off no light.
	background [3]source
	// whole is the size of the whole picture. The renderer computes the pixels in area,
	// and those in bounds are correct. The others lack light from outside of the area.
	whole        image.Point
	area, bounds image.Rectangle

	// panes holds the screens of the design, if the effect needs them. designArea is the area that
	// the design fills. Both are in pixels of the whole picture.
	panes      []pane
	designArea []geometry.Point

	// around holds the parts of the effect that reach far.
	around *Surroundings
	// picture is the light of the screen, without the glow around the lit parts.
	picture [3]*plane
	// near is the glow close to the lit parts.
	near [3]source
	// scratch is a plane of the size of the picture for temporary values.
	scratch *plane
}

// coarsely returns a coarse copy of a picture.
func (r *renderer) coarsely(src source) *plane {
	return r.shrink(r.w, r.h, src, r.coarse)
}

// wide returns a blurred copy of a coarse picture.
func (r *renderer) wide(p *plane, sigma float64) *plane {
	return r.shrink(p.w, p.h, r.blur(p.w, p.h, enlarge(p, 1), sigma*coarseDPI/lengthsDPI), 1)
}

// adjust applies change to each pixel of p and returns p.
func adjust(p *plane, change func(i int, v float32) float32) *plane {
	for i, v := range p.pix {
		p.pix[i] = change(i, v)
	}
	return p
}

// fine returns a source for the area of a coarse picture of the whole.
func (r *renderer) fine(p *plane) source {
	return enlargeFrom(p, r.coarse, r.area.Min)
}

// random returns the random numbers of a stream.
func (r *renderer) random(stream uint64) *rand.Rand {
	return rand.New(rand.NewPCG(r.o.Seed, stream))
}

// surround computes the surroundings except for the wide glow, which emit adds.
func (r *renderer) surround() *Surroundings {
	exposure, uneven := float32(r.o.Exposure), float32(r.o.Uneven)
	s := &Surroundings{o: r.o}
	var coarseLight [3]*plane
	for c := range 3 {
		coarseLight[c] = r.coarsely(r.light[c])
	}
	coarseBrightness := newPlane(coarseLight[0].w, coarseLight[0].h)
	adjust(coarseBrightness, func(i int, _ float32) float32 {
		return max(coarseLight[0].pix[i], coarseLight[1].pix[i], coarseLight[2].pix[i])
	})
	w, h := coarseBrightness.w, coarseBrightness.h
	var group sync.WaitGroup
	group.Go(func() { r.glass(s, r.clouds(w, h, 1.6, r.random(grimeStream))) })
	group.Go(func() { s.gain = r.clouds(w, h, 2, r.random(driftStream)) })
	group.Wait()
	adjust(s.gain, func(_ int, v float32) float32 {
		return 1.75 * exposure * (1 + uneven*0.75*(smooth(v, 0.05, 0.95)-0.5))
	})

	s.bulb = r.wide(coarseBrightness, 26)
	s.areas = r.largeShapes()
	return s
}

// largeShapes returns a coarse picture that is 1 on the shapes that are larger than
// LineSize and right beside them, and 0 elsewhere. It decides for a shape as a whole,
// because a shape that is partly a lamp has a visible spot in its middle.
//
// An area full of dense parallel lines counts as one shape, whether or not the lines are
// separate at the resolution of the picture.
func (r *renderer) largeShapes() *plane {
	brightness := brightest(r.light)
	// covered is the share of each pixel that is lit, however dim the light is.
	covered := r.coarsely(func(y int, dst []float32) {
		brightness(y, dst)
		for x, v := range dst {
			dst[x] = smooth(v, 0.03, 0.12)
		}
	})
	w, h := covered.w, covered.h
	large := newPlane(w, h)
	if r.o.AllLines {
		return large
	}

	// In the center of a circle with the radius a, a blur with the standard deviation s
	// leaves 1-exp(-a*a/(2*s*s)) of the light. A hexagon behaves like the circle with the
	// same area. The blur here leaves the share core in the center of a hexagon of the
	// size LineSize, so only larger shapes have pixels above that.
	const core = 0.9
	// Without a limit, emit does not ask for the sizes of solid shapes, but a few parallel
	// lines are still not a dense area.
	const smallestArea = 0.04 // in inches
	size := max(r.o.LineSize, smallestArea) * coarseDPI
	radius := size * math.Sqrt(1.5*math.Sqrt(3)/math.Pi)
	sigma := radius / math.Sqrt(-2*math.Log(1-core))

	// The cells of a solid area have narrow gaps between them, and so do the lines of a dense
	// area. This step closes such gaps, so that the area counts as one shape.
	adjust(covered, func(_ int, v float32) float32 { return smooth(v, 0.25, 0.55) })
	blurred := r.shrink(w, h, r.blur(w, h, enlarge(covered, 1), sigma), 1)

	// The area grows from the cores to the sides of their shapes. It follows the lit
	// pixels, so it does not reach other shapes. source holds the core that each pixel
	// belongs to, or -1.
	source, queue := make([]int32, w*h), []int32(nil)
	for i, v := range blurred.pix {
		source[i] = -1
		if v > core && covered.pix[i] > 0.5 {
			source[i] = int32(i)
			queue = append(queue, int32(i))
		}
	}
	// A corner is farther from the core than a side. The added pixel allows for rounding.
	reach := size + 1
	for len(queue) > 0 {
		at := queue[0]
		queue = queue[1:]
		x, y := int(at)%w, int(at)/w
		fromX, fromY := int(source[at])%w, int(source[at])/w
		for ny := max(y-1, 0); ny <= min(y+1, h-1); ny++ {
			for nx := max(x-1, 0); nx <= min(x+1, w-1); nx++ {
				// The pixels beside the shape belong to the area, because its sides cross them.
				i := ny*w + nx
				large.pix[i] = 1
				if source[i] < 0 && covered.pix[i] > 0.5 && math.Hypot(float64(nx-fromX), float64(ny-fromY)) <= reach {
					source[i] = source[at]
					queue = append(queue, int32(i))
				}
			}
		}
	}
	return large
}

// averageReach is how far averageLight looks for a brighter place, in coarse pixels.
const averageReach = 3

// averageLight returns a coarse picture of the light around each pixel, which mixes dense lines
// with their gaps. A line that is separate from its neighbors is brighter than that. The edge of a
// solid shape is not, because the picture shows the brightest average nearby.
func (r *renderer) averageLight() *plane {
	average := r.coarsely(brightest(r.light))
	r.gauss(average, newPlane(average.w, average.h), 1)
	result := newPlane(average.w, average.h)
	r.rows(average.h, func() func(int) {
		return func(y int) {
			dst := result.row(y)
			for x := range dst {
				for near := max(y-averageReach, 0); near <= min(y+averageReach, average.h-1); near++ {
					dst[x] = max(dst[x], slices.Max(average.row(near)[max(x-averageReach, 0):min(x+averageReach+1, average.w)]))
				}
			}
		}
	})
	return result
}

// glass computes the dirt on the glass and the reflections of the room. clouds is a
// coarse picture of random clouds, which show where the glass is dirty.
func (r *renderer) glass(s *Surroundings, clouds *plane) {
	if r.o.GlassArea == AreaScreens {
		s.dirt = clouds
		return
	}
	w, h := clouds.w, clouds.h
	s.clear, s.room, s.dust = newPlane(w, h), newPlane(w, h), newPlane(w, h)
	for y := range h {
		v := 2*float32(y)/float32(h) - 1
		for x := range w {
			u, i := 2*float32(x)/float32(w)-1, y*w+x
			s.clear.pix[i], s.room.pix[i], s.dust.pix[i] = r.o.glassAt(u, v, clouds.pix[i])
		}
	}
}

// glassAt describes a point of the glass: the share of the light that it lets through, the light of
// the room that it reflects, and the dirt on it. u and v go from -1 to 1 across the glass, and dirt
// is how dirty that place is.
func (o Options) glassAt(u, v, dirt float32) (clear, room, dust float32) {
	grime, reflection := float32(o.Grime), float32(o.Reflection)
	// Dirt collects near the edges of the glass, where it is hard to clean.
	side := max(u*u, v*v)
	edge := smooth(side+0.35*u*u*v*v+0.35*(dirt-0.5), 0.72, 1.45)
	clear = 1 - grime*(0.52*edge+0.16*(1-dirt))
	room = reflection * (0.0042*smooth(-(0.8*u+v)+0.15*(dirt-0.5), 0.1, 1.7) + 0.0006)
	return clear, room, grime * edge * dirt
}

// emit computes the light that leaves the screen, and the glow around it.
func (r *renderer) emit() {
	lines := float32(r.o.Lines)
	// denseLight is the light of the lines in a dense area, compared to that of a wide line.
	const denseLight = 0.65
	brightness := brightest(r.light)
	first := r.around == nil
	if first {
		r.around = r.surround()
	}
	gain, bulb := r.fine(r.around.gain), r.fine(r.around.bulb)

	large := r.fine(r.around.areas)
	// areas is 1 inside the large shapes.
	areas := func(y int, dst []float32) {
		large(y, dst)
		for x, v := range dst {
			// The value is 1/2 at the border of the area, which lies outside of the shape.
			dst[x] = min(max(2*v, 0), 1)
		}
	}
	average := enlarge(r.averageLight(), r.coarse)
	// denseLines is 1 on the separate lines in the large shapes.
	denseLines := func(y int, dst []float32) {
		bright, averages := make([]float32, len(dst)), make([]float32, len(dst))
		brightness(y, bright)
		average(y, averages)
		areas(y, dst)
		for x, v := range bright {
			if v <= averages[x] {
				dst[x] = 0
				continue
			}
			dst[x] *= smooth(v/averages[x], 1.1, 1.5)
		}
	}

	// A lamp is a large solid area of light, or a line in a large area of dense lines. A solid
	// area stays bright if it is blurred, and a line does not.
	solid := r.blur(r.w, r.h, brightness, 7*r.scale)
	lamps := func(y int, dst []float32) {
		if r.o.AllLines {
			clear(dst)
			return
		}
		blurred, inside, dense := make([]float32, len(dst)), make([]float32, len(dst)), make([]float32, len(dst))
		brightness(y, dst)
		solid(y, blurred)
		areas(y, inside)
		denseLines(y, dense)
		for x, v := range dst {
			dst[x] = 0
			if v <= 0.12 {
				continue
			}
			lamp := smooth(blurred[x]/v, 0.55, 0.95)
			if r.o.LineSize > 0 {
				lamp *= inside[x]
			}
			dst[x] = max(lamp, dense[x]) * smooth(v, 0.12, 0.3)
		}
	}
	rims := r.blur(r.w, r.h, lamps, 8*r.scale)
	// nearLamps is 1 on the lamps and on their outlines.
	nearLamps := func(y int, dst []float32) {
		dense := make([]float32, len(dst))
		rims(y, dst)
		denseLines(y, dense)
		for x, v := range dst {
			// The blur is weak at the outermost line of a dense area, because of the gaps.
			dst[x] = max(min(2.5*v, 1), dense[x])
		}
	}

	for c := range 3 {
		r.picture[c] = newPlane(r.w, r.h)
	}
	r.scratch = newPlane(r.w, r.h)
	r.rows(r.h, func() func(int) {
		bright, near, bulbs, gains := r.line(), r.line(), r.line(), r.line()
		dense := r.line()
		return func(y int) {
			brightness(y, bright)
			nearLamps(y, near)
			bulb(y, bulbs)
			gain(y, gains)
			denseLines(y, dense)
			for x, v := range bright {
				middle := min(max(bulbs[x], 0), 1)
				lamp := -0.2 + 0.75*middle*middle
				// The separate lines of a dense area would be so bright that they lose their
				// color, so they get less light than a solid area.
				lamp += dense[x] * (denseLight - 1 - lamp)
				bright[x] = 1 + lines*smooth(v, 0.06, 0.2)*(1-near[x]) + near[x]*lamp
			}
			for c := range 3 {
				dst := r.picture[c].row(y)
				r.light[c](y, dst)
				for x, v := range dst {
					dst[x] = v * bright[x] * gains[x]
				}
			}
		}
	})

	// The glow depends only on the light up to here.
	for c := range 3 {
		r.near[c] = r.nearGlow(c)
		if first {
			r.around.far[c] = r.farGlow(c)
		}
	}

	// The lines and the middles of the lamps are so bright that the photo shows
	// them almost white, except for the lines of a dense area. The parts reflect the room as
	// far as they give off less light than their color has.
	soft := r.shrink(r.w, r.h, brightness, 1)
	r.gauss(soft, r.scratch, 1.2*r.scale)
	ambient, background := 0.11*float32(r.o.Ambient), float32(r.o.Background)
	r.rows(r.h, func() func(int) {
		bright, near, bulbs, gains, lamp, shapes, own, behind := r.line(), r.line(), r.line(), r.line(), r.line(), r.line(), r.line(), r.line()
		dense := r.line()
		return func(y int) {
			brightness(y, bright)
			lamps(y, lamp)
			denseLines(y, dense)
			nearLamps(y, near)
			bulb(y, bulbs)
			gain(y, gains)
			for x, v := range bright {
				middle := min(max(1.15*bulbs[x], 0), 1)
				middle *= middle
				bright[x] = gains[x] * (soft.row(y)[x]*smooth(v, 0.06, 0.2)*(1-near[x])*0.42 + lamp[x]*(1-dense[x])*middle*middle*v*0.7)
			}
			for c := range 3 {
				r.design[c](y, shapes)
				r.light[c](y, own)
				if background > 0 {
					r.background[c](y, behind)
				}
				for x := range shapes {
					// The glow is complete, so this light does not add to it.
					back := background * behind[x]
					r.picture[c].row(y)[x] += bright[x] + gains[x]*back + ambient*max(shapes[x]-own[x]-back, 0)
				}
			}
		}
	})
}

// The glow is a sum of blurs, each of which is twice as wide as the one before. Together
// they are bright beside the lit parts, and they fade out over a long distance without a
// visible end. The narrow blurs need the full resolution.
var (
	nearBlurs = [...]float64{4, 8}
	farBlurs  = [...]float64{16, 32, 64, 128, 256}
)

// glowStrength returns the strength of the blur number i of the glow, counted from the
// narrowest one.
func (r *renderer) glowStrength(i int) float32 {
	return float32(0.5 * r.o.Glow * math.Pow(r.o.GlowReach, float64(i)))
}

// nearGlow returns the glow close to the lit parts for one color channel.
func (r *renderer) nearGlow(c int) source {
	var blurs [len(nearBlurs)]source
	for i, sigma := range nearBlurs {
		blurs[i] = r.blur(r.w, r.h, r.glowing(c), sigma*r.scale)
	}
	return func(y int, dst []float32) {
		blurred := make([]float32, len(dst))
		clear(dst)
		for i, blur := range blurs {
			blur(y, blurred)
			strength := r.glowStrength(i)
			for x, v := range blurred {
				dst[x] += strength * v
			}
		}
	}
}

// farGlow returns a coarse picture of the wide glow for one color channel.
func (r *renderer) farGlow(c int) *plane {
	light := r.coarsely(r.glowing(c))
	sum := newPlane(light.w, light.h)
	for i, sigma := range farBlurs {
		blurred, strength := r.wide(light, sigma), r.glowStrength(len(nearBlurs)+i)
		adjust(sum, func(at int, v float32) float32 { return v + strength*blurred.pix[at] })
	}
	return sum
}

// glowing returns a source for the light of one color channel that makes the parts glow.
func (r *renderer) glowing(c int) source {
	if r.o.GlowSaturation == 0 {
		return enlarge(r.picture[c], 1)
	}
	return func(y int, dst []float32) {
		red, green, blue := r.picture[0].row(y), r.picture[1].row(y), r.picture[2].row(y)
		for x, v := range r.picture[c].row(y) {
			// The strongest channel stays the same, and the others get weaker.
			if peak := max(red[x], green[x], blue[x]); v < peak {
				v *= float32(math.Pow(float64(v/peak), r.o.GlowSaturation))
			}
			dst[x] = v
		}
	}
}

// line returns a buffer for one row of the picture.
func (r *renderer) line() []float32 {
	return make([]float32, r.w)
}

// tube applies the faults of an old picture tube.
func (r *renderer) tube() {
	if r.o.TubeArea == AreaScreens {
		r.paneTubes()
		return
	}
	dpi := float64(r.o.DPI)
	if r.o.Aberration > 0 {
		shift := r.o.Aberration * dpi / (float64(r.whole.X) / 2)
		r.zoom(r.picture[0], r.scratch, 1-shift, r.whole, r.area.Min)
		r.zoom(r.picture[2], r.scratch, 1+shift, r.whole, r.area.Min)
	}
	for _, p := range r.picture {
		r.gauss(p, r.scratch, r.o.Blur*dpi)
	}
	if r.o.ScanLines == 0 {
		return
	}
	r.scanLines(func() func(int, []float32) {
		return func(_ int, dst []float32) {
			for x := range dst {
				dst[x] = 1
			}
		}
	})
}

// scanLines draws the scan lines. Each goroutine calls start, which returns a function that writes
// to dst how much of row y has scan lines, from 0 to 1.
func (r *renderer) scanLines(start func() func(y int, dst []float32)) {
	dpi, depth := float64(r.o.DPI), float32(r.o.ScanLines)
	r.rows(r.h, func() func(int) {
		shares, share := r.line(), start()
		return func(y int) {
			share(y, shares)
			gap := depth * float32(0.5-0.5*math.Cos(2*math.Pi*float64(y+r.area.Min.Y)/(r.o.ScanLinePitch*dpi)))
			red, green, blue := r.picture[0].row(y), r.picture[1].row(y), r.picture[2].row(y)
			for x := range red {
				// A brighter beam is wider, so it fills more of the gap.
				k := (1 - gap*(1-0.55*min(max(red[x], green[x], blue[x]), 1))) * (1 + 0.45*depth)
				k = 1 + (k-1)*shares[x]
				red[x], green[x], blue[x] = red[x]*k, green[x]*k, blue[x]*k
			}
		}
	})
}

// photograph puts the glass in front of the screen and takes a photo.
func (r *renderer) photograph() *image.RGBA {
	r.scratch = nil
	grime, reflection := float32(r.o.Grime), float32(r.o.Reflection)

	// glassRow describes the glass of a row, and shares is how much of each pixel is behind glass.
	var glassRow func(y int, row *paneRow, clears, rooms, dusts, shares []float32)
	ownGlass := r.o.GlassArea == AreaScreens
	if ownGlass {
		dirtRow := r.fine(r.around.dirt)
		glassRow = func(y int, row *paneRow, clears, rooms, dusts, shares []float32) {
			dirtRow(y, shares)
			r.paneGlass(y, row, shares, clears, rooms, dusts)
			copy(shares, row.shown)
		}
	} else {
		clearRow, roomRow, dustRow := r.fine(r.around.clear), r.fine(r.around.room), r.fine(r.around.dust)
		glassRow = func(y int, _ *paneRow, clears, rooms, dusts, shares []float32) {
			clearRow(y, clears)
			roomRow(y, rooms)
			dustRow(y, dusts)
			for x := range shares {
				shares[x] = 1
			}
		}
	}
	var farRows [3]source
	for c := range 3 {
		farRows[c] = r.fine(r.around.far[c])
	}
	roomColor, dustColor := [3]float32{0.55, 0.75, 1}, [3]float32{0.004, 0.0032, 0.0023}
	scratches := marks(r.whole, r.area, r.scale, r.random(markStream))

	// The grains have the same size at every resolution. A pixel at 75 DPI holds 4
	// of them, so their average varies half as much.
	size := grainSize(r.o.DPI)
	strength := float32(r.o.Grain)
	if r.o.DPI == coarseDPI {
		strength /= 2
	}
	grains := newPlane((r.w+size-1)/size, (r.h+size-1)/size)
	r.rows(grains.h, func() func(int) {
		return func(y int) {
			rng := rand.New(rand.NewPCG(r.o.Seed, grainStream+uint64(y+r.area.Min.Y/size)<<8))
			for range r.area.Min.X / size {
				rng.NormFloat64()
			}
			for x := range grains.row(y) {
				grains.row(y)[x] = float32(rng.NormFloat64())
			}
		}
	})
	grain := enlarge(grains, size)
	// Glow that is weaker than black loses more than half of its light.
	black := 0.02 * float32(r.o.BlackDepth)

	// The glass shows a second, faint picture beside the first.
	ghosts := r.ghosts()
	result := image.NewRGBA(r.area)
	r.rows(r.h, func() func(int) {
		clears, rooms, dusts, noise, far, shares := r.line(), r.line(), r.line(), r.line(), r.line(), r.line()
		// behind and other tell which screen a pixel belongs to and which one the reflection there
		// comes from.
		behind, other := newPaneRow(r.w), newPaneRow(r.w)
		out := [3][]float32{r.line(), r.line(), r.line()}
		return func(y int) {
			at := y + r.area.Min.Y
			if at < r.bounds.Min.Y || at >= r.bounds.Max.Y {
				return
			}
			glassRow(y, behind, clears, rooms, dusts, shares)
			grain(y, noise)
			for c, dst := range out {
				r.near[c](y, dst)
				farRows[c](y, far)
				for x, v := range far {
					dst[x] += v
				}
			}
			if black > 0 {
				for x := range r.w {
					peak := max(out[0][x], out[1][x], out[2][x], 0)
					k := peak / (peak + black)
					out[0][x], out[1][x], out[2][x] = out[0][x]*k, out[1][x]*k, out[2][x]*k
				}
			}
			for c, dst := range out {
				picture := r.picture[c].row(y)
				for x, glow := range dst {
					mark := grime * shares[x] * float32(scratches[y*r.w+x]) / 255
					dst[x] = (picture[x]+glow)*clears[x] + mark*(0.38*glow+0.004) + rooms[x]*roomColor[c] + dusts[x]*dustColor[c]
				}
			}
			for i, g := range ghosts {
				if y < g.down || y-g.down >= r.h {
					continue
				}
				if ownGlass && (i == 0 || g.down != ghosts[i-1].down) {
					r.readPanes(y-g.down, other)
				}
				// The parts of the rows have the same length, and they are empty if the
				// ghost lies outside the picture.
				from, to := min(max(-g.right, 0), r.w), max(min(r.w-g.right, r.w), 0)
				start := min(max(g.right, 0), r.w)
				for c, dst := range out {
					shifted := dst[start:]
					for x, v := range r.picture[c].row(y - g.down)[from:to] {
						light := 0.028 * reflection * g.share * v
						if ownGlass {
							// The glass of a screen reflects only that screen.
							if behind.pane[start+x] != other.pane[from+x] {
								continue
							}
							light *= behind.shown[start+x] * other.shown[from+x]
						}
						shifted[x] += light
					}
				}
			}
			row := result.Pix[y*result.Stride:][:4*r.w]
			// The noise is the same for every seed, because it should be invisible.
			rounding := rand.New(rand.NewPCG(0, roundingStream+uint64(at)<<8))
			for range 2 * 3 * r.area.Min.X {
				rounding.Float32()
			}
			for x := range r.w {
				red, green, blue := develop(out[0][x], out[1][x], out[2][x])
				k, base := 1+0.05*strength*noise[x], 0.0007*strength*noise[x]
				row[4*x], row[4*x+1], row[4*x+2], row[4*x+3] = encode(red*k+base, rounding), encode(green*k+base, rounding), encode(blue*k+base, rounding), 255
			}
		}
	})
	return result.SubImage(r.bounds).(*image.RGBA)
}

// grainSize returns the size of a grain of the noise in pixels.
func grainSize(dpi int) int {
	return max((dpi+coarseDPI)/(2*coarseDPI), 1)
}

// ghost is a copy of the picture that is a whole number of pixels to the right and
// down, and that has a share of the light of the reflection.
type ghost struct {
	right, down int
	share       float32
}

// ghosts returns the copies that make up the reflection of the screen. Its offset
// is rarely a whole number of pixels, so it mixes the copies at the 4 nearest ones.
func (r *renderer) ghosts() []ghost {
	sin, cos := math.Sincos(r.o.ReflectionAngle * math.Pi / 180)
	distance := r.o.ReflectionDistance * float64(r.o.DPI)
	right, down := math.Floor(distance*cos), math.Floor(distance*sin)
	x, y := distance*cos-right, distance*sin-down
	return []ghost{
		{int(right), int(down), float32((1 - x) * (1 - y))},
		{int(right) + 1, int(down), float32(x * (1 - y))},
		{int(right), int(down) + 1, float32((1 - x) * y)},
		{int(right) + 1, int(down) + 1, float32(x * y)},
	}
}

// develop fits a color into the range of the photo. Bright colors keep their hue
// until they are so bright that they turn white.
func develop(red, green, blue float32) (float32, float32, float32) {
	peak := max(red, green, blue)
	if peak <= 0.6 {
		return red, green, blue
	}
	k := float32(0.6+0.4*(1-math.Exp(-float64(peak-0.6)/0.4))) / peak
	white := float32(0)
	if peak > 1.05 {
		white = float32(1 - math.Exp(-0.55*float64(peak-1.05)))
	}
	k *= 1 - white
	return red*k + white, green*k + white, blue*k + white
}
