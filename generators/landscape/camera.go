package landscape

import "math"

// vec is a point or a direction in the world, in kilometers.
type vec struct{ x, y, z float64 }

func (a vec) add(b vec) vec       { return vec{a.x + b.x, a.y + b.y, a.z + b.z} }
func (a vec) scale(s float64) vec { return vec{a.x * s, a.y * s, a.z * s} }
func (a vec) dot(b vec) float64   { return a.x*b.x + a.y*b.y + a.z*b.z }

func (a vec) cross(b vec) vec {
	return vec{a.y*b.z - a.z*b.y, a.z*b.x - a.x*b.z, a.x*b.y - a.y*b.x}
}

func (a vec) normalize() vec { return a.scale(1 / math.Sqrt(a.dot(a))) }

// direction returns the unit vector that points toward the compass heading
// and the elevation above the horizon, both in degrees. A heading of 0 points
// north, which is toward negative y in the world, and a heading of 90 points
// east.
func direction(heading, elevation float64) vec {
	h, e := heading*math.Pi/180, elevation*math.Pi/180
	return vec{math.Cos(e) * math.Sin(h), -math.Cos(e) * math.Cos(h), math.Sin(e)}
}

// camera holds the position of the camera and the directions of the canvas.
// The canvas's horizontal axis, right, always lies level, so the horizon in
// the picture is level too.
type camera struct {
	position                  vec
	forward, right, up        vec
	tanHalfFieldOfView        float64
	canvasWidth, canvasHeight float64
}

// newCamera places the camera that o describes in w.
func newCamera(o Options, w *world) camera {
	x := o.CameraX + w.width/2
	y := w.height/2 - o.CameraY
	z := w.surfaceHeight(x, y) + o.CameraHeight/1000
	forward := direction(o.CameraHeading, o.CameraTilt)
	h := o.CameraHeading * math.Pi / 180
	right := vec{math.Cos(h), math.Sin(h), 0}
	return camera{
		position:           vec{x, y, z},
		forward:            forward,
		right:              right,
		up:                 forward.cross(right),
		tanHalfFieldOfView: math.Tan(o.FieldOfView / 2 * math.Pi / 180),
		canvasWidth:        o.Width,
		canvasHeight:       o.Height,
	}
}

// ray returns the unit direction of the ray from the camera through the point
// (x, y) of the canvas, in inches. The field of view spans the width of the
// canvas, and the middle of the canvas lies straight ahead.
func (c camera) ray(x, y float64) vec {
	sx := (x - c.canvasWidth/2) / (c.canvasWidth / 2)
	sy := (c.canvasHeight/2 - y) / (c.canvasWidth / 2)
	return c.forward.
		add(c.right.scale(sx * c.tanHalfFieldOfView)).
		add(c.up.scale(sy * c.tanHalfFieldOfView)).
		normalize()
}
