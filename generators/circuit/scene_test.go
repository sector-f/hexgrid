package circuit

import (
	"fmt"
	"testing"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/geometry"
)

// finalSceneForTest returns the layout for one seed together with the physical
// scene that hexgrid.Render would draw for it. It follows the steps of
// generateAttempt and renderSVG.
func finalSceneForTest(t *testing.T, opts Options, seed int64) ([]AcceptedConnection, geometry.Scene) {
	t.Helper()

	components, accepted := routeForTest(t, opts, seed)
	opts, err := normalizeOptions(opts)
	if err != nil {
		t.Fatalf("normalizeOptions: %v", err)
	}
	scene, err := gridSceneForRender(opts, components, accepted)
	if err != nil {
		t.Fatalf("gridSceneForRender: %v", err)
	}
	scene.Labels = componentLabelRequests(opts, scene, seed, defaultLabels)
	scene.Options.LabelFontFamily = opts.LabelFont
	scene.Options.LabelColor = componentLabelFontColor(opts)
	scene.Options.LabelFontSize = opts.LabelFontSize
	assignComponentDetails(opts, components, &scene, seed)

	visual, err := hexgrid.BuildGeometry(scene)
	if err != nil {
		t.Fatalf("BuildGeometry: %v", err)
	}
	return accepted, visual
}

// trackHitsPolygon reports whether any part of the track lies inside the polygon
// or touches its outline.
func trackHitsPolygon(track, polygon []geometry.Point) bool {
	for i := 0; i+1 < len(track); i++ {
		a, b := track[i], track[i+1]
		if geometry.PointInPolygon(a, polygon) || geometry.PointInPolygon(b, polygon) {
			return true
		}
		for j, c := range polygon {
			if geometry.SegmentsIntersect(a, b, c, polygon[(j+1)%len(polygon)]) {
				return true
			}
		}
	}
	return false
}

func TestFinalSceneInvariants(t *testing.T) {
	for _, orientation := range []string{"pointy", "flat"} {
		t.Run(orientation, func(t *testing.T) {
			// The face normals of a hexagon start at these angles.
			baseAngle := degreesToRadians(-60)
			if orientation == "flat" {
				baseAngle = degreesToRadians(30)
			}
			totalLabels := 0
			for seed := int64(0); seed < 20; seed++ {
				t.Run(fmt.Sprintf("seed %d", seed), func(t *testing.T) {
					opts := DefaultOptions()
					opts.Orientation = orientation
					opts.ShowLabels = true
					opts.LabelProbability = 1
					opts.LabelInsideComponents = true
					opts.LabelFont = "DejaVu Sans Mono"

					accepted, visual := finalSceneForTest(t, opts, seed)

					// hexgrid emits one trace and one terminal for each line of each
					// connection, in order.
					lines := 0
					for _, connection := range accepted {
						lines += connection.Lines
					}
					if len(visual.Traces) != lines || len(visual.Terminals) != lines {
						t.Fatalf("scene has %d traces and %d terminals, want %d of each", len(visual.Traces), len(visual.Terminals), lines)
					}

					index := 0
					for c, connection := range accepted {
						for line := 0; line < connection.Lines; line++ {
							track := visual.Traces[index].Points
							for i, component := range visual.Components {
								if i == connection.Source || i == connection.Target {
									continue
								}
								polygon := geometry.HexVertices(component.X, component.Y, component.Radius, orientation)
								if trackHitsPolygon(track, polygon) {
									t.Errorf("connection %d line %d intersects component %d", c, line, i)
								}
							}

							terminal := visual.Terminals[index]
							target := visual.Components[connection.Target]
							if !geometry.PointInsideHexWithMargin(
								geometry.Point{X: terminal.X, Y: terminal.Y},
								geometry.Point{X: target.X, Y: target.Y},
								target.Radius, baseAngle, terminal.Radius,
							) {
								t.Errorf("connection %d line %d: terminal does not lie inside component %d", c, line, connection.Target)
							}
							index++
						}
					}

					totalLabels += len(visual.Labels)
					for i, a := range visual.Labels {
						for _, b := range visual.Labels[i+1:] {
							if a.Bounds.MinX < b.Bounds.MaxX && b.Bounds.MinX < a.Bounds.MaxX &&
								a.Bounds.MinY < b.Bounds.MaxY && b.Bounds.MinY < a.Bounds.MaxY {
								t.Errorf("labels %q and %q overlap", a.Text, b.Text)
							}
						}
					}
				})
			}
			if totalLabels == 0 {
				t.Error("no labels were placed, so the test did not check label overlap")
			}
		})
	}
}
