package geometry

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Outline is the shape of the area that a design fills. It is a trapezoid
// that spans the full height of the canvas and is centered horizontally.
// TopWidth and BottomWidth are the widths of its top and bottom edges, in
// inches. A width of zero means the full width of the canvas, so the zero
// Outline is the whole canvas.
type Outline struct {
	TopWidth    float64
	BottomWidth float64
}

// outlineClipPathID is the ID of the <clipPath> element that holds the outline.
const outlineClipPathID = "hexgrid-outline-clip"

// Validate returns an error if either width is not finite, is negative, or is
// greater than width, the width of the canvas in inches.
func (o Outline) Validate(width float64) error {
	for _, edge := range []struct {
		name  string
		value float64
	}{
		{"top", o.TopWidth},
		{"bottom", o.BottomWidth},
	} {
		if math.IsNaN(edge.value) || math.IsInf(edge.value, 0) || edge.value < 0 || edge.value > width {
			return fmt.Errorf("outline %s width must be between 0 and the canvas width (%g inches)", edge.name, width)
		}
	}
	return nil
}

// edgeWidths returns the widths of the top and bottom edges of the outline on
// a canvas of the given width, with a zero width replaced by the canvas width.
func (o Outline) edgeWidths(width float64) (top, bottom float64) {
	top, bottom = o.TopWidth, o.BottomWidth
	if top == 0 {
		top = width
	}
	if bottom == 0 {
		bottom = width
	}
	return top, bottom
}

// IsRectangle reports whether the outline covers the whole canvas of the given
// width, which is the case if both edges span the full canvas width.
func (o Outline) IsRectangle(width float64) bool {
	top, bottom := o.edgeWidths(width)
	return top == width && bottom == width
}

// Polygon returns the corners of the outline on a canvas of the given size, in
// the order top left, top right, bottom right, and bottom left.
func (o Outline) Polygon(width, height float64) []Point {
	top, bottom := o.edgeWidths(width)
	return []Point{
		{X: (width - top) / 2, Y: 0},
		{X: (width + top) / 2, Y: 0},
		{X: (width + bottom) / 2, Y: height},
		{X: (width - bottom) / 2, Y: height},
	}
}

// Contains reports whether p lies inside the outline on a canvas of the given
// size and at least margin away from each of its edges. Contains measures the
// margin perpendicular to each edge, including the slanted sides. A negative
// margin accepts points that lie up to -margin outside the outline.
func (o Outline) Contains(p Point, width, height, margin float64) bool {
	if o.IsRectangle(width) {
		return margin <= p.X && p.X <= width-margin && margin <= p.Y && p.Y <= height-margin
	}
	top, right, bottom, left := o.EdgeDistances(p, width, height)
	return min(top, right, bottom, left) >= margin
}

// EdgeDistances returns the distances from p to the top, right, bottom, and
// left edges of the outline on a canvas of the given size. It measures each
// distance perpendicular to the edge, so the right and left distances follow
// the slanted sides. A distance is negative if p lies outside that edge.
func (o Outline) EdgeDistances(p Point, width, height float64) (top, right, bottom, left float64) {
	if o.IsRectangle(width) {
		return p.Y, width - p.X, height - p.Y, p.X
	}
	// The corners run clockwise on the screen, where Y grows downward, so the
	// cross product is positive for a point on the inner side of each edge.
	corners := o.Polygon(width, height)
	var distances [4]float64
	for i, a := range corners {
		edge := sub(corners[(i+1)%len(corners)], a)
		distances[i] = cross(edge, sub(p, a)) / math.Hypot(edge.X, edge.Y)
	}
	return distances[0], distances[1], distances[2], distances[3]
}

// CenterRadius returns the radius of the largest circle around the center of
// a canvas of the given size that lies inside the outline. For a rectangle,
// the radius is half the shorter side of the canvas.
func (o Outline) CenterRadius(width, height float64) float64 {
	top, right, bottom, left := o.EdgeDistances(Point{X: width / 2, Y: height / 2}, width, height)
	return min(top, right, bottom, left)
}

// outlineDefinitions returns one <defs> element, which holds the <clipPath>
// of the outline in SVG user units. It returns an empty string if the outline
// covers the whole canvas.
func outlineDefinitions(scene Scene) string {
	if scene.Outline.IsRectangle(scene.Width) {
		return ""
	}
	points := make([]string, 0, 4)
	for _, corner := range scene.Outline.Polygon(scene.Width, scene.Height) {
		points = append(points, strconv.FormatFloat(corner.X*unitsPerInch, 'f', 3, 64)+","+
			strconv.FormatFloat(corner.Y*unitsPerInch, 'f', 3, 64))
	}
	return fmt.Sprintf(`<defs><clipPath id="%s"><polygon points="%s"/></clipPath></defs>`,
		outlineClipPathID, strings.Join(points, " "))
}
